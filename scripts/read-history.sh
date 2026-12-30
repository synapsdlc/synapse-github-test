#!/usr/bin/env bash
# Reads the whole history for what must not be public, before the
# line is published (docs/publication.md, section 4). It is run by
# hand and is no part of `make check`; the tree of a change is read
# by a test of the check with the same forms,
# scripts/internal-hints.txt.
#
#   scripts/read-history.sh [<rev>...]
#
# Without a rev it reads every ref. It prints each line that a commit
# added, to a file or to its message, and that has one of the forms,
# with the commit before it; then every address of an author, a
# committer or a trailer. The exit status is 1 where a line was
# found, and 0 where none was: the addresses are for a person to
# read.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
forms=$(mktemp)
trap 'rm -f "$forms"' EXIT
grep -v -e '^#' -e '^$' "$here/internal-hints.txt" > "$forms"

revs=("$@")
[ ${#revs[@]} -gt 0 ] || revs=(--all)

found=0
# The lines that the commits added, each after the id of its commit.
if git -C "$here" log --no-color --format='commit %H%n%B' -p --no-ext-diff --no-textconv "${revs[@]}" |
  awk '/^commit [0-9a-f]+$/ { id = $2; next }
       /^\+\+\+ / || /^--- / || /^-/ || /^@@/ || /^diff / || /^index / { next }
       { sub(/^[+ ]/, ""); print id ": " $0 }' |
  grep -E -f "$forms" | sort -u; then
  found=1
fi

printf '\naddresses of the history:\n'
{
  git -C "$here" log --format='%ae%n%ce' "${revs[@]}"
  git -C "$here" log --format='%B' "${revs[@]}" | grep -o -E '<[^<> ]+@[^<> ]+>' | tr -d '<>' || true
} | sort | uniq -c | sort -rn

exit "$found"
