# PDR-0003: `verify`

Status: approved 2026-12-27

## Context

The guarantee holds only if anyone can check it without trusting the
forge, the CI or the author. That needs a judge that reads a clone and
nothing else.

## Decision

`synapse verify` judges the whole line of the target from the root up,
by the rules of `docs/rules.md`, and says for every commit on the line
whether it is valid and why not.

- Input: a clone and the target by its full ref name; optionally
  `--root <id>`.
- Output as text for people and as JSON for programs; the exit status
  says valid or not.
- It reports the root it stands on, every invalid commit, and where
  four eyes was not required.
- It keeps the root and the head in the clone and refuses a line that
  has another root or leaves out the kept head (T3, L7). Such a
  refusal has an exit status of its own and names the merges the
  line leaves out.
- On request it lists the merges a named key took part in, as a
  report without a verdict.
- It runs no code of the repository and needs no network.

## Done when

Every rule of the rules page that a history can break has a fixture
history that passes and one that fails: valid and invalid approvals,
roles by path, revoked keys, a changed rule file, an invalid merge and
its repair, a re-founding, four eyes with one and with two people.

## Consequences

- The fixtures are the specification in executable form; a rule
  that `verify` can name and that has no failing fixture is not a
  rule. Section 10 of the rules page lists them.
- `verify` is the only part whose mistakes break the guarantee, so
  every change that touches it gets a security review before the
  maintainer approves it.
