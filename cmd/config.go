package cmd

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/rahacloud/darkubectl/internal/secretstore"
	"github.com/urfave/cli/v3"
)

// minRedactLen is the shortest token length shown partially rather than as ****.
const minRedactLen = 8

func newConfigCommand() *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "Manage darkubectl configuration (token and tenants)",
		Commands: []*cli.Command{
			{
				Name:   "view",
				Usage:  "Show the current configuration (token redacted)",
				Action: configViewAction,
			},
			{
				Name:      "set-token",
				Usage:     "Store the account API key",
				ArgsUsage: "TOKEN",
				Action:    configSetTokenAction,
			},
			{
				Name:      "use-tenant",
				Usage:     "Set the active tenant (organization)",
				ArgsUsage: "NAME",
				Action:    configUseTenantAction,
			},
			{
				Name:      "add-tenant",
				Usage:     "Record a tenant (organization) slug",
				ArgsUsage: "NAME",
				Action:    configAddTenantAction,
			},
			{
				Name:      "use-store",
				Usage:     "Select where the credentials are kept, and move them there",
				ArgsUsage: strings.Join(secretstore.Names(), "|"),
				Description: "file     the config file, as plain text with mode 0600 (the default)\n" +
					"keyring  the macOS Keychain, the Secret Service of a Linux desktop, or the\n" +
					"         Windows Credential Manager\n" +
					"kernel   the user keyring of the Linux kernel, for a server without a desktop;\n" +
					"         it is only in memory, so log in again after a reboot\n\n" +
					"This moves the API key, the refresh token and the tunnel credentials. The other\n" +
					"settings stay in the config file.",
				Action: configUseStoreAction,
			},
		},
	}
}

func configViewAction(_ context.Context, cmd *cli.Command) error {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "config:         %s\n", cfg.Path())
	fmt.Fprintf(os.Stdout, "token:          %s\n", redact(cfg.Token))
	fmt.Fprintf(os.Stdout, "secret-store:   %s\n", cmp.Or(cfg.SecretStore, secretstore.File))
	fmt.Fprintf(os.Stdout, "current-tenant: %s\n", orDash(cfg.CurrentTenant))
	fmt.Fprintf(os.Stdout, "base-url:       %s\n", orDash(cfg.BaseURL))
	fmt.Fprintf(os.Stdout, "tenants:        %v\n", cfg.Tenants)
	return nil
}

func configSetTokenAction(_ context.Context, cmd *cli.Command) error {
	token := cmd.Args().First()
	if token == "" {
		return errors.New("a TOKEN argument is required")
	}
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	cfg.SetToken(token)
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "token saved to %s\n", cfg.SecretLocation())
	return nil
}

func configUseTenantAction(_ context.Context, cmd *cli.Command) error {
	name := cmd.Args().First()
	if name == "" {
		return errors.New("a tenant NAME argument is required")
	}
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	cfg.SetCurrentTenant(name)
	cfg.AddTenant(name)
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "switched to tenant %q\n", name)
	return nil
}

func configAddTenantAction(_ context.Context, cmd *cli.Command) error {
	name := cmd.Args().First()
	if name == "" {
		return errors.New("a tenant NAME argument is required")
	}
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	cfg.AddTenant(name)
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "added tenant %q\n", name)
	return nil
}

func configUseStoreAction(_ context.Context, cmd *cli.Command) error {
	name := cmd.Args().First()
	if name == "" {
		return fmt.Errorf("a store argument is required: %s", strings.Join(secretstore.Names(), ", "))
	}
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	if err := cfg.UseSecretStore(name); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "credentials are now kept in %s\n", cfg.SecretLocation())
	return nil
}

func redact(s string) string {
	switch {
	case s == "":
		return "(unset)"
	case len(s) <= minRedactLen:
		return "****"
	default:
		return s[:4] + "…" + s[len(s)-4:]
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
