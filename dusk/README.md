# Dusk chart

This chart runs one Dusk process against one persistent volume.
It deliberately does not scale horizontally because SQLite and the local action journal have one writer.

## Install

Create the namespace and a Secret containing the encryption key and one agent access mode.

```zsh
kubectl create namespace dusk
kubectl --namespace dusk create secret generic dusk-secrets \
  --from-literal=DUSK_ENCRYPTION_KEY="$DUSK_ENCRYPTION_KEY" \
  --from-literal=DUSK_MCP_TOKEN="$DUSK_MCP_TOKEN"
```

Install from GHCR with the private URL and Secret named explicitly.

```zsh
helm install dusk oci://ghcr.io/nerdswhofish/charts/dusk \
  --namespace dusk \
  --set dusk.privateHost=https://dusk.example.com \
  --set dusk.existingSecret=dusk-secrets
```

Enable and configure the Ingress for the cluster, or leave it off and supply a Service route another way.
Set `dusk.publicHost` when GitHub reaches `/webhooks` through a different public hostname.

## Persistent data

The generated PVC is retained when the Helm release is uninstalled because it contains credentials, action receipts, and installed plugins that Git cannot rebuild.
Delete the PVC explicitly only when resetting Dusk is intentional.

Set `persistence.existingClaim` to restore or adopt a PVC.
The Deployment uses `Recreate`, so two versions never mount the single-writer volume at once.

## Backup and restore

Scale the Deployment to zero and take a consistent PVC snapshot with the cluster's storage system.
Back up the Secret separately because the PVC is useless without the encryption key and the key should not live in the archive it unlocks.

Restore the snapshot as a PVC, recreate the Secret with the same values, set `persistence.existingClaim`, and install the same chart and image versions that made the backup.
Verify health, readiness, and a known catalog entity before upgrading.

## Upgrade and rollback

Before upgrading, record the installed chart version from `helm history` and save the release's supplied values.
The commands below assume the release and namespace are both named `dusk`.

```bash
helm history dusk --namespace dusk
helm get values dusk --namespace dusk --output yaml > dusk-before-upgrade.yaml
```

Keep the values file with the backup and take a consistent pre-upgrade snapshot using the backup procedure above.
Use `helm show chart oci://ghcr.io/nerdswhofish/charts/dusk --version <target-chart-version>` to check the target `appVersion` before upgrading.
Pin the target chart version in `helm upgrade` and supply the required values.

### Roll back to a restored claim

1. Scale the Dusk Deployment to zero and wait for its pod to terminate.
   Restore the matching pre-upgrade snapshot into a separate PVC in the release namespace.
   Make sure the Secret referenced by the saved values contains the original encryption key.
2. Before switching claims, back up the current volume if it contains data you need to keep.
   Helm can delete the current chart-managed PVC when switching to an existing claim if that PVC was installed with `persistence.retain=false`.
3. Set `previous_chart_version` to the chart version recorded before upgrading and `restored_claim` to the restored PVC's name.
   Deploy the previous chart with the saved values and the restored claim in one operation.

   ```bash
   helm upgrade dusk oci://ghcr.io/nerdswhofish/charts/dusk \
     --namespace dusk \
     --version "${previous_chart_version:?set the previous chart version}" \
     --values dusk-before-upgrade.yaml \
     --set-string "persistence.existingClaim=${restored_claim:?set the restored PVC name}" \
     --wait
   ```

   A plain `helm rollback` reapplies the old claim reference and can start the previous Dusk image against a volume already opened by the newer version.
4. Check that the Deployment's `data` volume references the restored PVC and that the pod is ready.
   Confirm that a known catalog entity is present before returning Dusk to service.
