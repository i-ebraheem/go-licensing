# filelock

## Overview
An exclusive lock between processes, held on a file. The [server](../../server/CLAUDE.md) package uses it so that several processes can edit one customer list safely.

## Interface
- `Lock(path string) (unlock func(), err error)`: blocks until the caller holds the lock on `path`; call `unlock` to release it. `[filelock.go:Lock]`

## Invariants
- The lock is exclusive on every supported OS: `LOCK_EX` on Unix, `LOCKFILE_EXCLUSIVE_LOCK` on Windows. `[lock_unix.go:lockFile]` `[lock_windows.go:lockfileExclusiveLock]`
- A `flock` interrupted by a signal (`EINTR`) is retried, not reported as an error. `[lock_unix.go:lockFile]`
- On Unix a symbolic link at `path` is an error, so a planted link cannot make root create or lock another file. `[lock_unix.go:noFollow]` `[filelock.go:Lock]`
- When locking fails, the file is closed and no `unlock` function is returned. `[filelock.go:Lock]`
- An OS without support (including AIX and Solaris) gets an error, never a lock that does nothing. `[lock_other.go:lockFile]`
- The OS releases the lock when the process dies, so a leftover lock file is harmless. `[filelock.go:package filelock]`
- Callers in the same process queue on a mutex per path first, so at most one goroutine per path waits in the OS and holds a thread. Different spellings of one path have different queues but still exclude each other. `[filelock.go:queues]` `[filelock.go:Lock]`
- Locking a path that the caller already holds blocks forever, and `unlock` may be called only once. `[filelock.go:Lock]`
- Each `lock_*.go` file defines both `lockFile` and `unlockFile`; the build tags must select exactly one file per OS. `[lock_unix.go:unlockFile]` `[lock_windows.go:unlockFile]` `[lock_other.go:unlockFile]`

## Side Effects
- Keeps one small mutex per path for the life of the process. `[filelock.go:queues]`
- Creates the lock file with mode 0600 if it is missing, and does not delete it on unlock. `[filelock.go:Lock]`
- Blocks the calling goroutine with no timeout or context. `[filelock.go:Lock]`
- Calls `flock` on Unix, and `LockFileEx`/`UnlockFileEx` in `kernel32.dll` on Windows. `[lock_unix.go:lockFile]` `[lock_windows.go:procLockFileEx]` `[lock_windows.go:procUnlockFileEx]`

## Verification
- Run: `go test ./...` from the repository root. The tests start the test binary again to check the lock between processes.
- Run: `GOOS=windows go vet ./...` after changing `lock_windows.go`.
