#!/usr/bin/env bash
# Marks a pull request as passed by the gate without running the gate's checks, so a human can merge it.
#
#   scripts/gate-override.sh PR
#
# It posts the status `gate: success` on the pull request's head commit with the gate token that
# scripts/setup.sh saved, then prints the merge command. It does not merge.
# Agents never run this script: it uses the gate token.
set -euo pipefail

PR="${1:-}"
case "$PR" in
  ''|*[!0-9]*) echo "usage: scripts/gate-override.sh PR" >&2; exit 2 ;;
esac

url=$(git remote get-url origin)
url="${url%.git}"; url="${url%/}"
case "$url" in
  git@github.com:*) SLUG="${url#git@github.com:}" ;;
  ssh://git@github.com/*) SLUG="${url#ssh://git@github.com/}" ;;
  https://github.com/*) SLUG="${url#https://github.com/}" ;;
  *) echo "origin is not a GitHub repository: $url" >&2; exit 1 ;;
esac

TOKEN_FILE="${AI_KIT_HOME:-$HOME/.ai-engineering-kit}/${SLUG/\//__}/secrets/gate-github-token"
[ -s "$TOKEN_FILE" ] || { echo "no gate token at $TOKEN_FILE; run scripts/setup.sh first" >&2; exit 1; }
GH_TOKEN=$(cat "$TOKEN_FILE")
export GH_TOKEN

read -r SHA STATE BASE < <(gh pr view "$PR" -R "$SLUG" --json headRefOid,state,baseRefName \
  -q '[.headRefOid, .state, .baseRefName] | join(" ")')
[ "$STATE" = OPEN ] || { echo "pull request #$PR is $STATE, not open" >&2; exit 1; }

echo "Pull request #$PR into $BASE: $(gh pr view "$PR" -R "$SLUG" --json title -q .title)"
echo "Head commit: $SHA"
read -r -p "Mark it as passed by the gate without running the checks? [y/N] " answer
case "$answer" in y|Y) ;; *) echo "Cancelled."; exit 1 ;; esac

gh api "repos/$SLUG/statuses/$SHA" -f state=success -f context=gate \
  -f description="manual override by $(git config user.name || whoami)" > /dev/null

echo "Done. Merge it with:"
echo "  gh pr merge $PR -R $SLUG --merge --match-head-commit $SHA"
