#!/usr/bin/env bash
# Generates <out>/<api>/models.go from ../docs/apis/<api>.json.gz. Run it with `mise run generate`.
set -euo pipefail
out=$1
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for api in core shield logging storage partner; do
  gzip -dc "$here/../../../docs/apis/$api.json.gz" | jq -f "$here/normalize.jq" >"$tmp/$api.json"
  mkdir -p "$out/$api"
  oapi-codegen -config "$here/oapi-codegen.yaml" -package "$api" -o "$out/$api/models.go" "$tmp/$api.json"
done
