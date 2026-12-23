//go:build !linux

package secretstore

import "fmt"

func openKernel() (Store, error) {
	return nil, fmt.Errorf("%w: %q is the keyring of the Linux kernel; use %q here", ErrUnsupported, Kernel, Keyring)
}
