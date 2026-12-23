#!/usr/bin/env bash
# Checks the artifacts of `goreleaser release --snapshot`: the binary and the
# Docker image must start and report the version and commit they were built from.
set -euo pipefail

version="v$(jq -r .version dist/metadata.json)"
commit="$(jq -r .commit dist/metadata.json)"
image="$(jq -r '[.[] | select(.type == "Docker Image")][0].name' dist/artifacts.json)"
binary="$(jq -r '[.[] | select(.type == "Binary" and .extra.ID == "cuc-cgo")][0].path' dist/artifacts.json)"

check() {
  local output
  output="$("$@" version 2>&1)" # cuc prints its version on stderr
  echo "$output"
  grep -qF "$version" <<<"$output" || { echo "FAIL: $1 does not report version $version"; exit 1; }
  grep -qF "$commit" <<<"$output" || { echo "FAIL: $1 does not report commit $commit"; exit 1; }
}

check "$binary"
check docker run --rm "$image"
