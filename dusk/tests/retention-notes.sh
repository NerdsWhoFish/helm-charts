#!/usr/bin/env bash
set -euo pipefail

chart_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
cp -R "$chart_dir" "$scratch/dusk"

# helm template does not print NOTES.txt. Render the original notes into a
# ConfigMap in the temporary chart so the check needs no Kubernetes cluster.
mv "$scratch/dusk/templates/NOTES.txt" "$scratch/dusk/retention-notes.txt"
cat > "$scratch/dusk/templates/retention-notes.yaml" <<'TEMPLATE'
apiVersion: v1
kind: ConfigMap
metadata:
  name: retention-notes-test
data:
  notes: |-
    {{- tpl (.Files.Get "retention-notes.txt") . | nindent 4 }}
TEMPLATE

render() {
  helm template dusk "$scratch/dusk" "$@"
}

require_text() {
  if ! grep -Fq -- "$1" <<< "$2"; then
    printf 'Expected render to contain: %s\n' "$1" >&2
    exit 1
  fi
}

reject_text() {
  if grep -Fq -- "$1" <<< "$2"; then
    printf 'Expected render to omit: %s\n' "$1" >&2
    exit 1
  fi
}

retained="$(render)"
require_text 'helm.sh/resource-policy: keep' "$retained"
require_text 'Helm retains this claim on uninstall.' "$retained"
reject_text 'Helm deletes' "$retained"

deleted="$(render --set persistence.retain=false)"
require_text 'kind: PersistentVolumeClaim' "$deleted"
reject_text 'helm.sh/resource-policy: keep' "$deleted"
require_text 'Helm deletes this claim on uninstall.' "$deleted"

annotated="$(render --set persistence.retain=false --set-string 'persistence.annotations.helm\.sh/resource-policy=keep')"
require_text 'kind: PersistentVolumeClaim' "$annotated"
require_text 'helm.sh/resource-policy: keep' "$annotated"
require_text 'Helm retains this claim on uninstall.' "$annotated"
reject_text 'Helm deletes' "$annotated"

existing="$(render --set persistence.existingClaim=restored-dusk)"
require_text 'claimName: restored-dusk' "$existing"
reject_text 'kind: PersistentVolumeClaim' "$existing"
reject_text 'Helm retains' "$existing"
reject_text 'Helm deletes' "$existing"
