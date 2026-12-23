// Package config loads and persists darkubectl's kubeconfig-style settings.
//
// The config file lives at $DARKUBE_CONFIG or ~/.darkube/config.yaml and models
// "tenants" (Hamravesh organizations) as switchable contexts, in the same spirit
// as kubectl contexts. A single account API key authenticates across all tenants;
// the active tenant is sent as the X-Organization header on every request.
//
// Loading is layered with koanf: the YAML file first, then DARKUBE_* environment
// variables on top (env wins). Persisting is a plain YAML marshal, since koanf is
// a read/merge library and does not itself write files.
//
// The secrets (token, refresh token, tunnel credentials) are in the same file by
// default. With `secret-store` set they are in a key store of the operating
// system instead (internal/secretstore), as one JSON entry for each config file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	kyaml "github.com/knadh/koanf/parsers/yaml"
	kenv "github.com/knadh/koanf/providers/env/v2"
	kfile "github.com/knadh/koanf/providers/file"
	kstructs "github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
	"github.com/rahacloud/darkubectl/internal/secretstore"
)

// envPrefix is the environment-variable prefix koanf strips when layering env
// vars onto the file config, e.g. DARKUBE_TOKEN -> token.
const envPrefix = "DARKUBE_"

// Config keys that an environment variable can override.
const (
	keyToken         = "token"
	keyCurrentTenant = "current-tenant"
	keyBaseURL       = "base-url"
	keyRefreshToken  = "refresh-token"
)

// File permissions for the config directory and file. The file holds an API key,
// so it is owner-read/write only.
const (
	dirPerm  = 0o700
	filePerm = 0o600
)

// ErrNoPath is returned by Save when the config has no backing file path.
var ErrNoPath = errors.New("config has no path")

// Config is the on-disk configuration.
type Config struct {
	// Token is the Hamravesh account API key, sent as "Authorization: Api-key <token>".
	Token string `koanf:"token"`
	// CurrentTenant is the active organization slug (X-Organization).
	CurrentTenant string `koanf:"current-tenant"`
	// Tenants is the list of known organization slugs.
	Tenants []string `koanf:"tenants"`
	// BaseURL overrides the API host (defaults to the public Hamravesh API).
	BaseURL string `koanf:"base-url"`
	// RefreshToken is a Console JWT refresh token (from `darkubectl login`), used
	// to mint short-lived access tokens for the terminal/exec websocket. The
	// account API key cannot open the terminal, so this is a separate credential.
	RefreshToken string `koanf:"refresh-token"`
	// Tunnels maps a chisel tunnel's "<tenant>/<app>" key to its user:pass
	// credential. It is stored here because the API cannot give it back: secret
	// envs are write-only, so the value handed to the server at creation is
	// readable exactly once, and a client that cannot reproduce it cannot
	// connect. See cmd/tunnel.go.
	Tunnels map[string]string `koanf:"tunnels"`
	// SecretStore names where Token, RefreshToken and Tunnels are kept: empty or
	// "file" for this file, else a store of internal/secretstore. It is read from
	// the file only. An environment variable would point one run at a store that
	// does not match the file, and the next Save would lose what the file holds.
	SecretStore string `koanf:"secret-store,omitempty"`

	path      string
	open      openStore
	overrides map[string]override
}

// openStore opens a secret store by name; a test replaces it.
type openStore func(name string) (secretstore.Store, error)

// override records that the environment hides a saved value, so that Save can
// write the saved value back and not the one from the environment.
type override struct{ env, saved string }

// secrets is the part of Config that goes to the secret store, as JSON.
type secrets struct {
	Token        string            `json:"token,omitempty"`
	RefreshToken string            `json:"refreshToken,omitempty"`
	Tunnels      map[string]string `json:"tunnels,omitempty"`
}

// SetToken replaces the API key, also when the environment overrides it.
func (c *Config) SetToken(token string) {
	c.Token = token
	delete(c.overrides, keyToken)
}

// SetRefreshToken replaces the refresh token, also when the environment
// overrides it.
func (c *Config) SetRefreshToken(token string) {
	c.RefreshToken = token
	delete(c.overrides, keyRefreshToken)
}

