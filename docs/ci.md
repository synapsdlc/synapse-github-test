# The CI jobs

A job of the forge runs `synapse check` on every pull request and
gives a status that the forge can require before the merge button
works (PDR-0006). The directory `ci` holds the job that judges, one
file for each forge: `ci/forgejo.yml`, `ci/github.yml` and
`ci/gitlab.yml`.

**None of the three has run on a forge as it stands.**
`ci/forgejo.yml` has the form of the job of this repository, which
runs on a Forgejo with the settings of the forge (`docs/forge.md`):
no action, one step, the root from a variable. Two lines differ and
have not run: it installs a published version of `synapse`, where
the job of this repository builds `synapse` from a commit of its
line, and it names its image by a digest. The label of the runner
is each forge's own.
`ci/github.yml` ran on GitHub on 2026-12-30 with one difference
(`docs/forge.md`, "GitHub"): the job of the trial built `synapse`
from a commit, so the line that installs a published version has
not run.
`ci/gitlab.yml` is written from the documents of the forge and
waits for a repository with CI (`docs/plan.md`, increment 5). What
is known to be unsure stands below.

A status is no approval and counts for nothing in `verify`. The forge
prevents, Git proves: a merge pushed around the status is still
caught by `verify`.

## The two parts

- **The build** runs the project's own check on the code of the
  branch. It is code of the branch, so it gets no secret and no token
  that writes. It is the project's own job file and no part of `ci`.
- **The judging** runs `synapse check`. It runs no code of the
  branch: it fetches the objects of the branch and never checks them
  out. The files in `ci` are this part. Never add a step to it that
  checks out or runs the branch.

The job fetches the whole history of the target, since `check`
refuses a shallow clone.

The three files install `synapse` by its module path, which is not
served yet: until it is, a job builds `synapse` from a clone, as
the job of this repository does (`.forgejo/workflows/synapse-judge.yml`).

`SYNAPSE_VERSION` in the job file names the version of `synapse` that
judges. It is a fixed version, never `latest`: a new version of the
judge reaches a project as an approved change of the job file.

`ci/forgejo.yml` and `ci/gitlab.yml` name the image of Go by a full
version and its digest, as the jobs of this repository do: a tag is
a moving name, and whoever moves it would choose the program that
builds the judge. A new version of Go reaches the job as a change of
that line. The digest is the one of the image index, which holds
every platform; the registry states it:

```sh
token=$(curl -fsS 'https://auth.docker.io/token?service=registry.docker.io&scope=repository:library/golang:pull' | sed 's/.*"token":"\([^"]*\)".*/\1/') &&
curl -fsSI -H "Authorization: Bearer $token" \
  -H 'Accept: application/vnd.oci.image.index.v1+json' \
  https://registry-1.docker.io/v2/library/golang/manifests/1.25.14 | grep -i docker-content-digest
```

The actions that `ci/github.yml` uses and its version of Go
(`stable`) are still moving names; pin the actions to a commit and
name a version before you rely on the job.

## The status is of its moment

The job judges the branch against the target as it stood when the
job ran. A merge into the target afterwards can make an approval
stale (M2), remove a key (P6) or change a path of the change (M3),
and the green status stays. The merge button then makes a merge that
`verify` finds invalid, and the line needs a repair. Run the job
again before you merge where the target moved. The option of a forge
to require a branch that is up to date does not help: bringing the
branch up to date makes a new tip, and the approvals name the old
one.

## Forgejo and GitHub

Copy the file to `.forgejo/workflows/synapse-judge.yml` or
`.github/workflows/synapse-judge.yml` on the target branch. It
starts on `pull_request_target` alone, which reads the job file of
the target, also when the pull request is moved to another target
(`edited`). The names of the branches reach the shell as variables
of the environment, not as text of the script: a branch may be named
so that a shell would run it.

Then allow merge commits only, forbid pushes to the target, and
require the status. **Which status to require decides whether the
job is a gate:**

- A required status is matched by its name. A branch can bring a job
  file of its own, started by `pull_request`, with a job of the same
  name that always passes.
- On GitHub, require the check `synapse-judge` in a ruleset of the
  target and bind it to the app GitHub Actions. A check is named by
  its job alone, so the job of a branch gets the same name from the
  same app; GitHub then asks every check of that name to pass, and
  the failing check of the target keeps the merge shut. That holds
  only while the job of the target starts (below). A ruleset of a
  repository does not take the rule that requires the workflow
  itself; one of an organisation may, and was not tried.
- On Forgejo the name of a status holds the event, such as
  `synapse-judge / synapse-judge (pull_request_target)`; require that
  whole name. A job of the branch with the same names, started by
  `pull_request`, gets the status of another name (`docs/forge.md`).

**On GitHub the job of the target has to be allowed to start.** In a
public repository GitHub blocks `pull_request_target` unless a
policy of Actions allows the event for the file of the job; a
blocked run ends as `startup_failure`, has no job and gives no
check. The job of a branch with the same name is then the only
check of that name, it passes, and GitHub merges a change without
an approval: tried, `docs/forge.md`. Set the policy before you
require the check, and look at a pull request without an approval
once: its check has to fail. `docs/forge.md` has the call that sets
the policy. GitHub reads the file of the job from the default
branch of the repository, whatever branch the pull request names as
its target.

The job fetches with its token, since a private repository, and a
Forgejo that shows nothing without a sign-in, give nothing without
it; it runs no code of the branch that could use the token. On
GitHub the file limits the token to reading.

The job for Forgejo names the root with `--root` and reads it from
the variable `SYNAPSE_ROOT` of the forge; without that variable it
fails. `ci/github.yml` and `ci/gitlab.yml` run `check` without
`--root`, as PDR-0006 allows: `check` in a fresh clone judges the
line from the root it finds. Name the root there as well where the
job is to refuse a line that was founded anew. Set it to the id that `init` printed. `runs-on` names a label
that a runner of your forge carries (`docs/forge.md`).

The job file is a security path: give `.forgejo/**` or `.github/**`
a rule of their own in the rule file.

## GitLab

A pipeline of a merge request reads `.gitlab-ci.yml` from the
branch, so a job in that file is no gate: the branch can change it.
Keep `ci/gitlab.yml` where a branch cannot change it, in another
project that this one names as its CI/CD configuration file, or in a
pipeline execution policy. Then require a passing pipeline for the
merge and allow merge commits only.

The job judges the head of the source branch, also in a pipeline of
the merged result, and fetches the target from the project of the
merge request, which for a fork is not `origin`. A private project
needs a token in that address; the file holds none.

## `verify` over the whole line

A project that also runs `synapse verify` over the target in CI
names the root with `--root`, from a variable of the forge and never
from a file in the repository: a re-founded line would bring its own
file (T3). `.forgejo/workflows/synapse-verify.yml` of this
repository is such a job: it runs after every push to `main` and
reads the root from the variable `SYNAPSE_ROOT`. It gates nothing.
