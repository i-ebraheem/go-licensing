// Package filelock is an exclusive lock between processes, held on a file and
// released by the OS if the process dies.
package filelock

import (
	"os"
	"sync"
)

// queues has one *sync.Mutex per path. A goroutine that waits for the OS lock
// keeps a whole thread busy, and Go ends a process with too many threads, so
// only one goroutine per path waits there. The others wait here.
var queues sync.Map

// Lock blocks until this caller holds the lock on path (created if missing).
// Call unlock once to release it. On Unix a symbolic link is an error: root may
// lock a file in a folder where somebody else can put one.
func Lock(path string) (unlock func(), err error) {
	q, _ := queues.LoadOrStore(path, new(sync.Mutex))
	queue := q.(*sync.Mutex)
	queue.Lock()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|noFollow, 0o600)
	if err != nil {
		queue.Unlock()
		return nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		queue.Unlock()
		return nil, err
	}
	return func() { unlockFile(f); f.Close(); queue.Unlock() }, nil
}
