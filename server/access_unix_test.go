//go:build unix

package server

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func checkAccess(t *testing.T, path string, uid int, mode os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := int(info.Sys().(*syscall.Stat_t).Uid); got != uid || info.Mode().Perm() != mode {
		t.Errorf("%s: owner %d, mode %o; want %d, %o", filepath.Base(path), got, info.Mode().Perm(), uid, mode)
	}
}

func addOne(l *Customers) error { *l = append(*l, &Customer{}); return nil }

// A saved list keeps its owner and mode, and those who may write it may use the
// lock. Run as root, this also checks that root hands both files to the owner.
func TestSaveKeepsAccess(t *testing.T) {
	owner := os.Getuid()
	if owner == 0 {
		owner = 12345
	}
	r := Registry{filepath.Join(t.TempDir(), "customers.json")}
	lock := r.Path + ".lock"
	if err := os.Chown(filepath.Dir(r.Path), owner, -1); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("no such customer")
	if err := r.Edit(func(*Customers) error { return failed }); err != failed {
		t.Fatal(err)
	}
	checkAccess(t, lock, owner, 0o600) // also after an edit that saves nothing
	if err := r.Edit(addOne); err != nil {
		t.Fatal(err)
	}
	checkAccess(t, r.Path, owner, 0o600)

	for _, c := range []struct{ list, lock os.FileMode }{{0o640, 0o600}, {0o660, 0o660}, {0o644, 0o600}, {0o440, 0o600}} {
		if err := os.Chmod(r.Path, c.list); err != nil {
			t.Fatal(err)
		}
		for range 2 { // the first must not spoil the second
			if err := r.Edit(addOne); err != nil {
				t.Fatalf("mode %o: %v", c.list, err)
			}
		}
		checkAccess(t, r.Path, owner, c.list)
		checkAccess(t, lock, owner, c.lock)
	}
}

// Another name for somebody's file in place of the lock must not open that file.
func TestLockWithAnotherName(t *testing.T) {
	dir := t.TempDir()
	r, other := Registry{filepath.Join(dir, "customers.json")}, filepath.Join(dir, "other")
	for _, p := range []string{r.Path, other} {
		if err := os.WriteFile(p, []byte("[]"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(r.Path, 0o660); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(other, r.Path+".lock"); err != nil {
		t.Skip(err) // not every file system has hard links
	}
	if err := r.Edit(addOne); err != nil {
		t.Fatal(err)
	}
	checkAccess(t, other, os.Getuid(), 0o600)
}
