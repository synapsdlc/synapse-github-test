# `synapse approve`

`synapse approve` writes your approval of a branch as a commit on it
(PDR-0004, section 3 of `docs/rules.md`). It shows what you approve,
runs the check on the merge result and signs with your SSH key after
you typed `yes`, or without the question where you name `--yes`.

```
synapse approve [options] <branch>
```

The branch is a local branch, named without `refs/heads/`.

| Option | What it does |
|---|---|
| `-C <dir>` | approves in the repository in `<dir>` |
| `--key <key file>` | your public key while the private one is in `ssh-agent`, or a private key file; needed to approve, and `--check-only` takes none. A private file with a passphrase signs only where OpenSSH has an askpass program: `approve` gives `ssh-keygen` the bytes on its input, so it cannot ask at the terminal (`docs/troubleshooting.md`) |
| `--target <ref>` | the target as a full ref name; `refs/heads/main` where not named |
| `--root <id>` | the root of the line, where the clone keeps none (T3) |
| `--no-check` | does not run the check; the approval says `Check: none` |
| `--check-only` | runs the check and stops: no key, no question, no signature (below) |
| `--yes` | signs without the question: nothing is read from the input (below) |

## What it does

1. It has Git make the merge of the branch into the head of the
   target, as a commit that stands on no ref: the presumed merge. A
   branch that does not merge without a conflict is refused. Git
   makes it from the objects alone: no setting and no attribute of
   your clone takes part, so a merge driver that the clone names
   does not run, and the commit names no encoding of the clone.
2. The judge of `verify` judges the line with the presumed merge as
   its head. So the paths, the roles, the approvals that count and
   what is missing are what `verify` will say of the merge.
3. It shows the target, the root, the tip, the paths of the change
   and the roles they need. Where the target stands above invalid
   commits, the merge is a repair, and it shows what entered without
   approval (I2).
4. It names the roles the change needs and you hold. Where you hold
   none of them, it names every role you hold and says that the
   approval covers no role of the change: it counts for four eyes
   only (O11), and for the check where it says `pass`.
5. It runs the check of the judging configuration on the merge
   result, never the check the branch brings (M5).
6. It shows once more what you approve, says what stays missing
   after your approval, and asks. Only the line `yes`, ended with
   the line feed, approves. With `--yes` it does not ask.
7. It signs with `ssh-keygen -Y sign` in the namespace
   `synapse-approval`, writes the commit with `git commit-tree`, and
   has the judge read it. The branch moves to the approval only where
   the approval counts; no hook runs.

Then push the branch and merge it with `git merge --no-ff <branch>`;
in a clone without a remote the run does not speak of a push.
Where nothing is missing after your approval, the run names the
target that the merge goes into, so that you switch to it first,
and then the command, with the branch as its full ref name in
single quotes: one form for every branch, also for a name that the
shell would read otherwise or that a tag has too. The words of the check are shown quoted, each as
one word, and a path of the change that is a symbolic link or a
submodule is named as one.

## What it refuses

It writes nothing and ends with the status 1 where

- the rules refuse the change whoever approves it, such as a path
  that the target changed as well (M3) or a configuration that P5
  refuses;
- the signers of the judging configuration do not hold your key as
  one that signs approvals, or you hold no role;
- your approval would leave open exactly what is open now;
- the check failed, or you were asked and did not type `yes`.

A signature of a security key that does not state a touch does not
count (A3); the commit is then written and stays on no ref, and the
branch does not move.

## The exit status

| Status | What happened |
|---|---|
| 0 | the approval is written and the branch stands on it |
| 1 | nothing is approved |
| 2 | the command could not run: no repository, no such branch, wrong use, a key file that cannot be read, a signature that was not made or does not count; nothing is approved |
| 3 | refused by the kept root or the kept head (T3, L7), or by `--root` |
| 4 | root not pinned: no root is named and the clone keeps none |

`approve` reads the kept root and the kept head and never writes
them; only `verify` does (L7).

## The check

The check runs in a new directory, not in your working tree:
`synapse/check/<name>/merge` below `$XDG_CACHE_HOME`, or below
`~/.cache`; `approve` prints the path. The directory holds the files
of the merge result and nothing else, written from the objects of
the repository: no setting of the clone, such as a sparse checkout
or a filter, changes them. `approve` removes the directory after the
check, passed or failed. So a check starts without any cache; what
it needs between runs stands outside the tree.

