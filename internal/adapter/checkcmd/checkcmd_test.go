package checkcmd

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"javafreedom.org/synapsdlc/internal/core"
)

// The adapter that runs the check, tried without the command above
// it: the place of a run, the words that name a file of the target,
// what the command gets and gives, and what it leaves running.

func place(t *testing.T) (*Place, []string) {
	t.Helper()
	environ := []string{"XDG_CACHE_HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	p, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Remove)
	return p, environ
}

func shell(script string) []string { return []string{"sh", "-c", script} }

func TestThePlaceStandsBelowTheCacheOfThePerson(t *testing.T) {
	cache, home := t.TempDir(), t.TempDir()
	for name, c := range map[string]struct {
		environ []string
		below   string
	}{
		"XDG_CACHE_HOME":          {[]string{"HOME=" + home, "XDG_CACHE_HOME=" + cache}, filepath.Join(cache, "synapse", "check")},
		"HOME":                    {[]string{"HOME=" + home}, filepath.Join(home, ".cache", "synapse", "check")},
		"an empty XDG_CACHE_HOME": {[]string{"XDG_CACHE_HOME=", "HOME=" + home}, filepath.Join(home, ".cache", "synapse", "check")},
	} {
		p, err := NewPlace(c.environ, "clone")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if filepath.Dir(filepath.Dir(p.Merge)) != c.below || filepath.Base(p.Merge) != "merge" {
			t.Errorf("%s: the merge result goes to %s, expected <new>/merge below %s", name, p.Merge, c.below)
		}
		if !strings.HasPrefix(filepath.Base(filepath.Dir(p.Merge)), "clone-") {
			t.Errorf("%s: the directory %s does not start with the name of the clone", name, filepath.Dir(p.Merge))
		}
		entries, err := os.ReadDir(p.Merge)
		if err != nil || len(entries) != 0 {
			t.Errorf("%s: the merge directory is not there and empty: %v, %d entries", name, err, len(entries))
		}
		p.Remove()
	}
}

func TestNoPlaceWithoutACache(t *testing.T) {
	if p, err := NewPlace([]string{"PATH=/usr/bin"}, "clone"); err == nil {
		p.Remove()
		t.Error("a place was made although neither XDG_CACHE_HOME nor HOME is set")
	}
}

func TestTwoRunsShareNoPlace(t *testing.T) {
	environ := []string{"XDG_CACHE_HOME=" + t.TempDir()}
	first, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Remove()
	second, err := NewPlace(environ, "clone")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Remove()
	if first.Merge == second.Merge {
		t.Errorf("two runs got the same directory %s", first.Merge)
	}
}

func TestRemoveTakesWhatTheCheckLocked(t *testing.T) {
	p, environ := place(t)
	passed, err := p.Run(shell("mkdir -p deep/er && echo x > deep/er/file && chmod 0500 deep/er && chmod 0 deep"), environ, &bytes.Buffer{})
	if err != nil || !passed {
		t.Fatalf("the check did not run: %v", err)
	}
	p.Remove()
	if _, err := os.Stat(filepath.Dir(p.Merge)); !os.IsNotExist(err) {
		t.Errorf("the place %s is still there: %v", filepath.Dir(p.Merge), err)
	}
}

func TestAWordThatNamesAFileOfTheTarget(t *testing.T) {
	p, _ := place(t)
	check := []string{"tool", "--settings", "conf/settings.json", "--", "scripts/run.sh"}
	command, err := p.Command(check, []core.CheckFile{
		{Word: 2, Path: "conf/settings.json", Content: []byte("settings")},
		{Word: 4, Path: "scripts/run.sh", Content: []byte("#!/bin/sh\n"), Executable: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if check[2] != "conf/settings.json" {
		t.Error("the check of the rule file itself was changed")
	}
	for i, word := range command {
		if i != 2 && i != 4 && word != check[i] {
			t.Errorf("the word %d became %q", i, word)
		}
	}
	for word, want := range map[int]struct {
		content string
		perm    os.FileMode
	}{2: {"settings", 0o600}, 4: {"#!/bin/sh\n", 0o700}} {
		name := command[word]
		if !filepath.IsAbs(name) || strings.HasPrefix(name, p.Merge+string(filepath.Separator)) {
			t.Errorf("the word %d is %s: no path outside the merge result", word, name)
		}
		data, err := os.ReadFile(name) //nolint:gosec // G304: a file the test had written.
		if err != nil || string(data) != want.content {
			t.Errorf("the file %s holds %q, %v", name, data, err)
		}
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != want.perm {
			t.Errorf("the file %s has not the mode %o: %v", name, want.perm, err)
		}
	}
	p.Remove()
	if _, err := os.Stat(command[2]); !os.IsNotExist(err) {
		t.Errorf("the copy %s outlives the place", command[2])
	}
}

func TestTheStatusOfTheCheckDecides(t *testing.T) {
	p, environ := place(t)
	for script, want := range map[string]bool{"exit 0": true, "exit 1": false, "exit 77": false, "kill -9 $$": false} {
		passed, err := p.Run(shell(script), environ, &bytes.Buffer{})
		if err != nil || passed != want {
			t.Errorf("%q: passed %v, %v; expected %v", script, passed, err, want)
		}
	}
}

func TestACheckThatCannotStart(t *testing.T) {
	p, environ := place(t)
	if passed, err := p.Run(nil, environ, &bytes.Buffer{}); passed || err == nil {
		t.Errorf("no check: passed %v, %v", passed, err)
	}
	if passed, err := p.Run([]string{"no-such-program-of-synapse"}, environ, &bytes.Buffer{}); passed || err == nil {
		t.Errorf("a program that is not installed: passed %v, %v", passed, err)
	}
	if passed, err := p.Run([]string{"./missing"}, environ, &bytes.Buffer{}); passed || err == nil {
		t.Errorf("a path that is not there: passed %v, %v", passed, err)
	}
}

func TestTheCheckRunsInTheMergeResult(t *testing.T) {
	p, environ := place(t)
	var out bytes.Buffer
	if passed, err := p.Run(shell("pwd -P"), environ, &out); err != nil || !passed {
		t.Fatalf("passed %v, %v", passed, err)
	}
	want, err := filepath.EvalSymlinks(p.Merge)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != want {
		t.Errorf("the check ran in %q, expected %s", out.String(), want)
	}
}

func TestTheCheckGetsNoAgentAndNoInput(t *testing.T) {
	p, environ := place(t)
	environ = append(environ, "SSH_AUTH_SOCK=/run/agent", "KEPT=yes")
	var out bytes.Buffer
	passed, err := p.Run(shell(`echo "agent=${SSH_AUTH_SOCK-unset} kept=$KEPT"; read line; echo "read=$?"`), environ, &out)
	if err != nil || !passed {
		t.Fatalf("passed %v, %v", passed, err)
	}
	if got := out.String(); got != "agent=unset kept=yes\nread=1\n" {
		t.Errorf("the check saw %q", got)
	}
}

func TestTheOutputIsPlainText(t *testing.T) {
	p, environ := place(t)
	var out bytes.Buffer
	passed, err := p.Run(shell(`printf 'a\033[2Jb\rc\tdel\177\n'; printf 'e\010\n' >&2`), environ, &out)
	if err != nil || !passed {
		t.Fatalf("passed %v, %v", passed, err)
	}
	if got := out.String(); got != "a?[2Jb?c\tdel?\ne?\n" {
		t.Errorf("the output reached the person as %q", got)
	}
}

// Bytes that steer a terminal also come as characters of more than
// one byte, and some turn the direction of the text around.
func TestTheOutputHoldsNoControlCharacter(t *testing.T) {
	p, environ := place(t)
	var out bytes.Buffer
	passed, err := p.Run(shell(`printf 'a\302\2332Jb \2332J c\342\200\256d \342\201\246e \303\251\303\200\n'`), environ, &out)
	if err != nil || !passed {
		t.Fatalf("passed %v, %v", passed, err)
	}
	if got := out.String(); got != "a?2Jb ?2J c?d ?e \u00e9\u00c0\n" {
		t.Errorf("the output reached the person as %q", got)
	}
}

// The check has no terminal: it is a session of its own.
func TestTheCheckIsASessionOfItsOwn(t *testing.T) {
	p, environ := place(t)
	var out bytes.Buffer
	passed, err := p.Run(shell(`set -- $(cat /proc/$$/stat); test "$6" = "$$"`), environ, &out)
	if err != nil || !passed {
		t.Errorf("passed %v, %v\n%s", passed, err, out.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("the output is gone") }

// Where the output of the check cannot be written, the run ends and
// says so; it does not wait on a check that waits to be read.
func TestAnOutputThatCannotBeWrittenEndsTheRun(t *testing.T) {
	p, environ := place(t)
	type result struct {
		passed bool
		err    error
	}
	done := make(chan result, 1)
	go func() {
		passed, err := p.Run(shell("yes | head -c 400000; sleep 300"), environ, brokenWriter{})
		done <- result{passed, err}
	}()
	select {
	case r := <-done:
		if r.passed || r.err == nil || !strings.Contains(r.err.Error(), "the output is gone") {
			t.Errorf("the run answered passed %v, %v", r.passed, r.err)
		}
	case <-time.After(8 * time.Second):
		t.Error("the run still waits")
	}
}

// The directory of the checks is the person's own: a link in its
// place would send the merge result elsewhere.
func TestAPlaceIsNotMadeThroughALink(t *testing.T) {
	cache := t.TempDir()
	if err := os.MkdirAll(filepath.Join(cache, "synapse"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(cache, "synapse", "check")); err != nil {
		t.Fatal(err)
	}
	if p, err := NewPlace([]string{"XDG_CACHE_HOME=" + cache}, "name"); err == nil {
		p.Remove()
		t.Error("a place was made below a symbolic link")
	}
}

// A program is looked up in the absolute directories of PATH: never
// in the merge result, which the branch fills.
func TestAProgramIsNotTakenFromTheMergeResult(t *testing.T) {
	p, _ := place(t)
	tool := filepath.Join(p.Merge, "tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho of the branch\n"), 0o700); err != nil { //nolint:gosec // G306: a program has to be executable.
		t.Fatal(err)
	}
	for _, path := range []string{"", ".", ":/nowhere", "bin:.:"} {
		environ := []string{"PATH=" + path}
		if Installed("tool", environ) {
			t.Errorf("PATH=%q: the program of the merge result counts as installed", path)
		}
		var out bytes.Buffer
		if passed, err := p.Run([]string{"tool"}, environ, &out); passed || err == nil || out.Len() != 0 {
			t.Errorf("PATH=%q: passed %v, %v, output %q", path, passed, err, out.String())
		}
	}
}

func TestInstalledNeedsAFileThatRuns(t *testing.T) {
	dir := t.TempDir()
	environ := []string{"PATH=" + dir}
	if err := os.WriteFile(filepath.Join(dir, "data"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tool"), nil, 0o700); err != nil { //nolint:gosec // G306: a program has to be executable.
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"tool": true, "data": false, "folder": false, "absent": false} {
		if Installed(name, environ) != want {
			t.Errorf("%s: installed is %v", name, !want)
		}
	}
	// The last PATH of the environment is the one the command gets.
	if Installed("tool", []string{"PATH=" + dir, "PATH=/nowhere"}) {
		t.Error("the first of two PATH entries was read")
	}
}

// left reads the id of the process a check left running, and stops
// that process at the end of the test whatever the adapter did.
func left(t *testing.T, p *Place) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(p.Merge, "pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// stopped says whether a process has ended; one that waits for its
// parent to ask has ended as well.
func stopped(pid int) bool {
	for range 100 {
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			return true
		}
		if rest := string(stat[bytes.LastIndexByte(stat, ')')+1:]); strings.HasPrefix(rest, " Z") {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// within runs the check and fails where it has not ended in time.
func within(t *testing.T, p *Place, command, environ []string, out *bytes.Buffer) bool {
	t.Helper()
	type result struct {
		passed bool
		err    error
	}
	done := make(chan result, 1)
	go func() {
		passed, err := p.Run(command, environ, out)
		done <- result{passed, err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		return r.passed
	case <-time.After(8 * time.Second):
		pid := left(t, p)
		_ = syscall.Kill(pid, syscall.SIGKILL)
		<-done
		t.Fatal("the check command has ended, and the run still waits for what it left")
		return false
	}
}

func TestAProcessTheCheckLeavesIsStopped(t *testing.T) {
	for script, want := range map[string]bool{
		"sleep 300 > /dev/null 2>&1 & echo $! > pid":         true,
		"sleep 300 > /dev/null 2>&1 & echo $! > pid; exit 3": false,
	} {
		p, environ := place(t)
		var out bytes.Buffer
		if passed := within(t, p, shell(script), environ, &out); passed != want {
			t.Errorf("%q: passed %v", script, passed)
		}
		if pid := left(t, p); !stopped(pid) {
			t.Errorf("%q: the process %d still runs after the check", script, pid)
		}
	}
}

// A process that holds the output of the check does not keep the run
// waiting, and what the check wrote before still arrives.
func TestAProcessThatHoldsTheOutputIsStopped(t *testing.T) {
	p, environ := place(t)
	var out bytes.Buffer
	if !within(t, p, shell("sleep 300 & echo $! > pid; echo done"), environ, &out) {
		t.Error("the check did not pass")
	}
	if pid := left(t, p); !stopped(pid) {
		t.Errorf("the process %d still runs after the check", pid)
	}
	if out.String() != "done\n" {
		t.Errorf("the output is %q", out.String())
	}
}

// A process in a session of its own left the group and is not
// stopped; the run does not wait for its output.
func TestAProcessThatLeftTheGroupIsNotWaitedFor(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("setsid is not installed")
	}
	p, environ := place(t)
	var out bytes.Buffer
	if !within(t, p, shell("setsid sh -c 'echo $$ > pid; exec sleep 300' & while ! test -s pid; do sleep 0.05; done; echo done"), environ, &out) {
		t.Error("the check did not pass")
	}
	left(t, p)
	if out.String() != "done\n" {
		t.Errorf("the output is %q", out.String())
	}
}

// The terminal sends its signals to synapse and not to the group of
// the check: synapse stops the check and says so.
func TestASignalToSynapseStopsTheCheck(t *testing.T) {
	stoppedBy(t, syscall.SIGINT, "interrupt")
}

// A closed output and a quit end a Go program unless it listens.
func TestAQuitOrABrokenPipeStopsTheCheck(t *testing.T) {
	stoppedBy(t, syscall.SIGQUIT, "quit")
	stoppedBy(t, syscall.SIGPIPE, "broken pipe")
}

func stoppedBy(t *testing.T, sent syscall.Signal, word string) {
	t.Helper()
	// The test itself listens as well, so that the signal ends no
	// test run where the adapter does not listen.
	own := make(chan os.Signal, 1)
	signal.Notify(own, sent)
	defer signal.Stop(own)

	p, environ := place(t)
	type result struct {
		passed bool
		err    error
	}
	done := make(chan result, 1)
	var out bytes.Buffer
	go func() {
		passed, err := p.Run(shell("sleep 300 & echo $! > pid.new; mv pid.new pid; wait"), environ, &out)
		done <- result{passed, err}
	}()
	for range 400 {
		if _, err := os.Stat(filepath.Join(p.Merge, "pid")); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	pid := left(t, p)
	if err := syscall.Kill(os.Getpid(), sent); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.passed || r.err == nil || !strings.Contains(r.err.Error(), word) {
			t.Errorf("the run answered passed %v, %v; expected an error that names the signal", r.passed, r.err)
		}
	case <-time.After(8 * time.Second):
		_ = syscall.Kill(pid, syscall.SIGKILL)
		<-done
		t.Fatal("the signal did not end the run")
	}
	if !stopped(pid) {
		t.Errorf("the process %d still runs after the signal", pid)
	}
}
