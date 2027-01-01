//go:build unix

package server

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// A saved list keeps its owner and mode, and the lock file gets the same. Run
// as root, this also checks that root hands both files back to their owner.
func TestSaveKeepsAccess(t *testing.T) {
	r := Registry{filepath.Join(t.TempDir(), "customers.json")}
	lock := r.Path + ".lock"
	edit := func() {
		t.Helper()
		if err := r.Edit(func(l *Customers) error { *l = append(*l, &Customer{}); return nil }); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path string, uid int, mode os.FileMode) {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := int(info.Sys().(*syscall.Stat_t).Uid); got != uid || info.Mode().Perm() != mode {
			t.Errorf("%s: owner %d, mode %o; want %d, %o", filepath.Base(path), got, info.Mode().Perm(), uid, mode)
		}
	}
	edit()
	check(r.Path, os.Getuid(), 0o600)

	owner := os.Getuid()
	if owner == 0 {
		owner = 12345
	}
	if err := os.Chown(r.Path, owner, -1); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(r.Path, 0o640); err != nil {
		t.Fatal(err)
	}
	edit()
	check(r.Path, owner, 0o640)
	check(lock, owner, 0o640)

	// A link in place of the lock must not pass the access on.
	other := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, lock); err != nil {
		t.Fatal(err)
	}
	edit()
	check(other, os.Getuid(), 0o600)
}
