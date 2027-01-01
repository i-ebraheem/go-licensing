package filelock

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strconv"
	"sync"
	"testing"
	"time"
)

const processes, rounds = 4, 50

// count adds one to the number in a file, rounds times. Without a lock,
// processes that do this together lose some of the additions.
func count(t *testing.T, file string) {
	for range rounds {
		unlock, err := Lock(file + ".lock")
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(file)
		n, _ := strconv.Atoi(string(b))
		if err := os.WriteFile(file, []byte(strconv.Itoa(n+1)), 0o600); err != nil {
			t.Error(err)
		}
		unlock()
	}
}

// The test starts itself in other processes: a lock inside one process would
// not prove anything about the lock on the file.
func TestBetweenProcesses(t *testing.T) {
	if file := os.Getenv("FILELOCK_COUNT"); file != "" {
		count(t, file)
		return
	}
	file := filepath.Join(t.TempDir(), "count")
	var wg sync.WaitGroup
	for range processes {
		wg.Go(func() {
			c := exec.Command(os.Args[0], "-test.run=^TestBetweenProcesses$")
			c.Env = append(os.Environ(), "FILELOCK_COUNT="+file)
			if out, err := c.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
	wg.Wait()
	if b, _ := os.ReadFile(file); string(b) != strconv.Itoa(processes*rounds) {
		t.Errorf("counted %s, want %d", b, processes*rounds)
	}
}

// Many waiting goroutines must not take a thread each.
func TestWaitingIsCheap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	unlock, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	threads := pprof.Lookup("threadcreate").Count
	before := threads()
	var wg sync.WaitGroup
	for range 300 {
		wg.Go(func() {
			if unlock, err := Lock(path); err != nil {
				t.Error(err)
			} else {
				unlock()
			}
		})
	}
	time.Sleep(500 * time.Millisecond)
	if n := threads() - before; n > 25 {
		t.Errorf("300 waiting goroutines started %d threads", n)
	}
	unlock()
	wg.Wait()
}

func TestLockFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "lock")
	for range 2 { // the first failure must not block the second try
		if _, err := Lock(path); err == nil {
			t.Fatal("locked a file in a missing folder")
		}
	}
}

func TestLockFollowsNoLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("only administrators can make links")
	}
	dir := t.TempDir()
	target, path := filepath.Join(dir, "target"), filepath.Join(dir, "lock")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(path); err == nil {
		t.Error("locked through a link")
	}
	if _, err := os.Lstat(target); err == nil {
		t.Error("made the file that the link points to")
	}
}
