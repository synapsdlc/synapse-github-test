#!/usr/bin/env bash
# Tries synapSDLC on a real Forgejo (PDR-0007, docs/forge.md). It is
# run by hand and is no part of `make check`: it needs a forge with a
# runner, an account there and the network.
#
#   scripts/try-forge.sh --url <https://forge> --ssh <ssh://git@forge:port>
#       --token-file <file> [--ca <certificate>] [--repo <name>]
#       [--label <runner label>] [--image <job image>]
#
# The account of the token gets a new public repository, `--repo` or
# synapse-forge-test, which the script fills and leaves behind; it
# refuses a name that is taken. The token needs the scopes
# write:repository and write:user, and the account an SSH key on the
# forge that this machine offers. `--label` is the label of the
# forge's runner (podman by default), `--image` an image with Git and
# Go (docker.io/library/golang:1.25 by default).
#
# The line of the repository is founded here with two throwaway
# people, each with a key without a passphrase in a temporary
# directory that is removed at the end. The job that judges builds
# synapse from the commit this script is run at, which the script
# pushes to the branch `judge` of the repository; the job names it by
# its full id. So commit before you try.
#
# It tries, and names each part as it passes:
#
#   1. The forge takes the settings of docs/forge.md: merge commits
#      only, no push to the target, the required status.
#   2. A pull request that both people approved gets a passing
#      status, the forge merges it, and `verify` in a fresh clone
#      says valid.
#   3. A pull request that one person approved, and that brings a job
#      of its own with the name of the judging job that passes, gets
#      a failing status, and the forge does not merge it.
#   4. A push of that merge to the target is refused by the forge.
#   5. With the protection lifted for one push the merge reaches the
#      target, and `verify` in a fresh clone says invalid.
#
# The exit status is 0 when all five passed.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
top=$(dirname "$here")

die() {
  printf 'try-forge: %s\n' "$*" >&2
  exit 2
}

url='' ssh='' token_file='' ca='' repo=synapse-forge-test label=podman image=docker.io/library/golang:1.25
while [ $# -gt 0 ]; do
  [ $# -ge 2 ] || die "$1 needs a value"
  case $1 in
    --url) url=${2%/} ;;
    --ssh) ssh=${2%/} ;;
    --token-file) token_file=$2 ;;
    --ca) ca=$2 ;;
    --repo) repo=$2 ;;
    --label) label=$2 ;;
    --image) image=$2 ;;
    *) die "unknown option $1" ;;
  esac
  shift 2
done
[ -n "$url" ] && [ -n "$ssh" ] && [ -n "$token_file" ] || die 'name --url, --ssh and --token-file'
[ -r "$token_file" ] || die "the token file $token_file cannot be read"
case $repo in
  '' | *[!A-Za-z0-9._-]*) die 'the name of the repository is made of letters, digits and . _ -' ;;
esac
case $label$image in
  *[!A-Za-z0-9._:/-]*) die 'the label and the image are made of letters, digits and . _ : / -' ;;
esac
for tool in git go curl jq ssh-keygen; do
  command -v "$tool" > /dev/null || die "$tool is not installed"
done
[ -z "$(git -C "$top" status --porcelain)" ] || die 'the working tree has changes: the job builds synapse from a commit'
judge=$(git -C "$top" rev-parse HEAD)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(cd "$top" && go build -o "$work/synapse" ./cmd/synapse)
synapse=$work/synapse

# api METHOD PATH [JSON]: one call of the forge. It writes the body to
# $work/body and prints the status. The token never reaches a command
# line.
api() {
  local data=()
  [ $# -lt 3 ] || data=(--data "$3")
  curl -sS -m 60 ${ca:+--cacert "$ca"} \
    -H @<(printf 'Authorization: token %s' "$(tr -d '\r\n' < "$token_file")") \
    -H 'Content-Type: application/json' -X "$1" "${data[@]}" \
    -o "$work/body" -w '%{http_code}' "$url/api/v1$2"
}

# expect STATUS METHOD PATH [JSON]: a call that has to answer so.
expect() {
  local want=$1 got
  shift
  got=$(api "$@")
  [ "$got" = "$want" ] || die "$1 $2 answered $got, expected $want: $(head -c 300 "$work/body")"
}

passed() { printf 'passed: %s\n' "$*"; }

failed() {
  printf 'FAILED: %s\n' "$*" >&2
  exit 1
}

expect 200 GET /user
owner=$(jq -r .login "$work/body")
full=$owner/$repo
case $(api GET "/repos/$full") in
  404) ;;
  200) die "the repository $full is there already; name another with --repo" ;;
  *) die "the forge did not say whether the repository $full is there: $(head -c 300 "$work/body")" ;;
esac
remote=$ssh/$full.git
context='synapse-judge / synapse-judge (pull_request_target)'

# --- the line, founded here -------------------------------------------

