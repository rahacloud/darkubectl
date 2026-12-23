package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rahacloud/darkubectl/internal/secretstore"
)

var errStoreDown = errors.New("store is down")

// memoryStore stands in for a key store of the operating system.
type memoryStore struct {
	entries map[string]string
	setErr  error
}

func (m *memoryStore) Get(account string) (string, error) {
	secret, ok := m.entries[account]
	if !ok {
		return "", secretstore.ErrNotFound
	}
	return secret, nil
}

func (m *memoryStore) Set(account, secret string) error {
	if m.setErr != nil {
		return m.setErr
	}
	m.entries[account] = secret
	return nil
}

func (m *memoryStore) Delete(account string) error {
	delete(m.entries, account)
	return nil
}

// memoryStores opens an own memoryStore for each store name.
type memoryStores map[string]*memoryStore

func newMemoryStores() memoryStores {
	return memoryStores{
		secretstore.Keyring: {entries: map[string]string{}},
		secretstore.Kernel:  {entries: map[string]string{}},
	}
}

func (m memoryStores) open(name string) (secretstore.Store, error) {
	if s, ok := m[name]; ok {
		return s, nil
	}
	return nil, secretstore.ErrUnknownStore
}

func mustLoad(t *testing.T, path string, stores memoryStores) *Config {
	t.Helper()
	c, err := load(path, stores.open)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return c
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: a path in the test's own temporary directory
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	return string(data)
}

// savedConfig writes a config file that holds one secret of each kind.
func savedConfig(t *testing.T, stores memoryStores) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	c := mustLoad(t, path, stores)
	c.SetToken("api-key-1")
	c.SetRefreshToken("refresh-1")
	c.SetCurrentTenant("acme")
	c.SetTunnelAuth("acme/tunnel", "tunnel:auth-1")
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	return path
}

func checkSecrets(t *testing.T, c *Config) {
	t.Helper()
	if c.Token != "api-key-1" || c.RefreshToken != "refresh-1" || c.TunnelAuth("acme/tunnel") != "tunnel:auth-1" {
		t.Errorf("secrets = %q, %q, %q, want the saved ones", c.Token, c.RefreshToken, c.TunnelAuth("acme/tunnel"))
	}
	if c.CurrentTenant != "acme" {
		t.Errorf("CurrentTenant = %q, want acme", c.CurrentTenant)
	}
}

func checkNoSecretInFile(t *testing.T, path string) {
	t.Helper()
	data := readFile(t, path)
	for _, secret := range []string{"api-key-1", "refresh-1", "auth-1"} {
		if strings.Contains(data, secret) {
			t.Errorf("the config file holds %q:\n%s", secret, data)
		}
	}
}

func TestUseSecretStoreMovesTheSecretsBetweenStores(t *testing.T) {
	t.Parallel()

	stores := newMemoryStores()
	path := savedConfig(t, stores)
	if strings.Contains(readFile(t, path), "secret-store") {
		t.Error("the default store must not add a line to the config file")
	}

	for _, name := range []string{secretstore.Keyring, secretstore.Kernel, secretstore.Kernel} {
		if err := mustLoad(t, path, stores).UseSecretStore(name); err != nil {
			t.Fatalf("UseSecretStore(%s): %v", name, err)
		}
		checkNoSecretInFile(t, path)
		checkSecrets(t, mustLoad(t, path, stores))
		for other, s := range stores {
			if want := other == name; (len(s.entries) == 1) != want {
				t.Errorf("after the move to %s, store %s has %d entries", name, other, len(s.entries))
			}
		}
	}

	if err := mustLoad(t, path, stores).UseSecretStore(secretstore.File); err != nil {
		t.Fatalf("UseSecretStore(file): %v", err)
	}
	if n := len(stores[secretstore.Kernel].entries); n != 0 {
		t.Errorf("the kernel store still has %d entries", n)
	}
	checkSecrets(t, mustLoad(t, path, stores))
}

