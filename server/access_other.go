//go:build !unix

package server

import "os"

// shareAccess does nothing: on Windows, new files take the access rules of
// their folder.
func shareAccess(tmp *os.File, lock string, like os.FileInfo) {}
