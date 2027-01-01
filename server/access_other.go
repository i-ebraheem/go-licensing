//go:build !unix

package server

import "os"

// On Windows, new files take the access rules of their folder.

func shareList(f *os.File, like os.FileInfo) {}

func shareLock(lock string, like os.FileInfo) {}
