change-type: chore

# Sync notes: bcefa4f2d (fix: Fix the standard deviation of Harbor rewards in get_evaluation_run)

## Change summary (language-neutral)
Scope: the client-side evaluation result that `get_evaluation_run` builds when evaluation items are included. Only `stdev_score` of the Harbor metrics (`harbor_result`, `harbor_result/<key>`) changes. `mean_score` and the failed-task count do not.

- **One reward name, built-in metric type** (`mean`, `max`, `min`, `sum`): the stdev uses each task's reward. Before, only `mean` did this; the other types looked for a reward named `max`, `min` or `sum`, found none, and used 0 for every task.
- **Any other key**: it has a stdev only if it is a reward name. Before, a custom metric key such as `pass@1` got a stdev computed from zeros.
- **Items with no result** (for example an unreadable result file): now counted as tasks with no reward (0). Before, they were ignored.
- **More tasks without a reward than the failed-task count**: no stdev, because the rewards the SDK has are not the ones Harbor used.
- New internal constant: the set of built-in Harbor metric types.
- Wire format, types and request defaults: unchanged.

## What it means for Go
- No library code change. Go does not build that evaluation result or compute any Harbor stdev (D16, D36, D80). The bug never existed in Go.
- Go callers can compute the value from `Run.Results.SummaryMetrics` and, with `WithResultItems`, `Run.ResultItems`. Items with no readable result stay in that list, so the new rule can be applied.
- Classification: none of the buckets apply. No exported identifier, behavior or doc comment changed.

## Files changed
- `wire_test.go`: one new test.
- `DECISIONS.md`: notes on D80 and S22, which described the old stdev rule.
- `UPSTREAM.md`: reference commit is now bcefa4f2d3abc7db7830a63fb389d8277484c4ba.
- `SYNC_NOTES.md`: this file.

## Tests added
- `TestRunsGetHarborKeepsUnreadResultItems`: uses the inputs of `test_get_evaluation_run_uses_zero_reward_of_unread_harbor_result` (an empty result and a missing result file). It checks that `Runs.Get` succeeds and keeps the unread item. It passes without any library change, so it guards existing behavior; it does not test a stdev.

## New ledger entries
- None. D80 already covers this. It is still marked needs-human, and if a reviewer chooses to port the aggregates, S22 has the current rule.

## Skipped
- The stdev logic, the metric-type constant and the upstream tests that assert `stdev_score`: Go has no equivalent output (D80).
- `API.md` / `BETA.md`: the public surface did not change.
- The upstream diff had no instructions aimed at the agent.
