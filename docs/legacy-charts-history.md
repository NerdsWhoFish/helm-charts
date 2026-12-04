# Legacy charts repository history

This repository preserves the issues, branch tips, and pull request conversations from `NerdsWhoFish/charts`. The snapshot files contain the original GitHub IDs, authors, timestamps, text and review anchors.

## Issues and comments

Use the destination links below after the original repository is deleted. Transferring the issues changed their comment anchor IDs. Append `#issuecomment-<new ID>` to the destination URL to link to a specific comment.

| Old issue | Destination | Old comment ID → new comment ID |
| --- | --- | --- |
| #1 | [#7](https://github.com/NerdsWhoFish/helm-charts/issues/7), closed as completed | `7387558155` → `7412533279`, `7388105618` → `7412533413`, `7388255520` → `7412533552`, `7388802761` → `7412533687`, `7389160333` → `7412533853` |
| #2 | [#8](https://github.com/NerdsWhoFish/helm-charts/issues/8) | `7409368187` → `7412541898` |
| #4 | [#9](https://github.com/NerdsWhoFish/helm-charts/issues/9) | `7403170403` → `7412542798` |
| #5 | [#10](https://github.com/NerdsWhoFish/helm-charts/issues/10) | `7403203862` → `7412544315` |
| #6 | [#11](https://github.com/NerdsWhoFish/helm-charts/issues/11) | `7403185317` → `7412545333` |
| #7 | [#12](https://github.com/NerdsWhoFish/helm-charts/issues/12) | `7403186528` → `7412546604` |
| #8 | [#13](https://github.com/NerdsWhoFish/helm-charts/issues/13) | `7403175319` → `7412547747`, `7403176627` → `7412547947` |
| #11 | [#14](https://github.com/NerdsWhoFish/helm-charts/issues/14) | |
| #12 | [#15](https://github.com/NerdsWhoFish/helm-charts/issues/15) | |
| #13 | [#16](https://github.com/NerdsWhoFish/helm-charts/issues/16) | |

## Branches and pull request history

The original `main` was `1a43a69dcce372ed6770b9294a9a259a884c3fdf`. It was the base for all three open pull requests.

| Original branch | Preserved branch | Exact tip |
| --- | --- | --- |
| `architect/refactor-dusk-retention` (old PR #3) | `legacy/charts/architect/refactor-dusk-retention` | `50ce1c4490b387dfa6144a34081d2cb34b01f5d6` |
| `docs/dusk-upgrade-rollback` | `legacy/charts/docs/dusk-upgrade-rollback` | `1a43a69dcce372ed6770b9294a9a259a884c3fdf` |
| `operations/dusk-restore-rollback` | `legacy/charts/operations/dusk-restore-rollback` | `3cc13fe03dbcea69209589fe240325e2b42a6824` |
| `scanner/fix-4` (old PR #9) | `legacy/charts/scanner/fix-4` | `4f866b273224d008d12cb7595a1fdf5d0010e4dd` |
| `scanner/fix-5` (old PR #10) | `legacy/charts/scanner/fix-5` | `10f8e53ea7e790f4717cfcc8599eb0734099f79b` |

| Original PR | Snapshot | Replacement | Conversation comments | Reviews | Inline review comments |
| --- | --- | --- | ---: | ---: | ---: |
| #3 | [JSON](legacy-charts/pr-3.json) | [#19](https://github.com/NerdsWhoFish/helm-charts/pull/19) | 0 | 1 | 1 |
| #9 | [JSON](legacy-charts/pr-9.json) | [#20](https://github.com/NerdsWhoFish/helm-charts/pull/20) | 4 | 1 | 0 |
| #10 | [JSON](legacy-charts/pr-10.json) | [#21](https://github.com/NerdsWhoFish/helm-charts/pull/21) | 1 | 1 | 1 |

The earlier revisions referenced in reviews of PRs #3 and #10 are in the preserved branch histories. PR #9's head-specific approval applies to the original commit.

Fetch the preserved branches and compare their tips against the old base to recover the original diffs.

```sh
git fetch origin 'refs/heads/legacy/charts/*:refs/remotes/origin/legacy/charts/*'
git diff 1a43a69dcce372ed6770b9294a9a259a884c3fdf origin/legacy/charts/scanner/fix-4
```