// SetCurrentTenant selects the active tenant, also when the environment
// overrides it.
func (c *Config) SetCurrentTenant(name string) {
	c.CurrentTenant = name
	delete(c.overrides, keyCurrentTenant)
}

// TunnelAuth returns the stored credential for a tunnel key, empty if unknown.
func (c *Config) TunnelAuth(key string) string { return c.Tunnels[key] }

// SetTunnelAuth records a tunnel credential, allocating the map on first use.
func (c *Config) SetTunnelAuth(key, auth string) {
	if c.Tunnels == nil {
		c.Tunnels = map[string]string{}
	}
	c.Tunnels[key] = auth
}

// ForgetTunnel drops a tunnel credential.
func (c *Config) ForgetTunnel(key string) { delete(c.Tunnels, key) }

// DefaultPath returns the config path, honoring $DARKUBE_CONFIG then ~/.darkube/config.yaml.
func DefaultPath() (string, error) {
	if p := os.Getenv("DARKUBE_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".darkube", "config.yaml"), nil
}

// envTransform maps DARKUBE_* variable names to config keys. A couple of aliases
// are friendlier than the raw key: DARKUBE_ORG -> current-tenant, DARKUBE_BASE_URL -> base-url.
func envTransform(key, value string) (string, any) {
	k := strings.ToLower(strings.TrimPrefix(key, envPrefix))
	switch k {
	case "org":
		k = keyCurrentTenant
	case "base_url":
		k = keyBaseURL
	case "secret_store":
		return "", nil // from the file only, see Config.SecretStore
	default:
		k = strings.ReplaceAll(k, "_", "-")
	}
	return k, value
}

// Load reads the config at path (file optional), adds the secrets from the
// secret store if the file names one, and layers DARKUBE_* env vars on top.
func Load(path string) (*Config, error) { return load(path, secretstore.Open) }

func load(path string, open openStore) (*Config, error) {
	k := koanf.New(".")

	if _, err := os.Stat(path); err == nil {
		if err := k.Load(kfile.Provider(path), kyaml.Parser()); err != nil {
			return nil, fmt.Errorf("load config %s: %w", path, err)
		}
	}
	saved := Config{path: path, open: open}
	if err := k.Unmarshal("", &saved); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if err := saved.loadSecrets(); err != nil {
		return nil, err
	}

	env := koanf.New(".")
	envProvider := kenv.Provider(".", kenv.Opt{Prefix: envPrefix, TransformFunc: envTransform})
	if err := env.Load(envProvider, nil); err != nil {
		return nil, fmt.Errorf("load environment config: %w", err)
	}

	c := saved
	if err := env.Unmarshal("", &c); err != nil {
		return nil, fmt.Errorf("decode environment config: %w", err)
	}
	c.overrides = map[string]override{}
	savedFields := saved.envFields()
	for key, field := range c.envFields() {
		if env.Exists(key) {
			c.overrides[key] = override{env: *field, saved: *savedFields[key]}
		}
	}
	return &c, nil
}

// envFields maps each key that the environment can override to its field.
func (c *Config) envFields() map[string]*string {
	return map[string]*string{
		keyToken:         &c.Token,
		keyCurrentTenant: &c.CurrentTenant,
		keyBaseURL:       &c.BaseURL,
		keyRefreshToken:  &c.RefreshToken,
	}
}

// persisted returns the config as it must be saved: a value that came from the
// environment and was not changed since gives way to the saved one.
func (c *Config) persisted() Config {
	p := *c
	for key, field := range p.envFields() {
		if o, ok := c.overrides[key]; ok && *field == o.env {
			*field = o.saved
		}
	}
	return p
}

// Save writes the config back to disk as YAML, creating the parent directory if
// needed. The secrets go to the secret store if one is selected.
func (c *Config) Save() error {
	if c.path == "" {
		return ErrNoPath
	}
	p := c.persisted()
	// The store comes first: if it fails, the file still has what it had.
	if err := p.moveSecrets(); err != nil {
		return err
	}
	return p.writeFile()
}

func (c *Config) writeFile() error {
	if err := os.MkdirAll(filepath.Dir(c.path), dirPerm); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	k := koanf.New(".")
	if err := k.Load(kstructs.Provider(*c, "koanf"), nil); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data, err := k.Marshal(kyaml.Parser())
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(c.path, data, filePerm); err != nil {
		return fmt.Errorf("write config %s: %w", c.path, err)
	}
	return nil
}

// UseSecretStore moves the secrets to the named store and saves the config. The
// old store loses them only after the new one and the file are written.
func (c *Config) UseSecretStore(name string) error {
	previous := c.SecretStore
	if name == secretstore.File {
		name = "" // the default, which the file does not have to say
	} else if _, err := c.open(name); err != nil {
		return err
	}
	c.SecretStore = name
	if err := c.Save(); err != nil {
		c.SecretStore = previous
		return err
	}
	old := Config{path: c.path, open: c.open, SecretStore: previous}
	if old.secretsInFile() || previous == name {
		return nil
	}
	store, account, err := old.store()
	if err != nil {
		return err
	}
	return store.Delete(account)
}

// SecretLocation says where the secrets are, for a message to the user.
func (c *Config) SecretLocation() string {
	switch c.SecretStore {
	case secretstore.Keyring:
		return "the system keyring"
	case secretstore.Kernel:
		return "the kernel keyring (in memory: a reboot removes it)"
	default:
		return c.path
	}
}

func (c *Config) secretsInFile() bool {
	return c.SecretStore == "" || c.SecretStore == secretstore.File
}

// store opens the selected secret store and names this config's entry in it:
// the absolute path, so that two config files do not share credentials.
func (c *Config) store() (secretstore.Store, string, error) {
	store, err := c.open(c.SecretStore)
	if err != nil {
		return nil, "", fmt.Errorf("secret-store in %s: %w", c.path, err)
	}
	account, err := filepath.Abs(c.path)
	if err != nil {
		return nil, "", fmt.Errorf("resolve config path: %w", err)
	}
	return store, account, nil
}

// loadSecrets adds the secrets of the store. A secret that is still in the file
// (somebody set secret-store by hand) counts when the store has none; the next
// Save moves it.
func (c *Config) loadSecrets() error {
	if c.secretsInFile() {
		return nil
	}
	store, account, err := c.store()
	if err != nil {
		return err
	}
	data, err := store.Get(account)
	if errors.Is(err, secretstore.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w (to stop using this store, remove `secret-store` from %s and log in again)", err, c.path)
	}
	var s secrets
	if err := json.Unmarshal([]byte(data), &s); err != nil {
		return fmt.Errorf("decode the secrets in %s: %w", c.SecretLocation(), err)
	}
	if s.Token != "" {
		c.Token = s.Token
	}
	if s.RefreshToken != "" {
		c.RefreshToken = s.RefreshToken
	}
	for key, auth := range s.Tunnels {
		c.SetTunnelAuth(key, auth)
	}
	return nil
}

// moveSecrets writes the secrets to the store and clears them in c, which is the
// copy that goes to the file. It does nothing when the file keeps them.
func (c *Config) moveSecrets() error {
	if c.secretsInFile() {
		return nil
	}
	store, account, err := c.store()
	if err != nil {
		return err
	}
	s := secrets{Token: c.Token, RefreshToken: c.RefreshToken, Tunnels: c.Tunnels}
	c.Token, c.RefreshToken, c.Tunnels = "", "", nil
	if s.Token == "" && s.RefreshToken == "" && len(s.Tunnels) == 0 {
		return store.Delete(account)
	}
	data, err := json.Marshal(s) //nolint:gosec // G117: this JSON goes only to the secret store
	if err != nil {
		return fmt.Errorf("encode secrets: %w", err)
	}
	return store.Set(account, string(data))
}

// Path returns the file path backing this config.
func (c *Config) Path() string { return c.path }

// AddTenant records a tenant slug if not already present.
func (c *Config) AddTenant(name string) {
	if slices.Contains(c.Tenants, name) {
		return
	}
	c.Tenants = append(c.Tenants, name)
}
