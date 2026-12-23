//go:build !windows && (!unix || aix || solaris)

package filelock

import (
	"errors"
	"os"
)

func lockFile(*os.File) error { return errors.New("file locks are not supported on this OS") }

func unlockFile(*os.File) {}