A run of `approve` that was killed leaves its directory. The next
run in the same clone removes it: a run holds its directory by a
lock that ends with the process, and every directory of that clone
that no run holds is removed before the check. A run that goes on
beside this one keeps its directory, and so does another clone. A
symbolic link among the directories is removed and not followed.

A directory is removed from inside: `approve` opens it and leaves it
by no path. A check that outlived a killed `approve` may put a link
where a directory was; the removal does not follow it and changes
nothing outside, neither a file nor the rights of a directory.

**Files of the configuration that the check names come from the
target.** A word of the check command that leads below `.synapse/`
is replaced by the path of a copy of that file, as the commit whose
configuration judges holds it, outside the merge result. `approve`
names each such word. With
`check = ["srt", "--settings", ".synapse/sandbox.json", "--", "make", "check"]`
the sandbox reads the settings of the target, and a branch cannot
loosen the limits of its own check. A change of such a file takes
effect for the changes after its merge.

The word is read as a path from the top of the merge result, in
every spelling: `./.synapse/sandbox.json`, `.synapse//sandbox.json`
and `x/../.synapse/sandbox.json` name the same file as the plain
word. So does the path after the first `=` of a word, such as
`--settings=.synapse/sandbox.json`, and the option keeps its name
before the copy. A word that leads below `.synapse/` and that the
judging commit holds neither as a regular file nor as a directory
stops the check: it would name a file of the merge result, which
the branch fills. A pattern such as `--exclude=.synapse/*` is such
a word.

A word that names a directory there, or `.synapse` itself, such as
`--exclude-dir=.synapse`, is given to the check as the target holds
it: the directory with its regular files at any depth, at the same
place outside the merge result. A symbolic link or a submodule in
it is left out. So the configuration that a word hands to the check
is the approved one. The check still starts in the merge result,
and what a program reads there by a path of its own is the
branch's.

No other word is ever taken for a file, whatever the repository
holds under its name: the program of the check is looked up in your
`PATH`, and an argument such as `check` stays the word it is.
`approve` reads the words and nothing a program makes of them: a
path joined to a short option, such as `-f.synapse/limits`, a path
that a shell puts together inside `sh -c`, a path from the root of
the file system, a path that leaves the merge result and comes back
by its name, such as `../merge/.synapse/limits`, a path through a
symbolic link of the tree that leads to `.synapse`, and a name that
differs only in its case on a file system that folds case are not
seen. So keep what the check must
take from the target below `.synapse/` and name it as a word of its
own or after `=`.

**No check runs where a symbolic link leaves the merge result.** A
sandbox may follow a link at a path it lets the check read, and a
branch could put a link to a file of yours there. `approve` shows a
path that is a symbolic link with what it points to, and refuses
the change before the check where a link is absolute or leads out
of the merge result. The merge result itself is written through no
link: on a file system that takes two names of the tree for one,
`approve` stops and writes nothing outside its directory. A link that leads nowhere must not go up with
`..`.

The check gets your environment without `SSH_AUTH_SOCK`, and no
input. What it writes reaches you without the bytes that steer a
terminal. It is still code of the branch that runs on your machine
before you answer, and only the sandbox keeps it from your agent: a
check without one finds the socket another way, such as in the
environment of the process that started it, and has the agent sign
in the namespace of approvals, also in a run with `--check-only`.
The rule file of a project names a sandboxed command for that
reason (`docs/threat-model.md`).

The check is a session and a process group of its own, so it has no
terminal to write to around that filter. When the check command has
ended, passed or failed, `approve` stops every process of that
group, so a process that the check started and left does not go on
running. A process that left the group, by a session or a group of
its own, is not stopped; a sandbox that ends its processes does
that. `approve` reads its output for two seconds more and
then goes on. Where you interrupt `approve` during the check, with
Ctrl-C or by closing the terminal, it stops the group, removes the
directory and ends without an approval. It does the same where its
own output is closed. What the check writes reaches you as text: a
control character of any kind, a character that turns the direction
of the text, and a byte that is no UTF-8 are replaced by a question
mark.

In this repository the check needs the linter, which stands outside
the tree. Load it once; the step needs the network:

```
make lint-tool
```

## The check without the signature

```
synapse approve --check-only <branch>
```

runs steps 1 to 3 and 5 and stops (PDR-0010): it reads no key, so
it names no approver and no roles of one. It is for whoever prepares
a branch and wants to know, before the handover, what the check of
the approval will say: an agent, which holds no key, or you before
you ask someone else to approve.

- It takes no key and names no approver: `--key` with it is a wrong
  use, and so are `--no-check` and `--yes`.
