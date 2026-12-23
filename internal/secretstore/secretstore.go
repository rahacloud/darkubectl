// Package secretstore keeps darkubectl's credentials outside the config file, in
// a key store of the operating system.
package secretstore

import (
	"errors"
	"fmt"
	"strings"
)

// Names of the stores, as written in the config file.
const (
	// File keeps the secrets in the config file itself. There is no Store for it:
	// the config package handles it.
	File = "file"
	// Keyring is the keyring of the desktop: the macOS Keychain, the Secret
	// Service on Linux (GNOME Keyring, KWallet), the Credential Manager on Windows.
	Keyring = "keyring"
	// Kernel is the user keyring of the Linux kernel. It needs no desktop, no
	// D-Bus and no passphrase, which is what a server has, and it is only in
	// memory: a secret survives a logout but not a reboot.
	Kernel = "kernel"
)

// service names darkubectl's entries in a store that other programs share.
const service = "darkubectl"

var (
	// ErrNotFound is returned by Get when the store has no secret for the account.
	ErrNotFound = errors.New("secret not found")
	// ErrUnknownStore is returned by Open for a name that is not a store.
	ErrUnknownStore = errors.New("unknown secret store")
	// ErrUnsupported is returned by Open for a store this system does not have.
	ErrUnsupported = errors.New("secret store not available on this system")
)

// Store keeps one secret for each account.
type Store interface {
	// Get returns the secret of account, or ErrNotFound.
	Get(account string) (string, error)
	// Set stores the secret of account and replaces an earlier one.
	Set(account, secret string) error
	// Delete removes the secret of account. A missing secret is not an error.
	Delete(account string) error
}

// Names lists the stores a user can choose.
func Names() []string { return []string{File, Keyring, Kernel} }

// Open returns the store with the given name. File has no Store, so it is an
// unknown store here.
func Open(name string) (Store, error) {
	switch name {
	case Keyring:
		return keyringStore{}, nil
	case Kernel:
		return openKernel()
	default:
		return nil, fmt.Errorf("%w %q: use one of %s", ErrUnknownStore, name, strings.Join(Names(), ", "))
	}
}
