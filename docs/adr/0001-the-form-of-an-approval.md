# ADR-0001: The form of an approval

Status: approved 2026-12-27

## Context

An approval must be a statement a person made on purpose, about one
exact content, that anyone can check from a clone. A plain Git
signature on a commit is not such a statement: Git makes it in many
situations the person does not read as approving (Q2).

## Decision

### The signed bytes

An approval is signed in the SSH namespace `synapse-approval` over
these lines, each ended by one line feed, with one `role` line per
role:

```
synapse-approval 1
root <root, full id>
approves <tip, full id>
target <target commit, full id>
role <role>
check <pass or none>
approver <principal>
```

One approval names every role its person approves in. Each role has
its own line `role`, and its own trailer `Role` in the message; the
roles stand in ascending order of their bytes, each once. A role name
is made of lower case letters, digits and hyphens and starts with a
letter or a digit. So the same fields
always give the same bytes. An approval that names a role its person
does not hold is invalid as a whole.

Every id is full, in lower case and in the object format of the
repository. No branch name is signed: a line has different names in
different clones, so a name cannot be checked from a clone.

### The commit

An approval is an empty commit on the branch, and the whole object is
fixed:

- exactly the headers `tree`, `parent`, `author`, `committer`, each
  once, in this order; the tree is the parent's tree;
- the message in the one form of `docs/rules.md`, without carriage
  returns, ended by one line feed;
- the signature in its canonical armour, with nothing after it and
  with the fields inside it fixed (A2).

Anything else is not an approval. `author` and `committer` count for
nothing. Approvals are never counted by the id of their commit: with
some key types anyone can make a second valid signature from a first.

## Consequences

- A tool that touches the commit (an amend, a rebase, a hook that adds
  a trailer) destroys the approval; `synapse approve` writes it again.
- An approval commit cannot carry hidden content. Two
  implementations agree on what an approval is from the object
  alone, but for the strict checks of `git fsck` on the `author` and
  `committer` lines, which they ask of Git.

- A Git signature never counts as an approval and an approval never as
  a Git signature; the namespaces keep them apart.
- An approval of one role, tip or target counts for no other.
- A person writes one approval commit per tip. A person who loses a
  role approves their open changes again.
- The line `root` keeps repositories with different roots apart. An
  approval counts on every line that holds its target: in a fork, on a
  release branch cut above the target, and in projects cloned from one
  root. The threat model names this.
- An approval cannot be withdrawn and has no age. It ends when the
  target changes one of the paths of its change, or when its key or
  role is taken away.
- The first line carries the version of the form. A change of the
  bytes is a new version.