- The check is the one of the approval in every part described
  above: the new directory, the files of the target, the refusal of
  a link that leaves the merge result, the environment without
  `SSH_AUTH_SOCK`.
- It does not ask, signs nothing, writes no approval and moves no
  ref. The presumed merge stays behind as an object that no ref
  names, as after `check`. After a check that passed it names what an approval still
  has to give.
- Its answer is of its moment and counts for nothing in `verify`:
  the approval runs the check again, on the target as it stands
  then.

| Status | What happened |
|---|---|
| 0 | the check passed |
| 1 | the check failed, or did not run: the rules refuse the change whoever approves it, the branch does not merge, the root of the line is invalid, the judging commit lacks a file the check names, or a link leaves the merge result |
| 2, 3, 4 | as above |

## Without the question

```
synapse approve --key <key file> --yes <branch>
```

runs every step and signs without the question of step 6: it reads
nothing from its input and writes no question. It is for a run in
which no one can type, such as a script of yours that approves and
merges a row of branches you have read.

- It shows what a run shows, runs the check, and refuses what a run
  refuses, with the same exit statuses. `--no-check` goes with it;
  `--check-only`, which signs nothing, does not.
- The approval is the same commit: `verify` cannot tell it from one
  after a typed line, as it cannot tell whether a person or a
  program typed the line.
- What it gives up is the pause in which you read what you approve.
  What keeps a program from signing is your key, with or without
  the option: a passphrase, an agent that asks before every use, or
  a touch (`docs/keys.md`). With a key that signs unasked, anything
  that runs as you approves with `--yes`, as it did before by
  writing the line.

## What it leaves behind

- The presumed merges and an approval that did not count are objects
  that no ref names; `git gc` removes them in time.
- Nothing of the check: its directory is removed. Where `approve`
  was killed, the directory stays until the next run in that clone.

## The choices and their answers

Each was a proposal of the agent that built `approve`; the
maintainer's answer stands at the marker.

<!-- answered: maintainer, 2026-12-28 -->
- **The directory of the check.** Answer: a new directory for every
  run, removed afterwards; a tool the check needs between runs
  stands outside the tree.

<!-- answered: maintainer, 2026-12-28 -->
- **The files the check names.** Answer: they come from the target,
  as described above, and not from the branch.

<!-- answered: maintainer, 2026-12-29 -->
- **Which words of the check are files of the target.** Answer: only
  a word below `.synapse/`, as described above. Found by the
  attack before release 1.0.0: every word that named a regular file
  of the target was replaced, the program among them, so a file
  `srt` in the repository took the place of the sandbox, and a file
  `check` made `make check` pass without running. The other way, a key of the rule file that lists the files, changes
  the format of the rule file and is not built.

<!-- answered: maintainer, 2026-12-29 -->
- **Only `approve` holds the directory of a check.** Answer: as
  proposed: the lock is not passed on to the check. So where `approve` was killed
  and its check still runs, the next run removes the directory
  below that check. The other way, the check inherits the lock,
  keeps the directory while any process of the check lives, and
  hands code of the branch one more open file.

<!-- answered: maintainer, 2026-12-29 -->
- **A symbolic link that leaves the merge result stops the check.**
  Answer: it does, as described above. `--no-check` still
  approves such a change, with `Check: none`.

<!-- answered: maintainer, 2026-12-29 -->
- **The typed line `yes` approves, or the option `--yes`.** Answer:
  the option comes with 1.4.0, as `--yes` and nothing else
  (`docs/plan-after-1.0.md`, G6); before, only the typed line
  approved. The option gives up nothing that the line kept: a
  program that runs `approve` could always write the line to its
  input. A key with a passphrase, an agent that asks, or a touch is
  what keeps a program from signing (`docs/keys.md`).

<!-- answered: maintainer, 2026-12-29 -->
- **`--key` is always needed to approve.** Answer: it stays so;
  only `--check-only`, which signs nothing, takes none. `approve` does
  not read `user.signingkey` of the Git configuration. Another way
  to name the key, such as a variable of the environment, is a
  matter of stage 3.

<!-- answered: maintainer, 2026-12-29 -->
- **The root is named or kept.** Answer: it stays so. `approve` does not trust the root it
  finds, since the root is part of what you sign. In a fresh clone,
  run `synapse verify` first or name the root.

<!-- answered: maintainer, 2026-12-29 -->
- **The author and the committer of an approval are the principal**,
  as name and as address. Your Git identity is not read. Answer: it
  stays so, and is thought over again in stage 3 where needed.
