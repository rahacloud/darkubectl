package secretstore

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

// checkStore runs the contract that the config package relies on.
func checkStore(t *testing.T, s Store, account string) {
	t.Helper()

	if _, err := s.Get(account); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get before Set = %v, want ErrNotFound", err)
	}
	if err := s.Delete(account); err != nil {
		t.Errorf("Delete of a missing secret = %v, want nil", err)
	}
	for _, want := range []string{"first", "a second, longer secret"} {
		if err := s.Set(account, want); err != nil {
			t.Fatalf("Set: %v", err)
		}
		if got, err := s.Get(account); err != nil || got != want {
			t.Errorf("Get = %q, %v, want %q", got, err, want)
		}
	}
	if err := s.Delete(account); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(account); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Delete = %v, want ErrNotFound", err)
	}
}

//nolint:paralleltest // MockInit replaces the provider of the whole process
func TestKeyringStoreKeepsOneSecretPerAccount(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockRestore)
	checkStore(t, keyringStore{}, "test")
}

func TestOpenRejectsUnknownStore(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", File, "vault"} {
		if _, err := Open(name); !errors.Is(err, ErrUnknownStore) {
			t.Errorf("Open(%q) = %v, want ErrUnknownStore", name, err)
		}
	}
}