func TestUseSecretStoreKeepsTheSecretsWhenTheNewStoreFails(t *testing.T) {
	t.Parallel()

	stores := newMemoryStores()
	path := savedConfig(t, stores)
	stores[secretstore.Kernel].setErr = errStoreDown

	c := mustLoad(t, path, stores)
	if err := c.UseSecretStore(secretstore.Kernel); !errors.Is(err, errStoreDown) {
		t.Fatalf("UseSecretStore = %v, want errStoreDown", err)
	}
	if err := c.UseSecretStore("vault"); !errors.Is(err, secretstore.ErrUnknownStore) {
		t.Errorf("UseSecretStore(vault) = %v, want ErrUnknownStore", err)
	}
	checkSecrets(t, c)
	checkSecrets(t, mustLoad(t, path, stores))
}

// A reboot empties the kernel keyring. The rest of the config must still load,
// so that `login` can fill it again.
func TestLoadWithAnEmptyStoreKeepsTheSettings(t *testing.T) {
	t.Parallel()

	stores := newMemoryStores()
	path := savedConfig(t, stores)
	if err := mustLoad(t, path, stores).UseSecretStore(secretstore.Kernel); err != nil {
		t.Fatalf("UseSecretStore: %v", err)
	}
	clear(stores[secretstore.Kernel].entries)

	c := mustLoad(t, path, stores)
	if c.Token != "" || c.RefreshToken != "" || c.CurrentTenant != "acme" || c.SecretStore != secretstore.Kernel {
		t.Errorf("config = %+v, want only the settings", c)
	}
}

func TestSaveMovesASecretThatIsStillInTheFile(t *testing.T) {
	t.Parallel()

	stores := newMemoryStores()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("token: api-key-1\nsecret-store: kernel\n"), filePerm); err != nil {
		t.Fatal(err)
	}
	c := mustLoad(t, path, stores)
	if c.Token != "api-key-1" {
		t.Fatalf("Token = %q, want the one in the file", c.Token)
	}
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	checkNoSecretInFile(t, path)
	if got := mustLoad(t, path, stores).Token; got != "api-key-1" {
		t.Errorf("Token = %q after the move", got)
	}
}

func TestSaveDoesNotWriteValuesFromTheEnvironment(t *testing.T) {
	stores := newMemoryStores()
	path := savedConfig(t, stores)
	t.Setenv("DARKUBE_TOKEN", "env-token")
	t.Setenv("DARKUBE_REFRESH_TOKEN", "env-refresh")
	t.Setenv("DARKUBE_ORG", "env-org")
	t.Setenv("DARKUBE_SECRET_STORE", secretstore.Kernel)

	c := mustLoad(t, path, stores)
	if c.Token != "env-token" || c.RefreshToken != "env-refresh" || c.CurrentTenant != "env-org" {
		t.Fatalf("config = %+v, want the environment to win", c)
	}
	if c.SecretStore != "" {
		t.Errorf("SecretStore = %q, want the environment to be ignored", c.SecretStore)
	}
	c.AddTenant("other")
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data := readFile(t, path)
	if strings.Contains(data, "env-") {
		t.Errorf("the config file holds a value from the environment:\n%s", data)
	}
	for _, want := range []string{"api-key-1", "refresh-1", "current-tenant: acme", "other"} {
		if !strings.Contains(data, want) {
			t.Errorf("the config file lost %q:\n%s", want, data)
		}
	}
}

// Setting a value explicitly must save it, also when it is equal to the value in
// the environment.
func TestSetterSavesAValueEqualToTheEnvironment(t *testing.T) {
	t.Setenv("DARKUBE_TOKEN", "env-token")
	t.Setenv("DARKUBE_ORG", "env-org")

	path := filepath.Join(t.TempDir(), "config.yaml")
	c := mustLoad(t, path, newMemoryStores())
	c.SetToken("env-token")
	c.SetCurrentTenant("env-org")
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data := readFile(t, path)
	if !strings.Contains(data, "token: env-token") || !strings.Contains(data, "current-tenant: env-org") {
		t.Errorf("the config file lacks the explicit values:\n%s", data)
	}
}