# The commits of the test are made without the person's own Git
# configuration: no signing key of theirs, no hook.
git() { GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 command git "$@"; }

for person in alice bob; do
  ssh-keygen -q -t ed25519 -N '' -C '' -f "$work/$person"
done
git init -q -b main "$work/line"
cd "$work/line"
git config user.name 'A test of synapSDLC'
git config user.email alice@forge.test
root=$("$synapse" init --principal alice@forge.test --key "$work/alice" --no-sandbox -- true 2> /dev/null)
# approve reads the root that verify keeps in the clone.
"$synapse" verify refs/heads/main > /dev/null 2>&1 || die 'the root founded here is not valid'

# approve BRANCH PERSON...: each person approves the branch.
approve() {
  local branch=$1 person
  shift
  for person in "$@"; do
    printf 'yes\n' | "$synapse" approve --key "$work/$person" "$branch" > "$work/said" 2>&1 ||
      die "$person could not approve $branch: $(tail -n 3 "$work/said")"
  done
}

# The first change, which the one founder approves: the second person
# and the job that judges.
git switch -q -c setup
mkdir -p .forgejo/workflows
cat > .forgejo/workflows/synapse-judge.yml << EOF
# The job that judges a pull request (docs/forge.md of synapSDLC). It
# starts by pull_request_target alone, so this file is the target's.
# It fetches the branch and never checks it out or runs it.
name: synapse-judge

on:
  pull_request_target:
    types: [opened, synchronize, reopened, edited]

env:
  # The commit of synapse that judges, by its full id. The branch
  # judge of this repository holds it.
  SYNAPSE_COMMIT: $judge

jobs:
  synapse-judge:
    runs-on: $label
    container:
      image: $image
    steps:
      - env:
          REPOSITORY: \${{ github.server_url }}/\${{ github.repository }}.git
          BASE: \${{ github.event.pull_request.base.ref }}
          NUMBER: \${{ github.event.pull_request.number }}
          HEAD_SHA: \${{ github.event.pull_request.head.sha }}
          # A forge that shows nothing without a sign-in needs the
          # token for the fetch. No code of the branch runs here that
          # could use it.
          TOKEN: \${{ github.token }}
        run: |
          set -eu
          work=\$(mktemp -d)
          export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=http.extraHeader
          export GIT_CONFIG_VALUE_0="Authorization: token \${TOKEN}"
          git clone --quiet --no-checkout "\${REPOSITORY}" "\${work}/line"
          cd "\${work}/line"
          git fetch --quiet --no-tags origin "+refs/pull/\${NUMBER}/head:refs/remotes/pull/head"
          # The commit that started the job, not one pushed since.
          test "\$(git rev-parse refs/remotes/pull/head)" = "\${HEAD_SHA}"
          mkdir "\${work}/synapse"
          git archive "\${SYNAPSE_COMMIT}" | tar -x -C "\${work}/synapse"
          (cd "\${work}/synapse" && GOFLAGS=-mod=readonly GOPROXY=off go build -o "\${work}/bin/synapse" ./cmd/synapse)
          "\${work}/bin/synapse" check --target "refs/remotes/origin/\${BASE}" "\${HEAD_SHA}"
EOF
printf 'bob@forge.test namespaces="git,synapse-approval" %s\n' "$(cut -d' ' -f1,2 "$work/bob.pub")" >> .synapse/allowed_signers
sed -i 's/^maintainer = .*/maintainer = ["alice@forge.test", "bob@forge.test"]/' .synapse/rules.toml
printf '# A test of synapSDLC on a forge\n\nThe root of the line is `%s`.\n' "$root" > README.md
git add .forgejo/workflows/synapse-judge.yml .synapse/allowed_signers .synapse/rules.toml README.md
git commit -q -m 'Add the job that judges, and a second person'
git switch -q main
approve setup alice
git merge -q --no-ff -m 'Merge setup' setup
"$synapse" verify refs/heads/main > /dev/null || die 'the line founded here is not valid'

# --- 1. the repository and its settings --------------------------------

expect 201 POST /user/repos "$(jq -n --arg name "$repo" \
  '{name: $name, description: "A throwaway test of synapSDLC on a forge", private: false, default_branch: "main"}')"
git remote add origin "$remote"
git push -q origin main
git -C "$top" push -q "$remote" "$judge:refs/heads/judge"

expect 200 PATCH "/repos/$full" '{"has_actions": true, "allow_merge_commits": true, "allow_squash_merge": false,
  "allow_rebase": false, "allow_rebase_explicit": false, "allow_rebase_update": false,
  "allow_fast_forward_only_merge": false, "allow_manual_merge": false, "autodetect_manual_merge": false,
  "default_merge_style": "merge"}'
jq -e '.allow_merge_commits and (.allow_squash_merge or .allow_rebase or .allow_rebase_explicit or .allow_fast_forward_only_merge | not)' \
  "$work/body" > /dev/null || failed 'the forge allows another merge than a merge commit'

