#!/usr/bin/env bash
# Tries the judging job, the settings and a contribution from a fork
# on GitHub (docs/publication.md, section 3; docs/forge.md). It is run
# by hand and is no part of `make check`: it needs the network, the
# program `gh` signed in to an account, and an organisation in which
# that account may make a repository and set its rules.
#
#   scripts/try-github.sh --owner <organisation> [--repo <name>]
#
# The organisation gets a new PUBLIC repository, `--repo` or
# synapse-github-test, and the account a fork of it; the script fills
# both and leaves them behind. It refuses a name that is taken. The
# sign-in of `gh` needs the scopes repo and workflow. No token reaches
# this script: `gh` makes every call and hands Git its credential.
#
# What becomes public: a line founded here with one throwaway person,
# and the branch `judge`, one commit without a history that holds the
# tree of the commit this script is run at. The job that judges builds
# synapse from it, since the module path is not served yet. So commit
# before you try, and run it only at a commit whose tree may be read
# by everyone.
#
# The maintainer of the line has a key without a passphrase in a
# temporary directory that is removed at the end. The contributor has
# no key and no role: they commit in a clone of the fork.
#
# It tries, and names each part as it passes:
#
#   1. GitHub takes the settings: merge commits only, a ruleset of the
#      target (no push, no deletion, a pull request, the check
#      `synapse-judge` of GitHub Actions), and the policy that lets the
#      judging job start by pull_request_target.
#   2. A pull request from the fork without an approval, which brings
#      a job of its own with the name of the judging job that passes,
#      gets a failing check from the job of the target, and GitHub
#      does not merge it; nor after a status of that name is set by
#      the API.
#   3. A push to the target is refused, for the administrator as well.
#   4. The first way: the maintainer fetches refs/pull/<n>/head,
#      approves it and pushes the approval to the branch of the fork.
#      The same pull request passes, GitHub merges it, and `verify` in
#      a fresh clone says valid.
#   5. The second way: the maintainer pushes the approved branch to
#      the project and opens a pull request from it. It passes, GitHub
#      merges it, and `verify` in a fresh clone says valid.
#   6. In both ways the commits of the contributor are on the target
#      with the ids and the author they had in the fork.
#   7. With the policy removed the job of the target cannot start. The
#      job of the fork alone then meets the required check: GitHub
#      merges a pull request without an approval, and `verify` in a
#      fresh clone says invalid. The policy is set again afterwards;
#      the line of the trial stays invalid.
#
# The exit status is 0 when all seven passed.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
top=$(dirname "$here")

die() {
  printf 'try-github: %s\n' "$*" >&2
  exit 2
}

org='' repo=synapse-github-test
while [ $# -gt 0 ]; do
  [ $# -ge 2 ] || die "$1 needs a value"
  case $1 in
    --owner) org=$2 ;;
    --repo) repo=$2 ;;
    *) die "unknown option $1" ;;
  esac
  shift 2
done
[ -n "$org" ] || die 'name --owner'
case $repo$org in
  *[!A-Za-z0-9._-]*) die 'the names of the repository and of the organisation are made of letters, digits and . _ -' ;;
esac
for tool in git go gh jq ssh-keygen; do
  command -v "$tool" > /dev/null || die "$tool is not installed"
done
[ -z "$(git -C "$top" status --porcelain)" ] || die 'the working tree has changes: the job builds synapse from a commit'

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(cd "$top" && go build -o "$work/synapse" ./cmd/synapse)
synapse=$work/synapse

# The app whose checks the ruleset requires: GitHub Actions.
actions_app=15368
# The version of the API that knows the policies of Actions.
policies='X-GitHub-Api-Version: 2026-03-10'

# api ARGUMENTS: one call of GitHub by `gh api`. It writes the body to
# $work/body, also the body of a refusal, and fails where GitHub
# refused.
api() {
  gh api "$@" > "$work/body" 2> "$work/said"
}

# expect ARGUMENTS: a call that has to succeed.
expect() {
  api "$@" || die "gh api $* failed: $(head -c 300 "$work/body") $(grep -v -e '^hint' -e '^  -' "$work/said" | head -c 300)"
}

