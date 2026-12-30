# PDR-0010: The check without the signature

Status: approved 2026-12-29

## Context

`approve` runs the check on the merge result, in a new directory,
with the files of the target that the check names (PDR-0004,
`docs/approve.md`). Whoever prepares a branch wants to know before
the handover whether that check will pass. Today they rebuild the
run by hand: an archive of the branch in a directory of their own,
the settings file of the target, the command of the rule file
(`AGENTS.md`). What they run is then close to what `approve` runs
and not the same, and a difference shows only at the approval
(`docs/retro-2026-12-28.md`, 1 and R2).

An agent holds no key (F4), so it cannot get as far as the check in
`approve` as it stands: `--key` is always needed.

## Decision

`synapse approve --check-only <branch>` does what `approve` does up
to the end of the check, and stops there.

- It has Git make the presumed merge and the judge judge it, shows
  the target, the root, the tip, the paths of the change and the
  roles they need, and runs the check of the judging configuration on
  the merge result: the same directory, the same files from the
  target, the same refusal of a link that leaves the merge result,
  the same environment without the socket of `ssh-agent`.
- It needs no key and names no approver. It does not ask, signs
  nothing, writes no approval and moves no ref.
- It says whether the check passed, and what an approval would still
  have to give.

It is no part of the guarantee: its answer counts for nothing in
`verify`, like the status of a forge.

## Choices

Each was a proposal of the agent; the maintainer's answer stands at
the marker.

<!-- answered: maintainer, 2026-12-29 -->
- **An option of `approve`, not of `check`.** Answer: of `approve`.
  `check` judges without a key already, but the job that judges on a
  forge runs it, and that job must run no code of the branch
  (PDR-0006): with an option of `check` that promise would hang on
  one word of a job file.
  `approve` is where code of the branch already runs. The cost: an
  agent then runs `synapse approve`, which `AGENTS.md` forbids
  outright today; the rule becomes "never but with `--check-only`".

<!-- answered: maintainer, 2026-12-29 -->
- **No key.** Answer: none. `--check-only` together with `--key` or
  `--no-check` is a wrong use, with the status 2. The other way, a key that is
  read and never used, shows the roles of one approver, and an agent
  has none to name.

<!-- answered: maintainer, 2026-12-29 -->
- **The exit status.** Answer: as proposed. 0: the check passed. 1:
  the check failed, or did not run because the rules refuse the
  change whoever approves it, the judging commit lacks a file the
  check names, or a link leaves the merge result. 2, 3 and 4 as for `approve`. So 0 of
  `approve` means "the approval is written" without the option and
  "the check passed" with it.

<!-- answered: maintainer, 2026-12-29 -->
- **The name `--check-only`.** Answer: this name.

## Done when

- An agent without a key runs `synapse approve --check-only <branch>`
  and gets the result of exactly the check that the approval of that
  tip runs, and the repository holds no new commit and no moved ref
  afterwards.
- A check that passes under `--check-only` passes in the approval of
  the same tip for the same target, and one that fails fails there.
- `AGENTS.md` names the command as the run before a handover, in the
  place of the rebuild by hand.

## Consequences

- `AGENTS.md` changes with the increment; it is a security path.
- `docs/approve.md` and the usage of the program describe the
  option; the increment brings them, not this record.
- The check is still code of the branch on the machine of whoever
  runs it, now also where no person looks before it starts. The
  sandbox the rule file names is what limits it
  (`docs/threat-model.md`).
