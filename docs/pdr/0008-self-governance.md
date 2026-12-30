# PDR-0008: The project governs itself

Status: approved 2026-12-27

## Context

A tool that guards merges is believed only if its own repository is
guarded by it, from the first commit.

## Decision

The repository is under its own rules from the root, and the root
holds a backup key for the maintainer beside the first one (T4).
Before the release it is hardened: the CI job in place, a
contributing guide, and agent rules with the slim workflow (Q14) and
the rule of the second reviewer (Q13).

The project has one maintainer, who holds every role. The backup key
stands under the maintainer's principal, so it adds no person, and the
maintainer's own approvals are enough (F3). A second holder of the
role is not planned.

## Done when

`verify` passes on the whole history of the repository, and the retro
of the first weeks is done.

## Consequences

- Every change before `approve` exists needs PDR-0002.
- `AGENTS.md` is a security path; its change is pointed out and needs
  the maintainer.
