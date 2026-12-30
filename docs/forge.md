# The settings of the forge

A forge can keep a change from the target until `synapse check` says
that its merge would be valid (PDR-0007). This page says which
settings do that, and what was tried on a real Forgejo and on
GitHub.

The forge prevents, Git proves. Nothing the forge does counts in
`verify`: an approval is a commit on the branch, signed by a person
(`docs/approve.md`), and the people of a project need no account of
their own on the forge for it. A merge that reaches the target
around the settings below is still found by `verify` in any clone.

## The settings

Three settings, and as the fourth the job that gives the status:

1. **Merge commits only.** Switch off squash, rebase, rebase with a
   merge commit and fast-forward as ways to merge, and the merge by
   hand that the forge detects. A squash or a rebase makes new
   commits that no approval names, and a fast-forward makes no merge
   commit: `verify` finds each of them invalid.
2. **No push to the target.** Protect the target branch, switch the
   push off and apply the rule to administrators as well.
3. **The required status.** Require the status of the job that
   judges, by its whole name. On Forgejo the name holds the workflow,
   the job and the event:
   `synapse-judge / synapse-judge (pull_request_target)`.
4. **The job** in `.forgejo/workflows/synapse-judge.yml` of the
   target branch, with Actions switched on for the repository and a
   runner that takes it (`docs/ci.md`).

Do not require a branch that is up to date with the target: bringing
it up to date makes a new tip, and the approvals name the old one
(`docs/ci.md`).

On Forgejo, by its API:

```
PATCH /api/v1/repos/<owner>/<repo>
{"has_actions": true, "allow_merge_commits": true,
 "allow_squash_merge": false, "allow_rebase": false,
 "allow_rebase_explicit": false, "allow_rebase_update": false,
 "allow_fast_forward_only_merge": false, "allow_manual_merge": false,
 "autodetect_manual_merge": false, "default_merge_style": "merge"}

POST /api/v1/repos/<owner>/<repo>/branch_protections
{"rule_name": "main", "enable_push": false, "apply_to_admins": true,
 "enable_status_check": true,
 "status_check_contexts": ["synapse-judge / synapse-judge (pull_request_target)"]}
```

In the pages of Forgejo the first is under Settings, Repository,
Pull requests, and the second under Settings, Branches.

## The job on Forgejo

`ci/forgejo.yml` is the published job (`docs/ci.md`). What the test
found about a job on Forgejo:

- **The label of the runner** is the forge's own. `runs-on` names a
  label a runner of your forge carries; a job whose label no runner
  carries waits without an end, and so does every merge.
- **A forge that shows nothing without a sign-in** refuses the fetch
  of the job, also in a public repository. The job then fetches with
  its own token, `${{ github.token }}`. That is safe here because the
  job runs no code of the branch.
- **Before a version of `synapse` is published** the job cannot
  install one. It can build `synapse` from a commit named by its full
  id, which a branch of the repository holds: the id names the
  content, whoever moves the branch. `scripts/try-forge.sh` writes
  such a job.
- **A job of the branch with the same names** gets another status:
  started by `pull_request`, its status is
  `synapse-judge / synapse-judge (pull_request)`, and the required
  one stays the target's.
- **A job that judges and cannot pass** locks the target: its repair
  is a change of the job file, which needs a passing status as well.
  The way out is the one that stays open to an administrator: lift
  the rule against the push, push the approved merge made with
  `git merge --no-ff`, and set the rule again. `verify` judges that
  merge like any other.

## What was tried

`scripts/try-forge.sh` makes a new repository on a Forgejo, founds a
line in it with two people, sets the settings above and tries five
things. All five passed on 2026-12-28 on Forgejo 15.0.13 with its
runner 12.13.3:

1. The forge takes the settings.
2. A pull request that both people approved gets a passing status,
   the forge merges it, and `verify` in a fresh clone says valid.
3. A pull request that one of the two approved, and that brings a
   job of its own with the names of the judging job, gets a failing
   status, and the forge does not merge it.
4. A push of that merge to the target is refused, for an
   administrator as well.
5. With the rule against the push lifted for one push, the merge
   reaches the target, and `verify` in a fresh clone says invalid
   (F2).

```
scripts/try-forge.sh --url https://forge.example --ssh ssh://git@forge.example:22 \
    --token-file <file with a token> [--ca <certificate>] [--repo <name>] \
    [--label <runner label>] [--image <job image>]
```

