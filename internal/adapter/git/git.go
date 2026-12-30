// Package git is the adapter that reads a repository with the git
// program and its plumbing commands (ADR-0004, ADR-0006).
package git

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"javafreedom.org/synapsdlc/internal/core"
)

// Repository reads one clone. It implements core.Repository.
type Repository struct {
	dir    string
	common string // the directory that holds the clone's own configuration
	batch  *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	trees  *checker // the program that checks trees, where one runs
}

// Open opens the repository that holds dir.
func Open(dir string) (*Repository, error) {
	r := &Repository{dir: dir}
	out, err := r.git(nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, fmt.Errorf("%s is no Git repository: %w", dir, err)
	}
	r.common = strings.TrimSuffix(string(out), "\n")
	if err := r.checksObjects(); err != nil {
		return nil, err
	}
	return r, nil
}

// checksObjects makes sure that the installed Git applies its strict
// checks in git hash-object, which it does from the version 2.40 on.
// An older Git would pass every object, and A1 and P8 with it.
func (r *Repository) checksObjects() error {
	n, err := r.IDLength()
	if err != nil {
		return err
	}
	entry := append([]byte("100644 a\x00"), make([]byte, n/2)...)
	problem, err := r.Strict("tree", append(entry, entry...))
	if err != nil {
		return err
	}
	if problem == "" {
		return errors.New("the installed Git does not check an object in git hash-object; verify needs Git 2.40 or later")
	}
	return nil
}

// Close ends the program that reads the objects.
func (r *Repository) Close() {
	if r.batch != nil {
		// The objects are read; how the program ends says nothing more.
		_ = r.in.Close()
		_ = r.batch.Wait()
		r.batch = nil
	}
	if r.trees != nil {
		_ = r.trees.end() // the trees are checked; how the program ends says nothing more
		r.trees = nil
	}
}

// command prepares git without the user's and the system's
// configuration, with replacement refs switched off and without a
// commit-graph file (L6). It reads the clone and nothing else: git
// loads no object that a partial clone lacks, and asks for no
// password. No hook of the clone runs, and not the program that the
// clone names to watch its working tree.
func (r *Repository) command(args ...string) *exec.Cmd {
	//nolint:gosec // G204: the program is git, and its arguments are the adapter's own.
	cmd := exec.Command("git", append([]string{"-C", r.dir, "-c", "core.commitGraph=false", "-c", "core.hooksPath=" + os.DevNull, "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Env = environ()
	return cmd
}

// environ is the environment of every git the adapter starts.
func environ() []string {
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"LC_ALL=C",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
	}
	if tmp := os.Getenv("TMPDIR"); tmp != "" {
		// Where git writes a temporary file, as for a signature.
		env = append(env, "TMPDIR="+tmp)
	}
	return env
}

func (r *Repository) git(stdin []byte, args ...string) ([]byte, error) {
	cmd := r.command(args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, &gitError{args: args, err: err, stderr: strings.TrimSpace(stderr.String())}
	}
	return out, nil
}

type gitError struct {
	args   []string
	err    error
	stderr string
}

func (e *gitError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(e.args, " "), e.err, e.stderr)
}

func (e *gitError) Unwrap() error { return e.err }

// Refused names what makes the history another than the objects
// state: a shallow clone or grafts (L6).
func (r *Repository) Refused() (string, error) {
	out, err := r.git(nil, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(string(out)) != "false" {
		return "the repository is a shallow clone", nil
	}
	if info, err := os.Stat(filepath.Join(r.common, "info", "grafts")); err == nil && info.Size() > 0 {
		return "the repository has grafts", nil
	}
	return "", nil
}

// IDLength returns the length of an id in the object format.
func (r *Repository) IDLength() (int, error) {
	out, err := r.git(nil, "rev-parse", "--show-object-format")
	if err != nil {
		return 0, err
	}
	switch format := strings.TrimSpace(string(out)); format {
	case "sha1":
		return 40, nil
	case "sha256":
		return 64, nil
	default:
		return 0, fmt.Errorf("the object format %q is unknown", format)
	}
}

// Ref reads exactly the named ref and never looks a short name up.
func (r *Repository) Ref(name string) (string, bool, error) {
	if !strings.HasPrefix(name, "refs/") || strings.ContainsAny(name, "*?[\\ \t\n") {
		return "", false, fmt.Errorf("%q is no full ref name", name)
	}
	out, err := r.git(nil, "for-each-ref", "--format=%(objectname) %(refname)", "--", name)
	if err != nil {
		return "", false, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if id, ref, ok := strings.Cut(line, " "); ok && ref == name {
			return id, true, nil
		}
	}
	return "", false, nil
}

// RemoteBranches returns the full refs of the branches of remotes
// that have the name: <branch>, or <remote>/<branch>.
func (r *Repository) RemoteBranches(name string) ([]string, error) {
	out, err := r.git(nil, "for-each-ref", "--format=%(refname)", "--", "refs/remotes/")
	if err != nil {
		return nil, err
	}
	var refs []string
	for _, ref := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		short := strings.TrimPrefix(ref, "refs/remotes/")
		// <remote>/HEAD is the head of the remote and no branch.
		if _, branch, ok := strings.Cut(short, "/"); ok && branch != "HEAD" && (short == name || branch == name) {
			refs = append(refs, ref)
		}
	}
	return refs, nil
}

// Object returns an object as the repository holds it.
func (r *Repository) Object(id string) (string, []byte, bool, error) {
	for _, c := range []byte(id) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", nil, false, fmt.Errorf("%q is no object id", id)
		}
	}
	if r.batch == nil {
		cmd := r.command("cat-file", "--batch")
		in, err := cmd.StdinPipe()
		if err != nil {
			return "", nil, false, err
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return "", nil, false, err
		}
		if err := cmd.Start(); err != nil {
			return "", nil, false, err
		}
		r.batch, r.in, r.out = cmd, in, bufio.NewReader(out)
	}
	if _, err := io.WriteString(r.in, id+"\n"); err != nil {
		return "", nil, false, err
	}
	header, err := r.out.ReadString('\n')
	if err != nil {
		return "", nil, false, fmt.Errorf("git cat-file: %w", err)
	}
	fields := strings.Fields(header)
	if len(fields) == 2 && fields[1] == "missing" {
		return "", nil, false, nil
	}
	if len(fields) != 3 || fields[0] != id {
		return "", nil, false, fmt.Errorf("git cat-file answers %q for %s", strings.TrimSpace(header), id)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil {
		return "", nil, false, fmt.Errorf("git cat-file answers %q for %s", strings.TrimSpace(header), id)
	}
	data := make([]byte, size+1)
	if _, err := io.ReadFull(r.out, data); err != nil {
		return "", nil, false, fmt.Errorf("git cat-file: %w", err)
	}
	return fields[1], data[:size], true, nil
}

