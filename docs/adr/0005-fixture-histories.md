# ADR-0005: Fixture histories as the test base of `verify`

Status: approved 2026-12-27

## Context

Every rule needs a history that passes and one that fails (PDR-0003).
Such histories hold signatures, so they cannot be written by hand, and
stored repositories cannot be read in a review.

## Decision

A builder in the test code makes each history anew in a temporary
directory: it generates throwaway keys, writes commits with fixed
dates and names, signs approvals, and can write every kind of wrong
object the rules name. A fixture is a few lines of Go that read like
the history they build, and it is named by the rule it proves, such
as `A3_wrong_namespace`.

No key and no repository is stored in the tree. The builder writes
approvals by its own code, not by `approve`, so that a mistake in
`approve` cannot hide in the tests of `verify`.

## Consequences

- The table of rules and fixtures is generated from the names, and a
  test fails when a rule of the page that a history can break has no
  passing or no failing fixture.
- A failing fixture states the rule it breaks, and the test fails
  when the judge names another rule: a history that is invalid for
  another reason proves nothing.
- Histories that an attack found become fixtures; the first are those
  of the attacks of 2026-12-27.
- For the kept root and head (T3, L7) a fixture is more than a
  history: the builder also sets what the clone keeps, runs the judge
  twice, and holds the lock of the configuration file to make it
  unwritable, since a mode stops no run as root.
