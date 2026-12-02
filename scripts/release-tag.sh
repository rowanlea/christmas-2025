#!/usr/bin/env bash
# Prints the tag to release for the checked-out commit, or nothing to skip.
# A pushed v1.2.3 tag releases as itself. A push to main releases as the next
# patch after the highest v1.2.3 tag, unless the commit already has one: then
# that tag's own run publishes it.
# Usage: scripts/release-tag.sh <github.ref>
set -euo pipefail

ref=${1:?usage: scripts/release-tag.sh <github.ref>}
semver='^v[0-9]+\.[0-9]+\.[0-9]+$'

case $ref in
  refs/tags/*)
    tag=${ref#refs/tags/}
    if [[ $tag =~ $semver ]]; then echo "$tag"; fi
    exit 0
    ;;
  refs/heads/main) ;;
  *) exit 0 ;;
esac

if git tag --points-at HEAD | grep -qE "$semver"; then
  exit 0
fi

latest=$(git tag -l 'v*' | grep -E "$semver" | sort -V | tail -n 1 || true)
if [ -z "$latest" ]; then
  echo v0.1.0
  exit 0
fi
IFS=. read -r major minor patch <<<"${latest#v}"
echo "v$major.$minor.$((patch + 1))"