// Strict runs the strict checks of the installed Git on the bytes of
// one object. git hash-object applies them without reading any
// setting of the repository. Only what git says of a check is an
// answer: where it dies or fails for another reason, it checked
// nothing.
func (r *Repository) Strict(kind string, data []byte) (string, error) {
	if kind == "tree" {
		// A run reads a tree for every commit below the root (L2).
		return r.strictTree(data)
	}
	if data == nil {
		data = []byte{}
	}
	_, err := r.git(data, "hash-object", "-t", kind, "--stdin")
	if err == nil {
		return "", nil
	}
	var failed *gitError
	var exit *exec.ExitError
	if errors.As(err, &failed) && errors.As(err, &exit) && exit.Exited() {
		if problem := fsckProblem(failed.stderr); problem != "" {
			return problem, nil
		}
	}
	return "", err
}

// fsckProblem returns what git hash-object says against an object in
// the first line it writes, or an empty string.
func fsckProblem(stderr string) string {
	first := strings.SplitN(stderr, "\n", 2)[0]
	problem, _ := strings.CutPrefix(first, "error: object fails fsck: ")
	if problem == first {
		return ""
	}
	return problem
}

// checker is a git hash-object that checks one tree after the other:
// it reads the name of a file and answers with the id of the object,
// or says what it has against the object and ends. So a tree that
// passes costs no program of its own.
type checker struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	stderr bytes.Buffer
	dir    string // holds the one file the trees are written to
}

func (r *Repository) checker() (*checker, error) {
	dir, err := os.MkdirTemp("", "synapse-strict")
	if err != nil {
		return nil, err
	}
	c := &checker{dir: dir}
	c.cmd = r.command("hash-object", "-t", "tree", "--no-filters", "--stdin-paths")
	c.cmd.Stderr = &c.stderr
	if c.in, err = c.cmd.StdinPipe(); err == nil {
		var out io.ReadCloser
		if out, err = c.cmd.StdoutPipe(); err == nil {
			c.out = bufio.NewReader(out)
			err = c.cmd.Start()
		}
	}
	if err != nil {
		_ = os.RemoveAll(dir) // nothing was written there
		return nil, err
	}
	return c, nil
}

// end ends the program and returns how it ended.
func (c *checker) end() error {
	_ = c.in.Close()        // the program ends when its input does
	err := c.cmd.Wait()     // after the last read of its output
	_ = os.RemoveAll(c.dir) // a temporary file
	return err
}

