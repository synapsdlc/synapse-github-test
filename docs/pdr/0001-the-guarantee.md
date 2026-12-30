# PDR-0001: The guarantee and what stays outside the core

Status: approved 2026-12-27

## Context

The vision promises that people keep control and traceability while
agents build. A promise that wide cannot be checked. The core needs one
statement that a program can judge from a clone.

## Decision

`synapse` guarantees one thing: a change reaches the target only with
the signatures of people who hold the roles its paths need, and anyone
can check that from a clone.

- An approval is a commit on the branch; the merge, the forge's status
  and the person who pressed the button prove nothing (Q1, Q6).
- `synapse verify` is the judge. `approve`, `init` and `check` exist to
  make histories that `verify` accepts.
- The exact rules are `docs/rules.md`.

Outside the core, at every stage: an item model, reports and review
pages, a console, a server, tenants, a harness and a sandbox of
synapse's own. `verify` needs none of them, and none of them approves.

## Done when

- `docs/rules.md` has passed the attack of a second model and the
  maintainer approved it.
- The threat model, `docs/threat-model.md`, names who can forge,
  replay, withhold or re-anchor what, on one page.

## Consequences

- Every feature is measured against the one sentence: it either helps
  to make or to judge an approval, or it lives outside the core.
- The workflow of phases and gates is a definition beside the core; it
  maps to the guarantee only through the rules of paths and roles.