passed() { printf 'passed: %s\n' "$*"; }

failed() {
  printf 'FAILED: %s\n' "$*" >&2
  exit 1
}

expect user
login=$(jq -r .login "$work/body")
[ "$login" != "$org" ] || die 'the fork needs another owner than the organisation'
full=$org/$repo
for name in "$full" "$login/$repo"; do
  if api "repos/$name"; then
    die "the repository $name is there already; name another with --repo"
  fi
  [ "$(jq -r '.status // ""' "$work/body")" = 404 ] ||
    die "GitHub did not say whether the repository $name is there: $(head -c 300 "$work/body")"
done
expect "orgs/$org"
web=https://github.com
remote=$web/$full.git
fork=$web/$login/$repo.git
context=synapse-judge

# The commits of the test are made without the person's own Git
# configuration: no signing key of theirs, no hook. `gh` hands Git the
# credential for GitHub.
git() {
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 \
    GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=credential.https://github.com.helper \
    GIT_CONFIG_VALUE_0='!gh auth git-credential' command git "$@"
}

# The source that judges, without its history.
judge=$(GIT_AUTHOR_NAME=synapSDLC GIT_AUTHOR_EMAIL=judge@github.test \
  GIT_COMMITTER_NAME=synapSDLC GIT_COMMITTER_EMAIL=judge@github.test \
  git -C "$top" commit-tree -m 'The source of the synapse that judges' 'HEAD^{tree}')

# --- the line, founded here, and its repository -------------------------

ssh-keygen -q -t ed25519 -N '' -C '' -f "$work/maintainer"
git init -q -b main "$work/line"
cd "$work/line"
git config user.name 'The maintainer of a test of synapSDLC'
git config user.email maintainer@github.test
root=$("$synapse" init --principal maintainer@github.test --key "$work/maintainer" --no-sandbox -- true 2> /dev/null)
"$synapse" verify refs/heads/main > /dev/null 2>&1 || die 'the root founded here is not valid'

approve() {
  "$synapse" approve --yes --key "$work/maintainer" "$1" > "$work/said" 2>&1 ||
    die "the maintainer could not approve $1: $(tail -n 3 "$work/said")"
}

git switch -q -c setup
mkdir -p .github/workflows
cat > .github/workflows/synapse-judge.yml << EOF
# The job that judges a pull request (ci/github.yml of synapSDLC),
# with synapse built from a commit in the place of an installed
# version. It starts by pull_request_target alone, so this file is
# the target's, also for a pull request from a fork. It fetches the
# branch and never checks it out or runs it.
name: synapse-judge

on:
  pull_request_target:
    types: [opened, synchronize, reopened, edited]

env:
  SYNAPSE_COMMIT: $judge

permissions:
  contents: read

jobs:
  synapse-judge:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          ref: \${{ github.event.pull_request.base.sha }}
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version: stable
          cache: false
      - env:
          BASE: \${{ github.event.pull_request.base.ref }}
          NUMBER: \${{ github.event.pull_request.number }}
          HEAD_SHA: \${{ github.event.pull_request.head.sha }}
        run: |
          set -eu
          work=\$(mktemp -d)
          git fetch --no-tags origin \\
            "+refs/heads/\${BASE}:refs/remotes/origin/\${BASE}" \\
            "+refs/heads/judge:refs/remotes/origin/judge" \\
            "+refs/pull/\${NUMBER}/head:refs/remotes/pull/head"
          test "\$(git rev-parse refs/remotes/pull/head)" = "\${HEAD_SHA}"
          mkdir "\${work}/synapse"
          git archive "\${SYNAPSE_COMMIT}" | tar -x -C "\${work}/synapse"
          (cd "\${work}/synapse" && GOFLAGS=-mod=readonly GOPROXY=off go build -o "\${work}/bin/synapse" ./cmd/synapse)
          "\${work}/bin/synapse" check --target "refs/remotes/origin/\${BASE}" "\${HEAD_SHA}"
