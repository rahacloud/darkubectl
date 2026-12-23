package secretstore

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// keyringStore is the keyring of the desktop session.
type keyringStore struct{}

func (keyringStore) Get(account string) (string, error) {
	secret, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read the system keyring: %w", err)
	}
	return secret, nil
}

func (keyringStore) Set(account, secret string) error {
	if err := keyring.Set(service, account, secret); err != nil {
		return fmt.Errorf("write to the system keyring: %w", err)
	}
	return nil
}

func (keyringStore) Delete(account string) error {
	if err := keyring.Delete(service, account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("delete from the system keyring: %w", err)
	}
	return nil
}
