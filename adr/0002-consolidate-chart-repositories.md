# 2. Consolidate chart repositories

Date: 2026-12-04

## Status

Accepted.

## Context and Problem Statement

Fjord charts are published to the R2 Helm index from `NerdsWhoFish/helm-charts`.
Dusk charts are independently versioned and published to GHCR from `NerdsWhoFish/charts`.
Repository consolidation must preserve both existing download URLs, Git history, and future publication.

## Considered Options

1. Keep `helm-charts` and import Dusk chart source and OCI publishing
2. Keep `charts` and move the R2 publisher
3. Republish Dusk through the R2 Helm index and retire the OCI path

## Decision Outcome

Chosen: **option 1**.

Use `NerdsWhoFish/helm-charts` for both publication workflows and retire `NerdsWhoFish/charts` after migrating its Git refs, issues, and pull requests.
Dusk source lives under `dusk/` and retains its independent chart release cadence.
Keep the public OCI package at `ghcr.io/nerdswhofish/charts/dusk` and grant the surviving repository Actions Write access.
This is the Dusk-specific exception to the source ownership documented in [ADR 0001](0001-publish-chart-archives-through-a-shared-repository.md).

## Consequences

### Good

- Existing Fjord and Dusk consumers keep their chart references.
- The existing bucket credentials and Fjord publisher integrations stay with the repository that owns them.

### Bad

- Maintainers run separate Helm index and OCI publishing workflows from the same repository.
- The OCI package path retains the historical `charts` namespace.

### Rejected because

- Retaining `charts` would require moving the bucket credentials, app token target, and Fjord publisher callers.
- Retiring the OCI path would break consumers using published Dusk versions or digests.
