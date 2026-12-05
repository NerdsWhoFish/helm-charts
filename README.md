# Nerds Who Fish Helm charts

This repository publishes Fjord to the public Helm index at [charts.nerdswhofish.com](https://charts.nerdswhofish.com) and Dusk to GitHub Container Registry (GHCR).

```sh
helm repo add nerdswhofish https://charts.nerdswhofish.com
helm repo update
helm search repo nerdswhofish
helm show chart oci://ghcr.io/nerdswhofish/charts/dusk
```

| Chart | Source and installation |
| --- | --- |
| Fjord | [NerdsWhoFish/fjord](https://github.com/NerdsWhoFish/fjord/tree/main/charts/fjord) |
| Dusk | [Dusk chart guide](dusk/README.md) |

## Publish an application-owned chart to R2

Register its name and source repository in `publishers.json`.
Its `Chart.yaml` must include that repository's HTTPS URL in `sources`.

The application release packages its chart, then calls this action:

```yaml
- run: helm package charts/fjord --destination artifacts
- uses: NerdsWhoFish/helm-charts/publish@main # Pin a reviewed commit in production.
  with:
    package: artifacts/fjord-1.0.0.tgz
    app-id: ${{ secrets.HELM_APP_ID }}
    app-private-key: ${{ secrets.HELM_APP_PRIVATE_KEY }}
```

The GitHub App must be installed on this repository with Contents write access.
The action mints a short-lived token restricted to this repository and revokes it at job completion.
Store the private key only in trusted source repositories.
The key's installation permissions can be broader than the minted token; publisher repositories are a trust boundary, not isolated chart tenants.

Packages are committed under `packages/<name>/`.
Reusing a version with different contents fails.
Repackaging identical contents preserves the original archive.
Concurrent publishers retry against the newest Git head.

## Publish the Dusk chart to GHCR

Dispatch the `Release Dusk chart` workflow from `main`.
Select the chart version bump and optionally supply the Dusk image version.
Chart versions are independent of image versions.
The workflow validates the chart and commits and tags the version together before publishing to `oci://ghcr.io/nerdswhofish/charts/dusk`.

The workflow uses its `GITHUB_TOKEN`.
The public `charts/dusk` package must grant this repository Write under **Manage Actions access**.
If publication fails after the Git refs are created, rerun the failed jobs in that workflow run.
The publish job uses the existing tag and checks the contents before accepting an already-published version.

## R2 setup

Configure these repository values:

| Kind | Name | Purpose |
| --- | --- | --- |
| Secret | `R2_ACCESS_KEY_ID` | Bucket-scoped Object Read & Write credential |
| Secret | `R2_SECRET_ACCESS_KEY` | Matching S3 secret |
| Variable | `R2_ENDPOINT` | `https://<account-id>.r2.cloudflarestorage.com` |
| Variable | `R2_BUCKET` | Public chart bucket name |

Connect `charts.nerdswhofish.com` to the bucket.
Keep `/index.yaml` uncached; archives are immutable and may be cached for a year.
R2 credentials belong only in this repository, never in application repositories.

`Sync charts to R2` runs after package changes or manually.
It validates archives, checks existing object hashes, uploads missing packages, then replaces the index.
It never deletes released packages.
Job logs contain operation status and package counts.
A failed sync can be rerun; an upload failure leaves the previous index available.
Run the manual workflow after rotating credentials or repairing access.

### Recover from a public verification failure

Check the failed step in the workflow run. A failure in **Publish archives, then index**
points to the R2 checks or uploads. If that step succeeded and **Verify public
repository** failed, the index upload already completed. Refresh Helm's cache and
list the versions available to clients.

```sh
helm repo add nerdswhofish https://charts.nerdswhofish.com --force-update
helm repo update nerdswhofish
helm search repo nerdswhofish/fjord --versions
```

To check a specific archive, compare the public download with the package committed
in the Git revision used by the sync run. Run the following from a checkout of that revision.

```sh
git show HEAD:packages/fjord/fjord-1.1.2.tgz > expected-fjord.tgz
curl --fail --silent --show-error \
  https://charts.nerdswhofish.com/fjord-1.1.2.tgz --output public-fjord.tgz
cmp expected-fjord.tgz public-fjord.tgz
```

Check the public endpoint and the cache rules for `/index.yaml` if discovery is
stale. After correcting the cause, dispatch **Sync charts to R2** from `main`
and confirm that **Verify public repository** succeeds.

If a released chart is faulty, consumers can use `helm rollback` to return an
existing release to a known-good revision, or pin a known-good chart version with
`--version` when installing. Publish the correction as a new chart version and
keep the existing archives immutable.

## Validate locally

Requires Go 1.27.3 and Helm 3.19.0 or later.

```sh
GOWORK=off go test -race ./...
GOWORK=off go run ./cmd/charts --base "$(git rev-parse origin/main)" --output dist
helm repo index dist --url https://charts.nerdswhofish.com
```

`dist` must be empty before generating it.
Use the accepted main commit as the base so unchanged released packages keep their original sources when a publisher changes.
CI also checks package immutability against the previous commit and runs `helm lint --strict`.

## License

The Dusk chart is under [Apache 2.0](dusk/LICENSE).
The repository tooling is under the [MIT License](LICENSE).
