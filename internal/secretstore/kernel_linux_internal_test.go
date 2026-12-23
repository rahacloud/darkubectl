//go:build linux

package secretstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

// This test uses the real keyring of the kernel, with an account that no config
// file can have.
func TestKernelStoreKeepsOneSecretPerAccount(t *testing.T) {
	t.Parallel()

	s, err := Open(Kernel)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	account := filepath.Join(t.TempDir(), "config.yaml")
	// A container usually blocks the key system calls with seccomp. The CI runner
	// is a virtual machine and has them, so there the test must really run.
	_, err = s.Get(account)
	if blocked := errors.Is(err, unix.EPERM) || errors.Is(err, unix.ENOSYS); blocked && os.Getenv("CI") == "" {
		t.Skipf("no kernel keyring here: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(account) })
	checkStore(t, s, account)
}
