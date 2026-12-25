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

Scale the Deployment to zero, wait for its pod to terminate, and take a consistent PVC snapshot with the cluster's storage system.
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

The examples use release `dusk` in namespace `dusk`. Substitute your release and namespace.

### Upgrade

1. Use `helm history dusk --namespace dusk` to record the running release revision and chart version. Inspect the running Deployment to record its Dusk image repository and tag. The chart defaults the tag to `appVersion` unless the release sets `image.tag`.
2. Save the running release's user-supplied values and record the PVC mounted by the Deployment's `data` volume. Keep the values with the backup and preserve the referenced Secret separately as described in [Backup and restore](#backup-and-restore).

   ```sh
   helm get values dusk --namespace dusk --output yaml > dusk-pre-upgrade-values.yaml
   ```

3. Take Dusk out of service, scale its Deployment to zero, and wait for all its pods to terminate so the SQLite writer has stopped. Snapshot the recorded PVC with your storage system. Wait for the snapshot to be ready for restore and record its identifier alongside the chart and image versions.
4. Inspect the target chart with `helm show chart oci://ghcr.io/nerdswhofish/charts/dusk --version "$TARGET_CHART_VERSION"`. Use `helm upgrade` with that chart version and the intended values, including one replica. If your values override `image.tag`, set it to the intended upgrade tag.
5. Confirm the upgraded pod is ready and a known catalog entity is readable before returning Dusk to service.

### Roll back to a restored PVC

1. Keep Dusk out of service. Scale the current Deployment to zero and wait for all its pods to terminate before restoring the matching pre-upgrade snapshot as a new PVC in the release namespace. Make sure the Secret referenced by the saved values supplies the original encryption key.
2. Redeploy the same release using the saved chart version, release values, and Dusk image tag. Set `PREVIOUS_CHART_VERSION` and `PREVIOUS_IMAGE_TAG` to the recorded versions and `RESTORED_PVC` to the new claim name. A Helm rollback would reapply the old claim reference, which can point the old image at data already opened by the newer image.

   ```sh
   helm upgrade dusk oci://ghcr.io/nerdswhofish/charts/dusk \
     --namespace dusk \
     --version "$PREVIOUS_CHART_VERSION" \
     --reset-values --values dusk-pre-upgrade-values.yaml \
     --set-string image.tag="$PREVIOUS_IMAGE_TAG" \
     --set-string persistence.existingClaim="$RESTORED_PVC" \
     --wait
   ```

3. Inspect the new pod to confirm its `data` volume references the restored PVC and mounts it at the configured Dusk data directory. Check that the Deployment rollout succeeded and the pod is ready, then verify that a known catalog entity from the snapshot is readable before returning Dusk to service.
