//go:build unix

package server

import (
	"os"
	"syscall"
)

// shareAccess gives tmp and the file called lock the owner, group and mode of
// like. Only root may change an owner; others can at most set a group they
// belong to. It works on open files and follows no link, because root may run
// it in a folder where somebody else can swap files.
func shareAccess(tmp *os.File, lock string, like os.FileInfo) {
	giveAccess(tmp, like)
	if f, err := os.OpenFile(lock, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0); err == nil {
		giveAccess(f, like)
		f.Close()
	}
}

// The mode follows only when the group did, or it would let the wrong one in.
func giveAccess(f *os.File, like os.FileInfo) {
	st, ok := like.Sys().(*syscall.Stat_t)
	if !ok {
		return
	}
	uid, gid := int(st.Uid), int(st.Gid)
	if f.Chown(uid, gid) == nil || f.Chown(-1, gid) == nil {
		_ = f.Chmod(like.Mode().Perm())
	}
}
