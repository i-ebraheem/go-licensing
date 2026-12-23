// Package filelock is an exclusive lock between processes, held on a file and
// released by the OS if the process dies.
package filelock

import "os"

// Lock blocks until this caller holds the lock on path (created if missing).
// Call unlock to release it.
func Lock(path string) (unlock func(), err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		return nil, err
	}
	return func() { unlockFile(f); f.Close() }, nil
}
