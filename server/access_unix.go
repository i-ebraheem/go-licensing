//go:build unix

package server

import (
	"os"
	"syscall"
)

// shareList gives f, the next version of the list, the access of the old one.
// Without an old list it belongs to the owner of the folder alone.
func shareList(f *os.File, like os.FileInfo) {
	mode := like.Mode().Perm()
	if like.IsDir() {
		mode = 0o600
	}
	giveAccess(f, like, mode)
}

// shareLock gives the lock file to the same owner. Only those who may write
// the list may open it: who can open it can hold the lock for ever. Root may
// run this in a folder where somebody else can swap files, so it works on an
// open file and only on one that has no other name.
func shareLock(lock string, like os.FileInfo) {
	f, err := os.OpenFile(lock, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || st.Nlink != 1 {
		return
	}
	mode := os.FileMode(0o600)
	if !like.IsDir() {
		write := like.Mode().Perm() & 0o022
		mode |= write | write<<1
	}
	giveAccess(f, like, mode)
}

// giveAccess sets the owner and group of f. Only root may change an owner;
// others can at most set a group they belong to. The mode follows only when
// the group did, or it would let the wrong one in.
func giveAccess(f *os.File, like os.FileInfo, mode os.FileMode) {
	st, ok := like.Sys().(*syscall.Stat_t)
	if !ok {
		return
	}
	uid, gid := int(st.Uid), int(st.Gid)
	if f.Chown(uid, gid) == nil || f.Chown(-1, gid) == nil {
		_ = f.Chmod(mode)
	}
}
