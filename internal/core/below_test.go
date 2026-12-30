package core

import (
	"fmt"
	"strings"
	"testing"
)

// counting is a repository that counts how often an object is read.
type counting struct {
	*memory
	reads map[string]int
}

func (c *counting) Object(id string) (string, []byte, bool, error) {
	c.reads[id]++
	return c.memory.Object(id)
}

// history writes a chain of commits that hold the tree and a message
// of some hundred bytes each, and returns them, the lowest first.
func (m *memory) history(tree string, commits int) []string {
	var line []string
	for i := range commits {
		var b strings.Builder
		b.WriteString("tree " + tree + "\n")
		if i > 0 {
			b.WriteString("parent " + line[i-1] + "\n")
		}
		fmt.Fprintf(&b, "author A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000\n\nold commit %d\n\n%s\n", i, strings.Repeat("what was done then. ", 15))
		line = append(line, m.put("commit", b.String()))
	}
	return line
}

// The walk below the root costs one pass (the plan after 1.0.0, F4):
// every commit there is read once, a top tree that many of them hold
// is read once, and no message of them is kept.
func TestTheWalkBelowTheRootIsOnePass(t *testing.T) {
	const commits = 3000
	m := newMemory(t)
	old := m.put("tree", entry("100644", "README.md", m.put("blob", "read me\n")))
	below := m.history(old, commits)
	root := m.commit(below[commits-1])

	c := &counting{memory: m, reads: map[string]int{}}
	c.head = root
	rep, err := Judge(c, nobody{}, Query{Target: "refs/heads/main"})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Verdict != Valid || rep.Root != root || rep.Below != commits {
		t.Fatalf("the verdict %q, the root %s, %d commits below it", rep.Verdict, rep.Root, rep.Below)
	}
	again := 0
	for _, id := range below {
		if c.reads[id] != 1 {
			again++
		}
	}
	if again > 0 {
		t.Errorf("%d of the %d commits below the root were not read exactly once", again, commits)
	}
	if n := c.reads[old]; n != 1 {
		t.Errorf("the top tree that every commit below the root holds was read %d times", n)
	}

	// What the run keeps of a commit holds no message, below the root
	// and above it: the judge reads the message of a commit again
	// where it asks whether the commit is an approval.
	s, err := newStore(m)
	if err != nil {
		t.Fatal(err)
	}
	line, err := s.lineOf(root)
	if err != nil {
		t.Fatal(err)
	}
	kept := 0
	for _, id := range line {
		kept += len(s.commits[id].Message)
	}
	if kept > 0 {
		t.Errorf("the run keeps %d bytes of the messages of %d commits", kept, len(line))
	}
}