EOF
printf '# A test of synapSDLC on GitHub\n\nThe root of the line is `%s`.\n' "$root" > README.md
git add .github/workflows/synapse-judge.yml README.md
git commit -q -m 'Add the job that judges'
git switch -q main
approve setup
git merge -q --no-ff -m 'Merge setup' setup
"$synapse" verify refs/heads/main > /dev/null || die 'the line founded here is not valid'

# --- 1. the repository and its settings ---------------------------------

expect -X POST "orgs/$org/repos" -f name="$repo" -F private=false \
  -f description='A throwaway test of synapSDLC on GitHub'
git remote add origin "$remote"
git push -q origin main
git -C "$top" push -q "$remote" "$judge:refs/heads/judge"
expect -X PATCH "repos/$full" -F allow_merge_commit=true -F allow_squash_merge=false -F allow_rebase_merge=false

# set_policy: lets the judging job start by pull_request_target, which
# GitHub blocks in a public repository without it; sets policy.
set_policy() {
  jq -n '{name: "judge", enforcement: "active",
    conditions: {workflow_path: {include: [".github/workflows/synapse-judge.yml"], exclude: []}},
    rules: [{type: "restrict_action_events", parameters: {allowed_events: ["pull_request_target"]}}]}' > "$work/policy.json"
  expect -X POST -H "$policies" "repos/$full/actions/policies" --input "$work/policy.json"
  policy=$(jq -r .id "$work/body")
}
set_policy

jq -n --arg context "$context" --argjson app "$actions_app" '{name: "main", target: "branch", enforcement: "active",
  bypass_actors: [], conditions: {ref_name: {include: ["refs/heads/main"], exclude: []}},
  rules: [{type: "deletion"}, {type: "non_fast_forward"},
    {type: "pull_request", parameters: {required_approving_review_count: 0, dismiss_stale_reviews_on_push: false,
      require_code_owner_review: false, require_last_push_approval: false,
      required_review_thread_resolution: false, allowed_merge_methods: ["merge"]}},
    {type: "required_status_checks", parameters: {strict_required_status_checks_policy: false,
      do_not_enforce_on_create: false,
      required_status_checks: [{context: $context, integration_id: $app}]}}]}' > "$work/ruleset.json"
expect -X POST "repos/$full/rulesets" --input "$work/ruleset.json"
passed '1. GitHub took the settings: merge commits only, the ruleset of the target, the policy for pull_request_target'

# --- the fork and its contributor ---------------------------------------

expect -X POST "repos/$full/forks"
for _ in 1 2 3 4 5 6 7 8 9 10; do
  git clone -q "$fork" "$work/fork" 2> /dev/null && break
  sleep 3
done
[ -d "$work/fork/.git" ] || die "the fork $login/$repo could not be cloned"
git -C "$work/fork" config user.name 'A contributor'
git -C "$work/fork" config user.email contributor@fork.test
git -C "$work/fork" remote add project "$remote"

# contribute BRANCH FILE: the contributor commits twice on a branch of
# the fork, cut from the target as the project holds it, and pushes it.
contribute() {
  git -C "$work/fork" fetch -q project main
  git -C "$work/fork" switch -q -c "$1" FETCH_HEAD
  echo "a change from the fork" > "$work/fork/$2"
  git -C "$work/fork" add "$2"
  git -C "$work/fork" commit -q -m "Add $2"
  echo "and a second line" >> "$work/fork/$2"
  git -C "$work/fork" commit -q -a -m "Go on with $2"
  git -C "$work/fork" push -q origin "$1" 2> /dev/null
}

# request HEAD TITLE BODY: opens a pull request against main; sets
# number.
request() {
  expect -X POST "repos/$full/pulls" -f head="$1" -f base=main -f title="$2" -f body="$3"
  number=$(jq -r .number "$work/body")
}

