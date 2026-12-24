change-type: chore

# Sync notes: 1c7263ac9 (fix: Sort Harbor summary metrics by name and use the item error for an empty candidate error)

## Change summary (language-neutral)
Scope: the client-side evaluation result that `get_evaluation_run` builds when evaluation items are included.

- **Order of the Harbor summary metrics**: now sorted by metric name, then by candidate. Before, they were grouped by candidate. They still come before the other metrics. Candidates are compared as `<candidate>/`, which matches the order of the other metrics (`agent-v2` comes before `agent`).
- **Error message of a metric result**: a candidate's own error is used only if it has a message. Otherwise the item error is used. Before, a candidate error with no message (for example `{"code": 4}`) hid the item error. This applies to all items, not only Harbor ones.
- Wire format, types and request defaults: unchanged.

## What it means for Go
- No library code change. Go does not build that evaluation result (D16, D36, D80), so it has neither the ordered metric list nor the merged error message.
- `Run.Results.SummaryMetrics` is a map in wire form, with no order.
- With `WithResultItems`, both errors stay reachable: `EvaluationItem.Error` and `CandidateResult.Error`. Callers who want one message can apply the new rule themselves.
- Classification: none of the buckets apply. No exported identifier, behavior or doc comment changed.

## Files changed
- `wire_test.go`: one new test.
- `DECISIONS.md`: a note on D80 with the new rules.
- `UPSTREAM.md`: reference commit is now 1c7263ac9cb549397e1772adcbe740f9c166792c.
- `SYNC_NOTES.md`: this file.

## Tests added
- `TestRunsGetHarborKeepsItemAndCandidateErrors`: uses the inputs of `test_get_evaluation_run_shows_item_error_message_without_candidate_message` (candidate error `{}` and `{"code": 4}`). It checks that `Runs.Get` keeps both errors. It passes without any library change, so it guards existing behavior; it does not test the fallback itself.

## New ledger entries
- None. D80 already covers this and is still marked needs-human.

## Skipped
- The sorting, the error fallback and the two upstream ordering tests: Go has no equivalent output (D80).
- `API.md` / `BETA.md`: the public surface did not change.
- The upstream diff had no instructions aimed at the agent.
