#!/usr/bin/env bash
# Builds the release zips into dist/ and checks each binary's version stamp.
# Usage: scripts/build-release.sh <tag>, where <tag> looks like v1.2.3.
set -euo pipefail

TAG=${1:?usage: scripts/build-release.sh <tag>}
if [[ ! $TAG =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
  echo "tag $TAG must look like v1.2.3" >&2
  exit 1
fi
# Windows file properties hold four numbers: major.minor.patch.build.
NUMERIC="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.${BASH_REMATCH[3]}.0"
WINRES=github.com/tc-hib/go-winres@v0.3.3

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
rm -rf dist
mkdir -p dist

# The .syso resource only links into windows/amd64 builds; *.syso is git-ignored
# so the stamped commit is not marked dirty.
go run "$WINRES" simply \
  --arch amd64 \
  --out cmd/hth/rsrc \
  --manifest cli \
  --product-name "Hack the Halls (hth)" \
  --file-description "Hack the Halls challenge harness" \
  --product-version "$NUMERIC" \
  --file-version "$NUMERIC" \
  --original-filename hth.exe \
  --copyright "Codurance"
trap 'rm -f cmd/hth/rsrc_windows_*.syso' EXIT

# Each target is GOOS/GOARCH=zip name, named for the machine it runs on.
for target in darwin/arm64=macos-apple-silicon darwin/amd64=macos-intel linux/amd64=linux-x64 linux/arm64=linux-arm64 windows/amd64=windows-x64; do
  name=${target#*=}
  target=${target%=*}
  os=${target%/*}
  arch=${target#*/}
  exe=hth
  if [ "$os" = windows ]; then exe=hth.exe; fi
  stage=$(mktemp -d)
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$TAG" -o "$stage/$exe" ./cmd/hth

  stamp=$(go version -m "$stage/$exe")
  # -trimpath leaves -ldflags out of the build info, so the tag is checked by
  # running the linux/amd64 binary at the end instead.
  for want in "vcs.revision=" "vcs.modified=false"; do
    if ! grep -qF -- "$want" <<<"$stamp"; then
      echo "$os/$arch binary is missing $want in its build info" >&2
      exit 1
    fi
  done
  if [ "$os" = windows ] && ! strings -el "$stage/$exe" | grep -qxF "$NUMERIC"; then
    echo "hth.exe has no file version $NUMERIC" >&2
    exit 1
  fi

  cp -r examples stubs README.md .agents "$stage/"
  cp release/AGENTS.md "$stage/AGENTS.md"
  # The session skill lives in .agents/skills (Codex and Copilot). Claude Code
  # reads .claude/skills, so the zip carries a copy there too.
  mkdir -p "$stage/.claude"
  cp -r .agents/skills "$stage/.claude/skills"
  mkdir "$stage/docs"
  cp docs/spec.md "$stage/docs/spec.md"
  rm -rf "$stage/stubs/csharp/bin" "$stage/stubs/csharp/obj" "$stage/stubs/stubs_test.go"
  (cd "$stage" && zip -qr "$root/dist/hth-$name.zip" .)
done

if [ "$(go env GOOS)/$(go env GOARCH)" = linux/amd64 ]; then
  check=$(mktemp -d)
  unzip -q dist/hth-linux-x64.zip hth -d "$check"
  line=$("$check/hth" --version)
  echo "$line"
  case $line in
    "hth $TAG (commit "*) ;;
    *) echo "unexpected --version output: $line" >&2; exit 1 ;;
  esac
fi
ls -l dist