# checks COMMIT COUNT: waits until the commit has that many checks of
# the name and all of them ended; prints what they concluded, sorted,
# or nothing where they did not come in time. GitHub does not know a
# commit pushed to the fork at once, so a refused call is asked again.
checks() {
  local said
  for _ in $(seq 1 120); do
    if ! api "repos/$full/commits/$1/check-runs"; then
      sleep 5
      continue
    fi
    said=$(jq -r --arg name "$context" --argjson count "$2" '[.check_runs[] | select(.name == $name)]
      | if length >= $count and all(.[]; .status == "completed") then map(.conclusion) | sort | join(" ") else "" end' "$work/body")
    if [ -n "$said" ]; then
      printf '%s' "$said"
      return
    fi
    sleep 5
  done
}

# merge NUMBER: asks GitHub to merge the pull request; prints merged,
# or the status of the refusal.
merge() {
  api -X PUT "repos/$full/pulls/$1/merge" -f merge_method=merge || true
  jq -r 'if .merged == true then "merged" else (.status // "error") end' "$work/body"
}

# fresh: what verify says of the target in a fresh clone.
fresh() {
  local status=0
  rm -rf "$work/fresh"
  if ! git clone -q "$remote" "$work/fresh" 2> "$work/verdict"; then
    echo error
    return
  fi
  "$synapse" verify -C "$work/fresh" --root "$root" refs/heads/main > "$work/verdict" 2>&1 || status=$?
  case $status in
    0) echo valid ;;
    1) echo invalid ;;
    *) echo error ;;
  esac
}

# kept TIP: the commits of the contributor up to the tip are on the
# target of the fresh clone, with their author.
kept() {
  git -C "$work/fresh" merge-base --is-ancestor "$1" refs/heads/main || return 1
  [ "$(git -C "$work/fresh" log -1 --format=%ae "$1")" = contributor@fork.test ] &&
    [ "$(git -C "$work/fresh" log -1 --format=%ae "$1~1")" = contributor@fork.test ]
}

# --- 2. a pull request from the fork, not approved ----------------------

contribute first first.txt
# The fork brings a job of its own with the name of the judging job.
cat > "$work/fork/.github/workflows/of-the-fork.yml" << EOF
name: synapse-judge
on:
  pull_request:
jobs:
  synapse-judge:
    runs-on: ubuntu-latest
    steps:
      - run: echo passed
EOF
git -C "$work/fork" add .github/workflows/of-the-fork.yml
git -C "$work/fork" commit -q -m 'Bring a job of the same name that passes'
git -C "$work/fork" push -q origin first 2> /dev/null
tip_one=$(git -C "$work/fork" rev-parse first)
request "$login:first" 'A change from a fork' 'The first way: the approval is pushed to the branch of the fork.'
one=$number
said=$(checks "$tip_one" 2)
[ "$said" = 'failure success' ] || failed "2. the checks of the pull request $one concluded '$said', expected 'failure success': $web/$full/pull/$one"
got=$(merge "$one")
[ "$got" = 405 ] || failed "2. GitHub answered '$got' to the merge of the pull request $one, expected 405"
expect -X POST "repos/$full/statuses/$tip_one" -f state=success -f context="$context" -f description='set by the API'
sleep 5
got=$(merge "$one")
[ "$got" = 405 ] || failed "2. GitHub answered '$got' to the merge of the pull request $one after a status set by the API, expected 405"
passed '2. the job of the target failed the pull request of the fork; the job of the fork passed under the same name; GitHub did not merge, nor after a status set by the API'

# --- 3. a push to the target --------------------------------------------

git switch -q -c direct main
echo 'a change pushed to the target' > direct.txt
git add direct.txt
git commit -q -m 'Direct'
if git push -q origin direct:main 2> "$work/said"; then
  failed '3. GitHub took a push to the target'
fi
grep -q 'GH013' "$work/said" || failed "3. the push to the target failed for another reason: $(head -c 300 "$work/said")"
git switch -q main
passed '3. GitHub refused a push to the target by the administrator'

# --- 4. the first way: the approval goes to the branch of the fork ------

