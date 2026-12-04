# Legacy charts repository history

The [original repository](https://github.com/NerdsWhoFish/charts) keeps the original pull requests, comments, reviews, and review comments. The Git branches and issues below are also recoverable from this repository.

## Issues and comments

GitHub redirects old issue URLs to the new numbers. Transferring the issues changed their comment anchor IDs. Append `#issuecomment-<new ID>` to the destination URL to link to a specific comment.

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
| `architect/refactor-dusk-retention` ([PR #3](https://github.com/NerdsWhoFish/charts/pull/3)) | `legacy/charts/architect/refactor-dusk-retention` | `50ce1c4490b387dfa6144a34081d2cb34b01f5d6` |
| `docs/dusk-upgrade-rollback` | `legacy/charts/docs/dusk-upgrade-rollback` | `1a43a69dcce372ed6770b9294a9a259a884c3fdf` |
| `operations/dusk-restore-rollback` | `legacy/charts/operations/dusk-restore-rollback` | `3cc13fe03dbcea69209589fe240325e2b42a6824` |
| `scanner/fix-4` ([PR #9](https://github.com/NerdsWhoFish/charts/pull/9)) | `legacy/charts/scanner/fix-4` | `4f866b273224d008d12cb7595a1fdf5d0010e4dd` |
| `scanner/fix-5` ([PR #10](https://github.com/NerdsWhoFish/charts/pull/10)) | `legacy/charts/scanner/fix-5` | `10f8e53ea7e790f4717cfcc8599eb0734099f79b` |

The original reviews of [PR #3](https://github.com/NerdsWhoFish/charts/pull/3#pullrequestreview-6187422791) and [PR #10](https://github.com/NerdsWhoFish/charts/pull/10#pullrequestreview-6187423997) reference earlier revisions. Both revisions are in the preserved branch histories. [PR #9's review](https://github.com/NerdsWhoFish/charts/pull/9#pullrequestreview-6187423215) and [head-specific approval](https://github.com/NerdsWhoFish/charts/pull/9#issuecomment-7412231710) apply to the original proposal.

Fetch the preserved branches and compare their tips against the old base to recover the original diffs.

```sh
git fetch origin 'refs/heads/legacy/charts/*:refs/remotes/origin/legacy/charts/*'
git diff 1a43a69dcce372ed6770b9294a9a259a884c3fdf origin/legacy/charts/scanner/fix-4
```

GitHub keeps the native history outside Git. The following API reads recover the original conversation and reviews. Change `9` to the original pull request number.

```sh
gh api --paginate 'repos/NerdsWhoFish/charts/issues/9/comments?per_page=100'
gh api --paginate 'repos/NerdsWhoFish/charts/pulls/9/reviews?per_page=100'
gh api --paginate 'repos/NerdsWhoFish/charts/pulls/9/comments?per_page=100'
```
