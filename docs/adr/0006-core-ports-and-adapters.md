# ADR-0006: The core, its ports and their adapters

Status: approved 2026-12-27

## Context

The guarantee is small (PDR-0001), and a mistake in the judge breaks
it. Code that judges and code that reads Git, calls a program or
prints must not mix: the first has to be read and tested alone, the
second changes with Git, OpenSSH and the forge.

## Decision

The module has three kinds of packages: the core in `internal/core`
and below it, the adapters in `internal/adapter` and below it, and
the commands in `cmd/synapse`.

- **The core** holds the rules of `docs/rules.md` and nothing else:
  the line, the configuration, an approval, the paths of a change, the
  merge, the judgement. It takes values and returns values. It reads
  no file, starts no program and prints nothing. The judge of ADR-0004
  is its centre.
- **A port** is an interface the core or a command states in the
  core's words for something it needs from outside: reading the
  objects of a repository, verifying a signature, signing, running the
  check, writing a commit. A port names what is needed, not the
  program that does it.
- **An adapter** implements one port with one tool: the `git` program,
  `ssh-keygen`, the check command of the rule file. Only adapters
  start programs and touch files. Whatever later talks to a forge or
  a harness is an adapter behind a port, and may live in another
  repository.
  Note of 2026-12-30: the commands touch files in two places, and
  the review of 1.3.0 named one. `approve` resolves the symbolic
  links of the merge result itself (`linksStayInside`), and `main`
  reads the files a person names. The border that is tested is the
  core's (`TestTheCoreKeepsItsBorder`): the core imports no package
  that touches a file or starts a program.

The commands (`verify`, `approve`, `init`, `check`) join the core with
its adapters and hold no rule themselves.

Dependencies point inward: an adapter and a command know the core; the
core knows no adapter and no command.

The words of the code are the terms of `docs/glossary.md`. A type, a
function and a test are named by them; a new term enters the glossary
first, in the change that needs it.

## Consequences

- A test in `make check` holds the border from the first commit of
  the module on. A package of the core imports only other packages of
  the core and the packages of the standard library on a list the
  test holds; a package enters that list in the change that needs it.
  `os`, `os/exec`, `io/fs`, `syscall` and `net` with everything below
  it never enter it. The time and the environment reach the core as
  values a command passes in.
- The border test is tested itself: a package under `testdata` that
  breaks the border has to fail it.
- The fixtures of ADR-0005 judge real histories through the adapter
  for Git, so the adapter is tested with the rules. A rule that needs
  no history is tested on the core alone, with values.
- The open choice of ADR-0004, verifying a signature in Go or with
  `ssh-keygen`, is a choice between two adapters of one port.
- A new tool is a new adapter; the core does not change with it.
