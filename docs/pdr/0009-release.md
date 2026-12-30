# PDR-0009: The documents and release 1.0.0

Status: approved 2026-12-27

## Context

The first release is 1.0.0 (Q12). A stranger must get from nothing to
a protected repository with the documents alone.

## Decision

The documents: quickstart, the rules, keys and the trust root, the
forge guide, troubleshooting. A release is a change of the version
file that needs the release role (Q9). CI sets the tag, after it has
checked that the commit is valid on the line and that the tag's name
matches the file. `verify` judges the tagged commit like any other
(L5) and knows no version file: the core stays with approvals. The
project's existing tools build the artefacts.

`docs/releasing.md` holds the steps for any project; this project's
own release follows them.

## Done when

The documents are complete, a release review with a view on the
documents found no blocker, the maintainer approved the release change
and CI tagged 1.0.0 by the steps of `docs/releasing.md`, with the job
of this repository as its tested example.

## Consequences

- The release role is a role like any other in the rule file.
- That a tag's name matches the version file is checked by the
  project's CI, not by `verify`; a project that sets tags by hand has
  no such check.
- After 1.0.0 the form of an approval and the rules of `verify` change
  only with a new version of the signed bytes.
  Note of 2026-12-30: release 1.2.0 changed a rule of `verify`
  without one. The root may have one parent since then (ADR-0007,
  O38 of `docs/rules.md`); the signed bytes and the form of an
  approval stayed. What holds is: the form of an approval changes
  only with a new version of the signed bytes, and a change of the
  rules of `verify` is decided as Q13 says and named in
  `CHANGELOG.md`.
