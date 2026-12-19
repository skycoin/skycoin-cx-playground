package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestBrowserStopLeavesNoProcess starts the headless browser, opens a tab so
// it has renderer processes, stops it and checks that none of the processes
// it started is still running and that its profile folder is gone.
func TestBrowserStopLeavesNoProcess(t *testing.T) {
	browser := envOr("BROWSERTEST_BROWSER", "/opt/brave.com/brave-nightly/brave")
	if _, err := os.Stat(browser); err != nil {
		t.Skip("no browser at", browser)
	}
	if _, err := os.Stat("/proc/self/stat"); err != nil {
		t.Skip("needs /proc")
	}
	b, err := browserStart(options{browser: browser})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.browserTabOpen(); err != nil {
		b.browserStop()
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	started := processDescendants(b.cmd.Process.Pid)
	if len(started) < 2 {
		b.browserStop()
		t.Fatalf("the browser started %d processes, want its children too", len(started))
	}
	b.browserStop()
	for pid, startTime := range started {
		if processStartTime(pid) == startTime {
			t.Errorf("process %d of the browser is still running after browserStop", pid)
		}
	}
	if _, err := os.Stat(b.profile); !os.IsNotExist(err) {
		t.Errorf("profile %s is still there after browserStop", b.profile)
	}
}

// TestBrowserEndsWhenRunnerKilled runs this test binary as a helper that
// starts the browser, kills the helper with SIGKILL so browserStop never
// runs, and checks that the browser does not outlive it.
func TestBrowserEndsWhenRunnerKilled(t *testing.T) {
	browser := envOr("BROWSERTEST_BROWSER", "/opt/brave.com/brave-nightly/brave")
	if os.Getenv("BROWSERTEST_HELPER") == "1" {
		b, err := browserStart(options{browser: browser})
		if err != nil {
			fmt.Println("error", err)
			os.Exit(1)
		}
		fmt.Println(b.cmd.Process.Pid, b.profile)
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	if runtime.GOOS != "linux" {
		t.Skip("Pdeathsig is Linux only")
	}
	if _, err := os.Stat(browser); err != nil {
		t.Skip("no browser at", browser)
	}
	helper := exec.Command(os.Args[0], "-test.run=^TestBrowserEndsWhenRunnerKilled$")
	helper.Env = append(os.Environ(), "BROWSERTEST_HELPER=1")
	stdout, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	var profile string
	if _, err := fmt.Fscan(stdout, &pid, &profile); err != nil {
		helper.Process.Kill()
		helper.Wait()
		t.Fatal("the helper did not start the browser:", err)
	}
	defer os.RemoveAll(profile)
	started := processDescendants(pid)
	helper.Process.Kill()
	helper.Wait()
	deadline := time.Now().Add(browserStopTimeout)
	for left := started; len(left) > 0; {
		for p, startTime := range left {
			if processStartTime(p) != startTime {
				delete(left, p)
			}
		}
		if time.Now().After(deadline) {
			for p := range left {
				t.Errorf("process %d of the browser outlived the killed runner", p)
				syscall.Kill(p, syscall.SIGKILL)
			}
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// processDescendants returns root and every process below it, by PID, with
// the start time of each so a reused PID is not mistaken for it.
func processDescendants(root int) map[int]string {
	parents := map[int]int{}
	paths, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, path := range paths {
		pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(path)))
		if fields := processStatFields(pid); len(fields) > 1 {
			parent, _ := strconv.Atoi(fields[1])
			parents[pid] = parent
		}
	}
	found := map[int]string{root: processStartTime(root)}
	for grew := true; grew; {
		grew = false
		for pid, parent := range parents {
			if _, seen := found[pid]; !seen {
				if _, under := found[parent]; under {
					found[pid] = processStartTime(pid)
					grew = true
				}
			}
		}
	}
	return found
}

// processStatFields returns the fields of /proc/<pid>/stat after the command
// name, so field 0 is the state and field 1 the parent PID. See proc(5).
func processStatFields(pid int) []string {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return nil
	}
	text := string(data)
	return strings.Fields(text[strings.LastIndexByte(text, ')')+1:])
}

// processStartTime is field 22 of /proc/<pid>/stat, or "" when the process
// is gone. A zombie counts as gone.
func processStartTime(pid int) string {
	fields := processStatFields(pid)
	if len(fields) < 20 || fields[0] == "Z" {
		return ""
	}
	return fields[19]
}
