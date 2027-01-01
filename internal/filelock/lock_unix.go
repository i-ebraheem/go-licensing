//go:build unix && !aix && !solaris

package filelock

import (
	"os"
	"syscall"
)

const noFollow = syscall.O_NOFOLLOW

func lockFile(f *os.File) error {
	for {
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != syscall.EINTR {
			return err
		}
	}
}

func unlockFile(f *os.File) { syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }
