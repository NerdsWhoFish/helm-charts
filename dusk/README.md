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

### Verify telemetry delivery after restore

Confirm with the cluster's observability operator that the restored release's logs are collected by the approved in-cluster OpenTelemetry Collector and delivered to OpenSearch.
Identify the enabled signals, the backend views, and the workload identity fields used by that collection path before starting the check.

1. Record the restore start time in UTC and the restored pod's namespace, name, and UID.
   After Dusk is ready, perform a safe operation that is known to emit a log and record when it ran.
2. In OpenSearch, filter by namespace and pod name, and by pod UID where available.
   Use the log's event timestamp to limit results to the restore window, then find a fresh record from the operation you performed.
   Allow for the collector's normal delivery delay before investigating a missing record.
3. If the release collects traces, find a fresh span in Jaeger for the restored workload within the same window.
   When both signals are collected and the log carries a trace ID, use that ID to open the matching trace and confirm that it contains the expected Dusk span.
4. If the release collects metrics, use Prometheus to confirm a fresh sample in the same window.
   Select the restored workload using the namespace and pod labels available on the series and check the sample timestamp.

Record which signals were verified, which were disabled, and any enabled signals whose delivery could not be verified.
Confirm delivery for logs and any other enabled signals before proceeding with the upgrade.

## Upgrade and rollback

Inspect `helm show chart oci://ghcr.io/nerdswhofish/charts/dusk` to see which exact image tag `appVersion` targets.
Take a PVC snapshot, then use `helm upgrade` with the same required values.

Rollback requires both the previous Helm revision and the matching pre-upgrade PVC snapshot.
Do not point an older Dusk image at a volume already opened by a newer one because Dusk provides no backward-migration contract.
