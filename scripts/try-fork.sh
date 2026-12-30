#!/usr/bin/env bash
# Tries a contribution from a fork on a real Forgejo (the plan after
# 1.0.0, G1; docs/forge.md). It is run by hand and is no part of
# `make check`: it needs a forge with a runner, an account there, an
# organisation that the account may write to, and the network.
#
#   scripts/try-fork.sh --url <https://forge> --ssh <ssh://git@forge:port>
#       --token-file <file> --fork-owner <organisation> [--ca <certificate>]
#       [--repo <name>] [--label <runner label>] [--image <job image>]
#
# The account of the token gets a new public repository, `--repo` or
# synapse-fork-test, and the organisation a fork of it; the script
# fills both and leaves them behind. It refuses a name that is taken.
# The token needs the scopes write:repository, write:user and
# write:organization, and the account an SSH key on the forge that
# this machine offers.
#
# The line is founded here with one throwaway person, the maintainer,
# whose key without a passphrase lies in a temporary directory that is
# removed at the end. The contributor has no key and no role: they
# commit in a clone of the fork. The job that judges builds synapse
# from the commit this script is run at, as scripts/try-forge.sh has
# it. So commit before you try.
#
# It tries, and names each part as it passes:
#
#   1. A pull request from the fork without an approval gets a
#      failing status from the job of the target, which runs no line
#      of the fork, and the forge does not merge it.
#   2. The first way: the maintainer fetches refs/pull/<n>/head,
#      approves it and pushes the approval to the branch of the fork.
#      The same pull request gets a passing status, the forge merges
#      it, and `verify` in a fresh clone says valid.
#   3. The second way: the maintainer pushes the approved branch to
#      the project and opens a pull request from it. It gets a
#      passing status, the forge merges it, and `verify` in a fresh
#      clone says valid.
#   4. In both ways the commits of the contributor are on the target
#      with the ids and the author they had in the fork.
#
# The exit status is 0 when all four passed.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
top=$(dirname "$here")

die() {
  printf 'try-fork: %s\n' "$*" >&2
  exit 2
}

url='' ssh='' token_file='' ca='' org='' repo=synapse-fork-test label=podman image=docker.io/library/golang:1.25
while [ $# -gt 0 ]; do
  [ $# -ge 2 ] || die "$1 needs a value"
  case $1 in
    --url) url=${2%/} ;;
    --ssh) ssh=${2%/} ;;
    --token-file) token_file=$2 ;;
    --fork-owner) org=$2 ;;
    --ca) ca=$2 ;;
    --repo) repo=$2 ;;
    --label) label=$2 ;;
    --image) image=$2 ;;
    *) die "unknown option $1" ;;
  esac
  shift 2
done
[ -n "$url" ] && [ -n "$ssh" ] && [ -n "$token_file" ] && [ -n "$org" ] || die 'name --url, --ssh, --token-file and --fork-owner'
[ -r "$token_file" ] || die "the token file $token_file cannot be read"
case $repo$org in
  *[!A-Za-z0-9._-]*) die 'the names of the repository and of the organisation are made of letters, digits and . _ -' ;;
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
[ "$owner" != "$org" ] || die 'the fork needs another owner than the account of the token'
full=$owner/$repo
for name in "$full" "$org/$repo"; do
  case $(api GET "/repos/$name") in
    404) ;;
    200) die "the repository $name is there already; name another with --repo" ;;
    *) die "the forge did not say whether the repository $name is there: $(head -c 300 "$work/body")" ;;
  esac
done
expect 200 GET "/orgs/$org"
remote=$ssh/$full.git
fork=$ssh/$org/$repo.git
context='synapse-judge / synapse-judge (pull_request_target)'

# The commits of the test are made without the person's own Git
# configuration: no signing key of theirs, no hook.
git() { GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 command git "$@"; }

# --- the line, founded here, and its repository -------------------------

ssh-keygen -q -t ed25519 -N '' -C '' -f "$work/maintainer"
git init -q -b main "$work/line"
cd "$work/line"
git config user.name 'The maintainer of a test of synapSDLC'
git config user.email maintainer@forge.test
root=$("$synapse" init --principal maintainer@forge.test --key "$work/maintainer" --no-sandbox -- true 2> /dev/null)
"$synapse" verify refs/heads/main > /dev/null 2>&1 || die 'the root founded here is not valid'