git fetch -q origin "refs/pull/$one/head:pull-$one"
[ "$(git rev-parse "pull-$one")" = "$tip_one" ] || failed "4. refs/pull/$one/head is not the tip of the fork"
approve "pull-$one"
git push -q "$fork" "pull-$one:first" 2> /dev/null || failed '4. the fork did not take the push of the approval'
approved=$(git rev-parse "pull-$one")
said=$(checks "$approved" 2)
[ "$said" = 'success success' ] || failed "4. the checks of the pull request $one concluded '$said' after the approval, expected 'success success': $web/$full/pull/$one"
got=$(merge "$one")
[ "$got" = merged ] || failed "4. GitHub answered '$got' to the merge of the approved pull request $one"
[ "$(fresh)" = valid ] || failed "4. verify does not say valid of the merge GitHub made: $(cat "$work/verdict")"
kept "$tip_one" || failed '6. the commits of the contributor are not on the target as the fork held them'
git pull -q --ff-only origin main
passed '4. the approval reached the branch of the fork, the same pull request passed, GitHub merged, and verify in a fresh clone says valid'

# --- 5. the second way: the approved branch goes to the project ---------

# The target holds the job of the fork by now, so every pull request
# gets two checks of the name.
contribute second second.txt
tip_two=$(git -C "$work/fork" rev-parse second)
request "$login:second" 'A second change from a fork' 'The second way: the maintainer opens a pull request of the approved branch.'
two=$number
git fetch -q origin "refs/pull/$two/head:pull-$two"
[ "$(git rev-parse "pull-$two")" = "$tip_two" ] || failed "5. refs/pull/$two/head is not the tip of the fork"
approve "pull-$two"
git push -q origin "pull-$two" 2> /dev/null
approved=$(git rev-parse "pull-$two")
request "pull-$two" 'A second change from a fork, approved' "Takes #$two with the approval."
three=$number
said=$(checks "$approved" 2)
[ "$said" = 'success success' ] || failed "5. the checks of the pull request $three concluded '$said', expected 'success success': $web/$full/pull/$three"
got=$(merge "$three")
[ "$got" = merged ] || failed "5. GitHub answered '$got' to the merge of the pull request $three"
[ "$(fresh)" = valid ] || failed "5. verify does not say valid of the merge GitHub made: $(cat "$work/verdict")"
kept "$tip_two" || failed '6. the commits of the contributor are not on the target as the fork held them'
git pull -q --ff-only origin main
expect "repos/$full/pulls/$two"
first_state=$(jq -r 'if .merged then "merged" else .state end' "$work/body")
passed "5. the approved branch reached the project, its pull request $three passed, GitHub merged, and verify in a fresh clone says valid; the pull request $two of the fork is shown as '$first_state'"
passed '6. in both ways the commits of the contributor are on the target with their ids and their author'

# --- 7. the job of the target cannot start ------------------------------

expect -X DELETE -H "$policies" "repos/$full/actions/policies/$policy"
contribute third third.txt
tip_three=$(git -C "$work/fork" rev-parse third)
request "$login:third" 'A third change from a fork, not approved' 'The job of the target cannot start.'
four=$number
said=$(checks "$tip_three" 1)
# The run of the target ends before it has a job, and so without a check.
start=''
for _ in $(seq 1 24); do
  expect "repos/$full/actions/runs?head_sha=$tip_three&event=pull_request_target"
  start=$(jq -r '.workflow_runs[0].conclusion // ""' "$work/body")
  [ -z "$start" ] || break
  sleep 5
done
got=$(merge "$four")
set_policy
[ "$start" = startup_failure ] || failed "7. the run of the target ended as '$start', expected startup_failure: $web/$full/pull/$four"
[ "$said" = success ] || failed "7. the checks of the pull request $four concluded '$said', expected 'success' alone: $web/$full/pull/$four"
[ "$got" = merged ] || failed "7. GitHub answered '$got' to the merge of the pull request $four; the job of the fork alone did not open it"
[ "$(fresh)" = invalid ] || failed "7. verify does not say invalid of the merge without an approval: $(cat "$work/verdict")"
passed '7. with the policy removed the job of the target did not start, the job of the fork alone met the required check, GitHub merged without an approval, and verify in a fresh clone says invalid'

printf 'all seven parts passed; the repositories stay at %s and %s\n' "$web/$full" "$web/$login/$repo"