// strictTree checks one tree with the program that is kept for it. A
// tree passed only where the program answered with an id; where it
// ended, only what it said of a check is an answer.
func (r *Repository) strictTree(data []byte) (string, error) {
	if r.trees == nil {
		c, err := r.checker()
		if err != nil {
			return "", err
		}
		r.trees = c
	}
	c := r.trees
	file := filepath.Join(c.dir, "tree")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return "", err
	}
	if _, err := io.WriteString(c.in, file+"\n"); err == nil {
		if answer, err := c.out.ReadString('\n'); err == nil {
			if id := strings.TrimSuffix(answer, "\n"); len(id) >= 40 && strings.Trim(id, "0123456789abcdef") == "" {
				return "", nil
			}
			r.trees = nil
			_ = c.end() // it answered something else than an id
			return "", fmt.Errorf("git hash-object answers %q for a tree", strings.TrimSpace(answer))
		}
	}
	// The program ended: it refused the tree, or it died.
	r.trees = nil
	err := c.end()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.Exited() {
		// The program ends at the tree it refuses, so the last word of
		// a check is the one about this tree: a tree that passed may
		// have left words of its own before.
		said := strings.Split(strings.TrimSpace(c.stderr.String()), "\n")
		for i := len(said) - 1; i >= 0; i-- {
			if problem := fsckProblem(said[i]); problem != "" {
				return problem, nil
			}
		}
	}
	if err == nil {
		err = errors.New("it ended without an answer")
	}
	return "", fmt.Errorf("git hash-object checked no tree: %w: %s", err, strings.TrimSpace(c.stderr.String()))
}

func (r *Repository) configFile() string { return filepath.Join(r.common, "config") }

func headKey(target string) string { return "synapse." + target + ".head" }

// HasRemote says whether the clone's own configuration names a
// remote. Where it cannot be read, the clone counts as one with a
// remote.
func (r *Repository) HasRemote() bool {
	out, err := r.git(nil, "config", "--file", r.configFile(), "--no-includes", "--name-only", "--get-regexp", `^remote\..*\.url$`)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false
	}
	return err != nil || len(out) > 0
}

// values reads every value of a key from one file alone: no include,
// no command line, no environment, no other file (L7).
func (r *Repository) values(file, key string) ([]string, error) {
	out, err := r.git(nil, "config", "--file", file, "--no-includes", "--null", "--get-all", key)
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil, nil
		}
		return nil, err
	}
	// Every value ends with a zero byte. A value may be empty, and it is
	// a value all the same: the judge refuses it (L7).
	if len(out) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// Kept reads what the clone keeps for the target.
func (r *Repository) Kept(target string) (core.Kept, error) {
	return r.kept(r.configFile(), target)
}

func (r *Repository) kept(file, target string) (core.Kept, error) {
	var k core.Kept
	var err error
	if k.Roots, err = r.values(file, "synapse.root"); err != nil {
		return k, err
	}
	k.Heads, err = r.values(file, headKey(target))
	return k, err
}

// How long Keep waits for the lock of the configuration file, and
// how long between two tries.
const (
	lockWait  = time.Second
	lockPause = 10 * time.Millisecond
)

// Keep writes what decide returns into the clone's own configuration
// file. It takes the lock of the file first and lets decide see what
// the file holds then (L7).
func (r *Repository) Keep(target string, decide func(core.Kept) (core.Kept, bool)) (core.Kept, error) {
	file := r.configFile()
	lock := file + ".lock"
	info, err := os.Stat(file)
	if err != nil {
		return core.Kept{}, err
	}
	// Another run may hold the lock for the moment it writes: wait
	// for it a little before nothing is kept.
	var f *os.File
	for waited := time.Duration(0); ; waited += lockPause {
		//nolint:gosec // G304: the lock of the repository's own configuration file.
		f, err = os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrExist) || waited >= lockWait {
			return core.Kept{}, fmt.Errorf("the configuration file cannot be locked: %w", err)
		}
		time.Sleep(lockPause)
	}
	renamed := false
	defer func() {
		// Closed already where all went well; a lock that stays is
		// found by the next run.
		_ = f.Close()
		if !renamed {
			_ = os.Remove(lock)
		}
	}()
	now, err := r.kept(file, target)
	if err != nil {
		return now, err
	}
	next, write := decide(now)
	if !write {
		return now, nil
	}
	data, err := os.ReadFile(file) //nolint:gosec // G304: the repository's own configuration file.
	if err != nil {
		return now, err
	}
	if _, err := f.Write(data); err != nil {
		return now, err
	}
	if err := f.Close(); err != nil {
		return now, err
	}
	// git writes the copy that is the lock; the rename puts it in place.
	set := func(key string, values []string) error {
		if len(values) != 1 {
			return nil
		}
		_, err := r.git(nil, "config", "--file", lock, "--replace-all", key, values[0])
		return err
	}
	if err := set("synapse.root", next.Roots); err != nil {
		return now, err
	}
	if err := set(headKey(target), next.Heads); err != nil {
		return now, err
	}
	if err := os.Rename(lock, file); err != nil {
		return now, err
	}
	renamed = true
	return next, nil
}
