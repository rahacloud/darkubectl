package secretstore

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

const (
	// kernelKeyType is the plain key type: a payload that user space can read back.
	kernelKeyType = "user"
	// maxKernelPayload is the largest payload the kernel accepts for that type.
	maxKernelPayload = 32767
)

// kernelStore is the user keyring (@u) of the Linux kernel. The persistent
// keyring is the other one that outlives a session, but the kernel drops it
// after three days without use, and @u has no time limit.
type kernelStore struct{}

func openKernel() (Store, error) { return kernelStore{}, nil }

func (kernelStore) Get(account string) (string, error) {
	id, err := findKey(account)
	if err != nil {
		return "", err
	}
	buf := make([]byte, maxKernelPayload)
	n, err := unix.KeyctlBuffer(unix.KEYCTL_READ, id, buf, 0)
	if errors.Is(err, unix.EACCES) {
		// Only a process that possesses the key can read it, and it possesses the
		// key only if @u is linked to its session keyring. pam_keyinit makes that
		// link at login; a process that did not start from one (cron, some su
		// configurations) has to make it.
		if _, lerr := unix.KeyctlInt(unix.KEYCTL_LINK, unix.KEY_SPEC_USER_KEYRING, unix.KEY_SPEC_SESSION_KEYRING, 0, 0); lerr != nil {
			return "", fmt.Errorf("link the kernel user keyring to the session: %w", lerr)
		}
		n, err = unix.KeyctlBuffer(unix.KEYCTL_READ, id, buf, 0)
	}
	if err != nil {
		return "", fmt.Errorf("read the kernel keyring: %w", err)
	}
	return string(buf[:n]), nil
}

func (kernelStore) Set(account, secret string) error {
	// add_key updates the key in place when one with this description exists.
	if _, err := unix.AddKey(kernelKeyType, description(account), []byte(secret), unix.KEY_SPEC_USER_KEYRING); err != nil {
		return fmt.Errorf("write to the kernel keyring: %w", err)
	}
	return nil
}

func (kernelStore) Delete(account string) error {
	id, err := findKey(account)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := unix.KeyctlInt(unix.KEYCTL_UNLINK, id, unix.KEY_SPEC_USER_KEYRING, 0, 0); err != nil {
		return fmt.Errorf("delete from the kernel keyring: %w", err)
	}
	return nil
}

func description(account string) string { return service + ":" + account }

func findKey(account string) (int, error) {
	id, err := unix.KeyctlSearch(unix.KEY_SPEC_USER_KEYRING, kernelKeyType, description(account), 0)
	switch {
	case errors.Is(err, unix.ENOKEY), errors.Is(err, unix.EKEYEXPIRED), errors.Is(err, unix.EKEYREVOKED):
		return 0, ErrNotFound
	case err != nil:
		return 0, fmt.Errorf("search the kernel keyring: %w", err)
	}
	return id, nil
}