The head of the script says what it needs. It leaves the repository
on the forge.

Two of the three jobs of this repository,
`.forgejo/workflows/synapse-judge.yml` and `synapse-verify.yml`
(the third, `synapse-tag.yml`, is in `docs/releasing.md`), were tried word for word on the same day
in a throwaway repository with a line of its own: the judging job
passed on an approved pull request and failed on one without an
approval, which the forge then refused to merge, and the job of
`verify` passed after the first push and after the forge's merge.
Since then the three jobs name their image by its digest
(`docs/ci.md`); with that line they have not run on a forge.
The variable is set with
`POST /api/v1/repos/<owner>/<repo>/actions/variables/SYNAPSE_ROOT`
and the body `{"value": "<id of the root>"}`.

## Whom the required status stops

The required status stops a person who cannot write to the
repository. It does not stop one who can: a status belongs to a
commit and a name, not to a pull request. Whoever may push a branch
can open a second pull request of the same commit against a branch
of their own, whose job file is then read by `pull_request_target`
and gives the same name a passing status; whoever may write
statuses can set one by the API. The second was tried on Forgejo
15.0.13 on 2026-12-29: a pull request without an approval, whose
status had failed, was merged by the forge after
`POST /api/v1/repos/<owner>/<repo>/statuses/<commit>` set the
required name to `success`. The first follows from how Forgejo keeps
statuses and was not tried. `verify` still finds such a merge
invalid: the forge prevents, Git proves. Where the forge is to
hold people with write access as well, let only the holders of
roles push branches, and take the changes of others from forks.

## A pull request from a fork

An approval is a commit on the branch, and the branch of a fork lies
where the maintainer may not always write. `CONTRIBUTING.md` names
the two ways; `scripts/try-fork.sh` tries them. It makes a new
repository on a Forgejo and a fork of it in an organisation, founds
a line with one maintainer, and lets a contributor without a key
commit in the fork. All four parts passed on 2026-12-30 on Forgejo
15.0.13:

1. A pull request from the fork without an approval gets a failing
   status from the job of the target, and the forge does not merge
   it. The fork brought a job of its own with the names of the
   judging job: it ran and ended with `success`, under the other
   name, `synapse-judge / synapse-judge (pull_request)`.
2. The maintainer fetches `refs/pull/<n>/head`, approves it and
   pushes the approval to the branch of the fork. The same pull
   request gets a passing status, the forge merges it, and `verify`
   in a fresh clone says valid.
3. The maintainer pushes the approved branch of a second pull
   request to the project and opens a pull request from it. That
   one gets a passing status, the forge merges it, and `verify` in
   a fresh clone says valid. The forge goes on showing the pull
   request of the fork as open, though its commits are on the
   target: the forge was told not to look for merges made by hand,
   and a person closes it.
4. In both ways the commits of the contributor are on the target
   with the ids and the author they had in the fork.

```
scripts/try-fork.sh --url https://forge.example --ssh ssh://git@forge.example:22 \
    --token-file <file with a token> --fork-owner <organisation> [--ca <certificate>] \
    [--repo <name>] [--label <runner label>] [--image <job image>]
```

It leaves both repositories on the forge.

Not tried with a fork:

- The tick with which a contributor lets the maintainer push to
  the branch. The account of the trial could write to the
  organisation of the fork in any case, so the push of part 2 says
  nothing about the tick.
- A fork of another account, and a fork that is private.
- A contributor who pushes after the approval. The approval names
  a tip; the job then judges the new tip, which has none.

Not tried at all:

- Two accounts. The two people of the test are two principals with a
  key each; one account of the forge pushed for both and merged.
  `verify` reads no account.
- The line of `ci/forgejo.yml` that installs a published version of
  `synapse`: the job of the test builds `synapse` from a commit.
  The rest of the published job is the job that was tried.
- The pages of Forgejo: every setting was made by the API.
- GitLab.

## GitHub

The same four settings, in the words of GitHub. `scripts/try-github.sh`
makes them by the API:

1. **Merge commits only.** Switch off squash and rebase for the
   repository (`allow_squash_merge`, `allow_rebase_merge`).
