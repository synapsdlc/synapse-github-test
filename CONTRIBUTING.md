# Contributing

This repository is under its own rules: a change reaches `main` only
as a merge that the maintainer approved with `synapse approve`, and
anyone can check that from a clone (`docs/rules.md`). The project has
one maintainer, who holds every role (PDR-0008).

## Check the line you cloned

```
make build
.cache/synapse verify --root 30fb20d9e9f1e63e67ef72a04d730cc638db3260 refs/remotes/origin/main
```

## A first patch

You need no key and no role: the maintainer approves. You need Go
1.25 or later, Git 2.40 or later and OpenSSH.

```
go test ./...
```

runs all tests, in about half a minute, and needs nothing else. The
whole check, `make check`, adds `gofmt`, `go vet` and the linter;
`make lint-tool` loads that linter once and is the only step that
needs the network. The sandbox `srt` is needed only to run the check
as the approval runs it.

A small fix needs no plan and no agreement first: a branch, the
change, a pull request. Tests come first where behaviour changes; a
document needs none. Documents, code and commit messages are in
English and use the words of `docs/glossary.md`. No sign-off and no
contributor agreement is asked.

Changes that stand ready and touch no rule of the guarantee
(`docs/plan-after-1.0.md`, part C): the mapping to controls as a
document, and a trial of `ci/gitlab.yml` on a real forge. The
generated `CODEOWNERS` and the other small programs around the core
belong to the repository `synapsdlc-tools`.

## Make a change

1. Cut a branch from `main`. One branch is one change.
2. A change with behaviour starts with its tests: the first commit
   changes only tests, and `make check` fails at it (`docs/plan.md`,
   "How an increment is built"). A small change carries its intent
   and its acceptance criteria in the commit messages or in the pull
   request. A change of an interface, a schema or a security path is
   agreed with the maintainer first.
3. Run the check. It needs Go, Git 2.40 or later, OpenSSH, the
   sandbox `srt`, and once `make lint-tool`, which loads the linter:

   ```
   srt --settings .synapse/sandbox.json -- make check
   ```

   `synapse approve --check-only <branch>` runs the check exactly as
   the approval will, on the merge result, and signs nothing
   (`docs/approve.md`). It needs the root: name it with
   `--root`, as above, or let `.cache/synapse verify refs/heads/main`
   keep it in your clone once.

4. Open a pull request against `main`. The job `synapse-judge` says
   what the branch still lacks; before the maintainer approved, that
   is the approval. `synapse check <branch>` says the same in your
   clone (`docs/check.md`).

   From a fork, let the maintainer push to the branch of your pull
   request (on Forgejo the tick "Allow edits from maintainers"):
   the approval is a commit on that branch, and with the tick it
   reaches your pull request. Without it your commits reach `main`
   through a second pull request, with their ids and your name.

Do not rebase, amend or push to a branch after it was approved: an
approval names the tip it was written for. After an approval your
branch in the fork holds commits of the maintainer; fetch them
before you go on.

## What the maintainer does

The maintainer reads the change, then approves and merges it:

```
synapse approve --key <public key> <branch> && git merge --no-ff <branch>
```

or approves, pushes the branch, and merges the pull request on the
forge with a merge commit. A status of the forge is no approval and
counts for nothing in `verify`.

### A pull request from a fork

The branch lies in a repository the maintainer may not write to,
and the approval has to stand on it. The maintainer fetches the
pull request `<n>` into a branch and approves that:

```
git fetch origin refs/pull/<n>/head:pull-<n> && synapse approve --key <public key> pull-<n>
```

Then one of two ways, both tried on a Forgejo (`docs/forge.md`):

1. Where the contributor allowed it, push the approval to the
   branch of the fork. The same pull request gets its passing
   status and is merged on the forge.

   ```
   git push <url of the fork> pull-<n>:<branch of the contributor>
   ```

2. Otherwise push the approved branch to the project, open a pull
   request of it that names the first, and merge that one. The
   forge still shows the first as open: close it with a word on
   where its commits went.

   ```
   git push origin pull-<n>
   ```

In both the commits of the contributor reach `main` unchanged. The
job judges a pull request of a fork with the job file of the target
and runs no line of the fork.

## Work with an agent

Mark a commit that an agent wrote with the trailer
`Assisted-by: <harness>:<model>`. An agent follows `AGENTS.md`, and
it never approves.

## Security paths

`.synapse/**`, `.forgejo/**`, `AGENTS.md`, `VERSION` (a release,
`docs/releasing.md`), and what the check runs or loads (`Makefile`,
`.golangci.yml`, `scripts/**`). Say in the pull
request that you changed one, and why.

## Licence

Apache-2.0 (`LICENSE`). You contribute under it.