approve() {
  "$synapse" approve --yes --key "$work/maintainer" "$1" > "$work/said" 2>&1 ||
    die "the maintainer could not approve $1: $(tail -n 3 "$work/said")"
}

git switch -q -c setup
mkdir -p .forgejo/workflows
cat > .forgejo/workflows/synapse-judge.yml << EOF
# The job that judges a pull request (docs/forge.md of synapSDLC). It
# starts by pull_request_target alone, so this file is the target's,
# also for a pull request from a fork. It fetches the branch and
# never checks it out or runs it.
name: synapse-judge

on:
  pull_request_target:
    types: [opened, synchronize, reopened, edited]

env:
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
          TOKEN: \${{ github.token }}
        run: |
          set -eu
          work=\$(mktemp -d)
          export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=http.extraHeader
          export GIT_CONFIG_VALUE_0="Authorization: token \${TOKEN}"
          git clone --quiet --no-checkout "\${REPOSITORY}" "\${work}/line"
          cd "\${work}/line"
          git fetch --quiet --no-tags origin "+refs/pull/\${NUMBER}/head:refs/remotes/pull/head"
          test "\$(git rev-parse refs/remotes/pull/head)" = "\${HEAD_SHA}"
          mkdir "\${work}/synapse"
          git archive "\${SYNAPSE_COMMIT}" | tar -x -C "\${work}/synapse"
          (cd "\${work}/synapse" && GOFLAGS=-mod=readonly GOPROXY=off go build -o "\${work}/bin/synapse" ./cmd/synapse)
          "\${work}/bin/synapse" check --target "refs/remotes/origin/\${BASE}" "\${HEAD_SHA}"
EOF
printf '# A test of synapSDLC with a fork\n\nThe root of the line is `%s`.\n' "$root" > README.md
git add .forgejo/workflows/synapse-judge.yml README.md
git commit -q -m 'Add the job that judges'
git switch -q main
approve setup
git merge -q --no-ff -m 'Merge setup' setup
"$synapse" verify refs/heads/main > /dev/null || die 'the line founded here is not valid'

expect 201 POST /user/repos "$(jq -n --arg name "$repo" \
  '{name: $name, description: "A throwaway test of synapSDLC with a fork", private: false, default_branch: "main"}')"
git remote add origin "$remote"
git push -q origin main
git -C "$top" push -q "$remote" "$judge:refs/heads/judge"
expect 200 PATCH "/repos/$full" '{"has_actions": true, "allow_merge_commits": true, "allow_squash_merge": false,
  "allow_rebase": false, "allow_rebase_explicit": false, "allow_rebase_update": false,
  "allow_fast_forward_only_merge": false, "allow_manual_merge": false, "autodetect_manual_merge": false,
  "default_merge_style": "merge"}'
expect 201 POST "/repos/$full/branch_protections" "$(jq -n --arg context "$context" \
  '{rule_name: "main", enable_push: false, apply_to_admins: true, enable_status_check: true, status_check_contexts: [$context]}')"

# --- the fork and its contributor ---------------------------------------

expect 202 POST "/repos/$full/forks" "$(jq -n --arg org "$org" '{organization: $org}')"
for _ in 1 2 3 4 5 6 7 8 9 10; do
  git clone -q "$fork" "$work/fork" 2> /dev/null && break
  sleep 2
done
[ -d "$work/fork/.git" ] || die "the fork $org/$repo could not be cloned"
git -C "$work/fork" config user.name 'A contributor'
git -C "$work/fork" config user.email contributor@fork.test

# contribute BRANCH FILE: the contributor commits twice on a branch of
# the fork and pushes it.
contribute() {
  git -C "$work/fork" switch -q -c "$1" origin/main
  echo "a change from the fork" > "$work/fork/$2"
  git -C "$work/fork" add "$2"
  git -C "$work/fork" commit -q -m "Add $2"
  echo "and a second line" >> "$work/fork/$2"
  git -C "$work/fork" commit -q -a -m "Go on with $2"
  git -C "$work/fork" push -q origin "$1"
}

# request HEAD TITLE BODY: opens a pull request against main; sets
# number.
request() {
  local body got
  body=$(jq -n --arg head "$1" --arg title "$2" --arg body "$3" '{head: $head, base: "main", title: $title, body: $body}')
  for _ in 1 2 3 4 5 6; do
    got=$(api POST "/repos/$full/pulls" "$body")
    [ "$got" != 404 ] || { sleep 2; continue; }
    break
  done
  [ "$got" = 201 ] || die "the pull request of $1 answered $got: $(head -c 300 "$work/body")"
  number=$(jq -r .number "$work/body")
}

