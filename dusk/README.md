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

Use the following sequence for a standalone backup or a pre-upgrade snapshot.

1. Record the release name, namespace, Helm revision, exact OCI chart reference
   and chart version from the deployed release. Export the release's supplied
   values with `helm get values RELEASE --namespace NAMESPACE --revision REVISION --output yaml`
   and keep them in protected storage. Record the image repository and tag
   from the running Deployment, since `image.tag` can override the chart's
   `appVersion`. Record the PVC mounted as the Deployment's `data` volume
   and the Secret references used by Dusk.
2. Take Dusk out of service. If a GitOps controller manages the installation,
   pause reconciliation and any image automation that could restart Dusk or
   change the chart or image. Scale the Deployment to zero and wait until all
   its pods have terminated so the SQLite writer has stopped.
3. Take a snapshot of the recorded PVC using the cluster's storage system.
   Wait for the storage system to report that the snapshot is ready to restore.
   Record the snapshot identifier with the release information. Back up the
   Dusk Secret separately and protect the original encryption key.

For a standalone backup, scale back to one replica once the snapshot is ready
and resume any paused reconciliation. For a standalone restore, restore the
snapshot to a PVC in the release namespace. Recreate the referenced Secrets
with the original values, including the encryption key. Install the recorded
chart and image with the saved values and set `persistence.existingClaim` to
the restored PVC. Some storage classes bind only when the pod is scheduled.

### Verify a restore

Keep normal traffic off the instance while validating it. Check that the new
pod's `data` volume references the restored PVC and that its Dusk container
mounts the volume at the configured data directory. Confirm the claim is bound,
the Deployment rollout succeeds, and the pod passes `/healthz` and `/readyz`.
Fetch a known catalog entity and verify its expected contents from the backup.

For releases configured like the [Dusk Flux release][dusk-flux], the in-cluster
Alloy OpenTelemetry collector forwards pod logs through Vector to OpenSearch
using the [local telemetry pipeline][local-telemetry].
Use the approved backend views for the cluster and verify the signals enabled
for the release.

1. Record the restored pod's namespace and name, and the UTC time its Dusk
   container started. In OpenSearch Discover, use the `logs-otel-*` data view
   and a window from that start time through the verification. Filter on
   `resource.attributes.k8s.namespace.name` and
   `resource.attributes.k8s.pod.name`. Find at least one fresh record from the
   restored Dusk container. If the pod has sidecars, also filter
   `resource.attributes.k8s.container.name` to `dusk`.
2. If traces are collected for the release, make a read-only catalog request
   through the normal instrumented path and find a fresh Dusk span for that
   request in Jaeger in the restore window. When the same request produces a
   correlated log, look up the OpenSearch record's `traceId` in Jaeger and
   verify that the trace belongs to the request.
3. If metrics are collected for the release, check Prometheus for fresh samples
   associated with the restored pod. For the Flux release's container metrics,
   run an instant query for `timestamp(container_memory_working_set_bytes{namespace="NAMESPACE",pod="POD",container="dusk"})`
   with the restored pod's namespace and name. Confirm the returned sample
   timestamp (Unix seconds) falls in the restore window.

Record the pod identity, verification window, and which of logs, traces, and
metrics were verified. Record any signals that were disabled. Resolve missing
data for enabled signals before returning the instance to service.

[dusk-flux]: https://github.com/NerdsWhoFish/flux/blob/main/clusters/talos-home/apps/dusk/hr.yaml
[local-telemetry]: https://github.com/NerdsWhoFish/flux/tree/main/clusters/talos-home/apps/local-telemetry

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

Before upgrading, complete all three steps in [Backup and restore](#backup-and-restore).
Keep Dusk stopped through snapshot completion. Inspect the intended chart with
`helm show chart CHART --version TARGET_CHART_VERSION`. Confirm its `appVersion`
or the intended image override, then deploy the exact chart version with the
required release values. For GitOps-managed releases, update the declared chart
and image before resuming reconciliation. Keep the pre-upgrade snapshot, chart
version, image reference, and saved values together for rollback.

To roll back after the upgraded Dusk has started, take it out of service and
repeat the shutdown and termination wait before restoring the pre-upgrade
snapshot to a separate PVC in the release namespace. The previous Helm revision
can reference the original claim, which the newer Dusk may have modified.

Before switching claims, set `original_claim` to the PVC named in the upgraded
Deployment's `data` volume. Check the current release manifest with
`helm get manifest RELEASE --namespace NAMESPACE`. If it includes that PVC,
set the keep annotation on the live claim and read it back.
Setting `persistence.existingClaim` removes
the chart-managed PVC from the target manifest. Helm can then delete the claim
unless the live annotation is set, and a `Delete` reclaim policy can destroy
the volume and any writes made since the snapshot.

```zsh
kubectl --namespace "$namespace" annotate pvc "$original_claim" \
  helm.sh/resource-policy=keep --overwrite
kubectl --namespace "$namespace" get pvc "$original_claim" \
  -o 'jsonpath={.metadata.annotations.helm\.sh/resource-policy}{"\n"}'
```

Proceed only after the readback prints `keep` for the chart-managed claim.
Keep GitOps reconciliation paused through this check.

Redeploy the prior chart and image using the saved values and set
`persistence.existingClaim` to the restored claim. For a release operated
directly with Helm, use the recorded names and versions in this command.

```zsh
helm upgrade "$release" "$chart" --namespace "$namespace" \
  --version "$previous_chart_version" --reset-values \
  --values "$saved_values" \
  --set-string "image.repository=$previous_image_repository" \
  --set-string "image.tag=$previous_image_tag" \
  --set persistence.enabled=true \
  --set-string "persistence.existingClaim=$restored_claim"
```

For GitOps-managed releases, put the previous chart version, saved values, exact
image and restored claim in the HelmRelease's declared configuration. Keep
image automation paused until it can preserve the chosen image, and reconcile
only after the desired configuration points to the restored claim.

Complete [Verify a restore](#verify-a-restore) before returning normal traffic.