2. **No push to the target.** A ruleset of the repository for the
   target branch, with no one who may bypass it, and the rules
   `deletion`, `non_fast_forward` and `pull_request` (no review
   asked, `merge` as the only way to merge).
3. **The required check.** In the same ruleset the rule
   `required_status_checks` with the check `synapse-judge`, bound to
   the app GitHub Actions (`integration_id` 15368). On GitHub the
   name of a check is the name of the job alone and holds no event.
4. **The job** in `.github/workflows/synapse-judge.yml` of the
   default branch (`ci/github.yml`), and in a public repository the
   policy of Actions that lets it start by `pull_request_target`:

   ```
   POST /repos/<owner>/<repo>/actions/policies      X-GitHub-Api-Version: 2026-03-10
   {"name": "judge", "enforcement": "active",
    "conditions": {"workflow_path": {"include": [".github/workflows/synapse-judge.yml"], "exclude": []}},
    "rules": [{"type": "restrict_action_events", "parameters": {"allowed_events": ["pull_request_target"]}}]}
   ```

The settings were tried by hand on 2026-12-30 in a public repository
of an organisation on the free plan, with a fork in the account that
owns the organisation. On that plan a private repository of an
organisation has no rulesets, so the trial was public. The job was
`ci/github.yml` with one difference: it built `synapse` from a
commit of the repository, where the published job installs a
version. What was seen:

1. A pull request from the fork without an approval gets a failing
   check from the job of the target, and GitHub does not merge it
   ("Required status check "synapse-judge" is failing").
2. The fork brought a job of its own, started by `pull_request`,
   with the name of the judging job. It passed and gave a check of
   the same name from the same app. GitHub asks every check of the
   name to pass: the pull request stayed shut when the job of the
   fork passed after the job of the target had failed, and when it
   passed while the job of the target still ran.
3. A status of the name set to `success` by the API, by the
   administrator, opens nothing: the required check is bound to the
   app.
4. A push to the target is refused, for the administrator as well.
5. Both ways of a contribution from a fork work as on Forgejo: the
   approval pushed to the branch of the fork and the same pull
   request merged, and the approved branch pushed to the project
   with a second pull request. After each `verify` in a fresh clone
   says valid, and the commits of the contributor are on the target
   with their ids and their author. GitHub shows the pull request
   of the fork as merged once its commits are on the target.
6. **Where the job of the target does not start, the gate is
   open.** With the policy of point 4 above missing, the run of the
   target ended as `startup_failure` with no job and no check. The
   job of the fork was then the only check of the name, and GitHub
   merged a pull request without an approval. `verify` in a fresh
   clone says invalid of that merge (M4, M5): the forge prevents,
   Git proves.
7. GitHub reads the file of the job from the default branch, not
   from the branch a pull request names as its target. A pull
   request against a branch of one's own therefore runs the job of
   the default branch and no job file of that branch.
8. A ruleset of the repository refuses the rule `workflows`, which
   would require the job file itself in the place of a name (422).

What keeps point 6 from a project, all of it settings: set the
policy before the check is required; open one pull request without
an approval and see its check fail; and let the job that runs
`verify` after every push to the target name a merge that came
through. GitHub can also hold back the jobs of a pull request from
a fork until a person lets them run ("Require approval for all
external contributors" in the settings of Actions), so that a
stranger's job of the same name gives no check unasked; that
setting was not tried.

```
scripts/try-github.sh --owner <organisation> [--repo <name>]
```

The script repeats points 1 to 6 in a new public repository and a
fork of it, and leaves both behind; its head says what it needs and
what it publishes. **The script itself has not run**: the trial was
made by hand with the calls it holds.

Not tried on GitHub:

- The line of `ci/github.yml` that installs a published version of
  `synapse`, and the job with its actions pinned to commits.
- A ruleset of an organisation that requires the job file itself.
  The documents of GitHub name such rulesets for its paid plans
  alone, so a project on the free plan has none.
- A second account. One account owned the organisation, made the
  fork, pushed for the maintainer and for the contributor, and
  merged. GitHub holds back the jobs of a first contribution from a
  fork until a person lets them run; the account of the trial was
  no stranger, so that was not seen.
- A person who may write to the repository and lets a job of a
  branch write a check of the name with the token of the job.
- A private repository, a merge queue, and the pages of GitHub:
  every setting was made by the API.
- The jobs of this repository under `.github/workflows`
  (`docs/publication.md`).