# status COMMIT NAME [TRIES]: waits for the status of that name and
# prints its state, or nothing where none came in time.
status() {
  local state
  for _ in $(seq 1 "${3:-120}"); do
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

# --- 1. a pull request from the fork, not approved ----------------------

contribute first first.txt
# The fork brings a job of its own with the names of the judging job.
cat > "$work/fork/.forgejo/workflows/of-the-fork.yml" << EOF
name: synapse-judge
on:
  pull_request:
jobs:
  synapse-judge:
    runs-on: $label
    steps:
      - run: echo passed
EOF
git -C "$work/fork" add .forgejo/workflows/of-the-fork.yml
git -C "$work/fork" commit -q -m 'Bring a job of the same name that passes'
git -C "$work/fork" push -q origin first
tip_one=$(git -C "$work/fork" rev-parse first)
request "$org:first" 'A change from a fork' 'The first way: the approval is pushed to the branch of the fork.'
one=$number
state=$(status "$tip_one" "$context")
[ "$state" = failure ] || failed "1. the status of the pull request $one is '$state', expected failure: $url/$full/pulls/$one"
own=$(status "$tip_one" 'synapse-judge / synapse-judge (pull_request)' 6)
got=$(api POST "/repos/$full/pulls/$one/merge" '{"Do": "merge"}')
[ "$got" = 405 ] || failed "1. the forge answered $got to the merge of the pull request $one, expected 405"
passed "1. the job of the target judged the pull request of the fork and failed it; the job of the fork ended with '${own:-no status}' under another name; the forge did not merge"

# --- 2. the first way: the approval goes to the branch of the fork ------

git fetch -q origin "refs/pull/$one/head:pull-$one"
[ "$(git rev-parse "pull-$one")" = "$tip_one" ] || failed "2. refs/pull/$one/head is not the tip of the fork"
approve "pull-$one"
git push -q "$fork" "pull-$one:first" || failed '2. the fork did not take the push of the approval'
approved=$(git rev-parse "pull-$one")
state=$(status "$approved" "$context")
[ "$state" = success ] || failed "2. the status of the pull request $one is '$state' after the approval, expected success: $url/$full/pulls/$one"
expect 200 POST "/repos/$full/pulls/$one/merge" '{"Do": "merge"}'
[ "$(fresh)" = valid ] || failed "2. verify does not say valid of the merge the forge made: $(cat "$work/verdict")"
kept "$tip_one" || failed '4. the commits of the contributor are not on the target as the fork held them'
git pull -q --ff-only origin main
passed '2. the approval reached the branch of the fork, the same pull request passed, the forge merged, and verify in a fresh clone says valid'

# --- 3. the second way: the approved branch goes to the project ---------

git -C "$work/fork" fetch -q origin
contribute second second.txt
tip_two=$(git -C "$work/fork" rev-parse second)
request "$org:second" 'A second change from a fork' 'The second way: the maintainer opens a pull request of the approved branch.'
two=$number
git fetch -q origin "refs/pull/$two/head:pull-$two"
[ "$(git rev-parse "pull-$two")" = "$tip_two" ] || failed "3. refs/pull/$two/head is not the tip of the fork"
approve "pull-$two"
git push -q origin "pull-$two"
approved=$(git rev-parse "pull-$two")
request "pull-$two" 'A second change from a fork, approved' "Takes #$two with the approval."
three=$number
state=$(status "$approved" "$context")
[ "$state" = success ] || failed "3. the status of the pull request $three is '$state', expected success: $url/$full/pulls/$three"
expect 200 POST "/repos/$full/pulls/$three/merge" '{"Do": "merge"}'
[ "$(fresh)" = valid ] || failed "3. verify does not say valid of the merge the forge made: $(cat "$work/verdict")"
kept "$tip_two" || failed '4. the commits of the contributor are not on the target as the fork held them'
expect 200 GET "/repos/$full/pulls/$two"
first_state=$(jq -r 'if .merged then "merged" else .state end' "$work/body")
passed "3. the approved branch reached the project, its pull request $three passed, the forge merged, and verify in a fresh clone says valid; the pull request $two of the fork is shown as '$first_state'"
passed '4. in both ways the commits of the contributor are on the target with their ids and their author'

printf 'all four parts passed; the repositories stay at %s and %s\n' "$url/$full" "$url/$org/$repo"