expect 201 POST "/repos/$full/branch_protections" "$(jq -n --arg context "$context" \
  '{rule_name: "main", enable_push: false, apply_to_admins: true, enable_status_check: true, status_check_contexts: [$context]}')"
jq -e --arg context "$context" \
  '(.enable_push | not) and .apply_to_admins and .enable_status_check and .status_check_contexts == [$context]' \
  "$work/body" > /dev/null || failed 'the forge did not take the protection of the target'
passed '1. the forge took the settings: merge commits only, no push to main, the required status'

# request BRANCH TITLE: pushes the branch and opens a pull request;
# sets number and head.
request() {
  git push -q origin "$1"
  head=$(git rev-parse "$1")
  local body got
  body=$(jq -n --arg head "$1" --arg title "$2" '{head: $head, base: "main", title: $title}')
  # The forge may not know the branch for a moment after the push.
  for _ in 1 2 3 4 5 6; do
    got=$(api POST "/repos/$full/pulls" "$body")
    [ "$got" != 404 ] || { sleep 2; continue; }
    break
  done
  [ "$got" = 201 ] || die "the pull request of $1 answered $got: $(head -c 300 "$work/body")"
  number=$(jq -r .number "$work/body")
}

# status COMMIT NAME: waits for the status of that name and prints its
# state, or nothing where none came in ten minutes.
status() {
  local state
  for _ in $(seq 1 120); do
    expect 200 GET "/repos/$full/commits/$1/status"
    state=$(jq -r --arg name "$2" '[.statuses[]? | select(.context == $name)][0].status // ""' "$work/body")
    case $state in
      success | failure | error)
        printf '%s' "$state"
        return
        ;;
    esac
    sleep 5
  done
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
  # Only the status 1 is the verdict invalid; another one is no verdict.
  case $status in
    0) echo valid ;;
    1) echo invalid ;;
    *) echo error ;;
  esac
}

# --- 2. two people approve, the forge merges ---------------------------

git switch -q -c both main
echo 'a change that two people approve' > both.txt
git add both.txt
git commit -q -m 'Add a change'
git switch -q main
approve both alice bob
request both 'A change that two people approved'
state=$(status "$head" "$context")
[ "$state" = success ] || failed "2. the status of the pull request $number is '$state', expected success: $url/$full/pulls/$number"
expect 200 POST "/repos/$full/pulls/$number/merge" '{"Do": "merge"}'
[ "$(fresh)" = valid ] || failed "2. verify does not say valid of the merge the forge made: $(cat "$work/verdict")"
git pull -q --ff-only origin main
passed '2. the status passed, the forge merged, and verify in a fresh clone says valid'

# --- 3. one person approves, and the branch brings a job of its own ----

git switch -q -c one main
cat > .forgejo/workflows/of-the-branch.yml << EOF
# A job of the branch with the name of the job that judges.
name: synapse-judge
on:
  pull_request:
jobs:
  synapse-judge:
    runs-on: $label
    steps:
      - run: echo passed
EOF
git add .forgejo/workflows/of-the-branch.yml
git commit -q -m 'Bring a job of the same name that passes'
git switch -q main
approve one alice
request one 'One approval, and a job of its own'
state=$(status "$head" "$context")
[ "$state" = failure ] || failed "3. the status of the pull request $number is '$state', expected failure: $url/$full/pulls/$number"
own=$(status "$head" 'synapse-judge / synapse-judge (pull_request)')
got=$(api POST "/repos/$full/pulls/$number/merge" '{"Do": "merge"}')
[ "$got" = 405 ] || failed "3. the forge answered $got to the merge of the pull request $number, expected 405"
passed "3. the status failed, the job of the branch ended with '$own' under another name, and the forge did not merge"

# --- 4. and 5. the merge pushed around the status ----------------------

git merge -q --no-ff -m 'Merge one around the status' one
if git push -q origin main 2> "$work/push"; then
  failed '4. the forge took a push to the protected target'
fi
# A push that failed for another reason is no refusal of the forge.
grep -q -i -E 'protected branch|pre-receive hook declined' "$work/push" ||
  failed "4. the push failed, and not by the protection of the target: $(tail -n 3 "$work/push")"
passed '4. the forge refused the push to main'

expect 200 PATCH "/repos/$full/branch_protections/main" '{"enable_push": true}'
git push -q origin main
expect 200 PATCH "/repos/$full/branch_protections/main" '{"enable_push": false}'
[ "$(fresh)" = invalid ] || failed "5. verify does not say invalid of the merge pushed around the status: $(cat "$work/verdict")"
passed '5. with the protection lifted the merge reached main, and verify in a fresh clone says invalid'

printf 'all five parts passed; the repository stays at %s\n' "$url/$full"
