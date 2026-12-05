#!/usr/bin/env bash
set -euo pipefail

chart_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cp -R "$chart_dir" "$tmp/dusk"

# Helm 3 omits NOTES.txt from template output. Include the actual notes in a
# ConfigMap in this temporary copy so one cluster-free render exposes both.
cat > "$tmp/dusk/templates/retention-test-notes.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: retention-test-notes
data:
  notes: |
    {{- include (print $.Template.BasePath "/NOTES.txt") . | nindent 4 }}
YAML

assert_render() {
  local description=$1
  local expression=$2
  if ! yq -e "$expression" > /dev/null; then
    printf '%s\n' "$description" >&2
    exit 1
  fi
}

retained=$(helm template dusk "$tmp/dusk")
assert_render 'The default Dusk PVC must have the keep policy.' \
  'select(.kind == "PersistentVolumeClaim" and .metadata.name == "dusk-data") | .metadata.annotations."helm.sh/resource-policy" == "keep"' <<< "$retained"
grep -Fq 'Helm keeps this PVC on uninstall.' <<< "$retained"
grep -Fq 'persistence.existingClaim=dusk-data' <<< "$retained"

deleted=$(helm template dusk "$tmp/dusk" --set persistence.retain=false)
assert_render 'The Dusk PVC must omit the keep policy when retention is disabled.' \
  'select(.kind == "PersistentVolumeClaim" and .metadata.name == "dusk-data") | .metadata.annotations."helm.sh/resource-policy" == null' <<< "$deleted"
grep -Fq 'Helm deletes this PVC on uninstall.' <<< "$deleted"

restored=$(helm template dusk "$tmp/dusk" --set-string persistence.existingClaim=dusk-restored-data)
if grep -q '^kind: PersistentVolumeClaim$' <<< "$restored"; then
  echo 'Dusk restore must reuse the supplied claim without creating a PVC.' >&2
  exit 1
fi
assert_render 'The Dusk Deployment must use dusk-restored-data for its data volume.' \
  'select(.kind == "Deployment") | .spec.template.spec.volumes[] | select(.name == "data") | .persistentVolumeClaim.claimName == "dusk-restored-data"' <<< "$restored"
grep -Fq 'Data lives on PVC dusk-restored-data,' <<< "$restored"
grep -Fq 'Helm leaves this existing PVC in place on uninstall.' <<< "$restored"
