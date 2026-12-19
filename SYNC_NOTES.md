change-type: chore

# Sync notes: 8f44f6d65 (fix: Send interactions_data_source for registered metrics in evaluate())

## Change summary (language-neutral)
- Scope: only the registered-metric handler of client-side `evaluate()` (`RegisteredMetricHandler` in `_evals_metric_handlers.py`). No generated converter, type, enum or default changed.
- Behavior: if an `EvalCase` has `interactions_data_source`, the handler now copies it into the `EvaluationInstance` it sends. Before this commit, the handler dropped it.
- When `interactions_data_source` is set, `agent_data` is not sent, even if the eval case has `intermediate_events` / `agent_info` that would otherwise produce it. The backend builds agent data from the interaction itself.
- Validation: a case with no response content no longer fails with "Response content missing" when it has `interactions_data_source`. Before, only `agent_data` exempted it.
- Wire format: unchanged. `interactions_data_source` was already a field of `EvaluationInstance`, and registered metrics now fill it in.

## What it means for Go
- No library code change. Go does not port client-side `evaluate()` or `EvalCase` (D17), so the code that changed has no Go counterpart.
- The closest Go path is `Client.Score(MetricInstance(Instance, Registered(...)))`. It already does what the commit adds:
  - `Instance.wire` doesn't depend on the metric kind. `Instance.Interaction` has always been sent as `interactionsDataSource` for Registered metrics.
  - Go has never required `Response` before sending a request, so an instance that carries only an interaction is accepted.
  - Go never builds agent data from other fields. The caller sets `AgentData` explicitly. If the caller sets both `AgentData` and `Interaction`, Go rejects the call before sending (D39, following the documented exclusivity). The reference instead drops the agent data it built itself. That difference already existed and is unchanged here, so there is no new decision.
- Classification: none of the buckets apply to Go. No exported identifier, behavior or doc changed. Only a test was added.

## Files changed
- `wire_test.go`: new test.
- `UPSTREAM.md`: reference commit → 8f44f6d6531e4c469bdb278c6cad665c52c7425c.
- `SYNC_NOTES.md`: this file.

## Tests added / updated
- `TestScoreRegisteredMetricSendsInteraction` mirrors `test_registered_metric_sends_interactions_data_source`. It sends a Registered metric with an instance that has a prompt and an interaction but no response. It checks that the request goes out through `metricSources`, with `interactionsDataSource` and no `agent_eval_data`.

## New ledger entries
- None. D17 (evaluate() out of slice) and D39 (Interaction vs AgentData exclusivity, checked before sending) already cover it.

## Skipped
- The `RegisteredMetricHandler` changes themselves: the response-missing check and how agent_data is derived from `intermediate_events` / `agent_info`. They belong to the out-of-slice client-side `evaluate()` (D17).
- `API.md` / `BETA.md`: unchanged, because the public surface didn't change.
- The upstream diff had no instructions aimed at the agent.
