#!/usr/bin/env bash
set -euo pipefail

repository=https://charts.nerdswhofish.com
helm repo add nerdswhofish "$repository" --force-update
helm repo update nerdswhofish

curl --fail --silent --show-error --retry 3 \
  "$repository/index.yaml" --output "$RUNNER_TEMP/downloaded-index.yaml"
if ! cmp -s dist/index.yaml "$RUNNER_TEMP/downloaded-index.yaml"; then
  echo "::error::Public Helm index differs from the published index." >&2
  exit 1
fi

for package in dist/*.tgz; do
  test -f "$package" || continue
  curl --fail --silent --show-error --retry 3 \
    "$repository/$(basename "$package")" --output "$RUNNER_TEMP/downloaded-chart.tgz"
  cmp "$package" "$RUNNER_TEMP/downloaded-chart.tgz"
done
