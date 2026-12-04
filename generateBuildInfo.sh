#!/usr/bin/env bash
set -euo pipefail

ref="${1:?Usage: $0 <git-ref> <commit-hash>}"
commit="${2:?Usage: $0 <git-ref> <commit-hash>}"

version="${ref##*/}"   # refs/tags/vTest1 -> vTest1

jq -n \
  --arg version "$version" \
  --arg commitHash "$commit" \
  --arg buildTime "$(date -u +%FT%TZ)" \
  '{$version, $commitHash, $buildTime}' > buildinfo.json