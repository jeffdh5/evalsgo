# beta surface

everything in evalsgo is beta: every call goes to the Agent Platform `v1beta1` API.

- **signal:** API version `v1beta1` on every endpoint (sets, items, runs, experiments, metrics, evaluateInstances)
- **what may break:** fields, metric versions and resource shapes can change or disappear with less notice than GA. a frozen copy of this SDK can start failing without any change on your side
- **extra-fresh (added upstream in the last month, most likely to change):** Harbor datasets and coding-agent runs (`ImportHarbor`, `FromHarborDataset`, `HarborRunConfig`), `WithServiceAccount`, latest-version metric resolution
- **radar notes:** upstream `batch_evaluate` and `evaluate_instances` look dormant (see `sync/radar/python-evals.md`). `Score` is built on evaluateInstances, so treat its legacy per-call inputs (`Pointwise`, `Pairwise`) as the most likely to go
