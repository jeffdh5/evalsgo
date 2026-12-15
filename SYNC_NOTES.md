# Sync notes: 981e63eb7 (Harbor rewards in the results of "get evaluation run")

## Change summary (language-neutral)
- Behavior (client-side only): when a run is fetched with its result items, the SDK-built evaluation result now presents Harbor runs:
  - Summary: the per-candidate `<candidate>/harbor` (Harbor's dataset metric object) and `<candidate>/harbor_failed_items` keys become `harbor_result` aggregates, listed first (by candidate), before the other metrics (by name). One `mean` key → one `harbor_result` entry; several keys → one `harbor_result/<key>` entry each, sorted. Mean = Harbor's value; failed count = the failed-items number; stdev = population standard deviation of per-task rewards over items that are Harbor tasks, with 0 for a task with no reward for that candidate. No dataset metric → only the failed count.
  - Per case: on items that are Harbor tasks (task on the item or on its result), metric `harbor` / `harbor/<reward>` is shown as `harbor_result` / `harbor_result/<reward>`; non-Harbor items keep their names.
  - Per case: a candidate result's own error message now wins over the item-level error message.
- Wire format, types, defaults: unchanged. Nothing new is sent or received.

## What it means for Go
- No code change. Go does not build the client-side evaluation result (D16, D36): `Runs.Get(WithResultItems())` returns the run's `SummaryMetrics` in wire form and the raw result items. Every input the reference uses is already reachable: Harbor summary keys in `Run.Results.SummaryMetrics`, `harbor/<reward>` scores in `ResultItems[].Result.CandidateResults`, `HarborTask` (D78), candidate and item errors (D79).
- Judgment call recorded as D80 (needs-human): whether to add a typed Harbor summary helper instead.

## Files changed
- wire_test.go: one test.
- DECISIONS.md: D80 (+ section R), S22, note on D36, needs-human list, totals.
- UPSTREAM.md: reference commit → 981e63eb7.
- SYNC_NOTES.md: this file.

## Tests added
- TestRunsGetHarborSummaryMetricsStayWireForm: Harbor dataset metric object, failed-item count and a regular metric decode unchanged into `SummaryMetrics` (inputs of test_get_evaluation_run_shows_each_harbor_reward_name / ..._harbor_mean_as_harbor_result_metric).

## New ledger entries
- D80 (public-api, med, needs-human); surprise S22.

## Skipped
- All derived output of the reference tests (`harbor_result*` names, stdev values, summary ordering, error precedence, the replay test with its new conftest GCS fixture): they assert the client-side evaluation result Go does not build (D16/D36/D80).
