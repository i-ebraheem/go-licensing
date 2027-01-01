//go:build !windows && (!unix || aix || solaris)

package filelock

import (
	"errors"
	"os"
)

const noFollow = 0

func lockFile(*os.File) error { return errors.New("file locks are not supported on this OS") }

func unlockFile(*os.File) {}
