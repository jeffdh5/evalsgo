change-type: chore

# Sync notes: fabbfb2b9 (fix: Accept interactions_data_source for LLM metrics in evaluate())

## Change summary (language-neutral)
- Scope: only the LLM metric handlers of client-side `evaluate()` (`LLMMetricHandler`, `StepBasedLLMMetricHandler` in `_evals_metric_handlers.py`). No generated converter, type, enum, wire field or default changed.
- Behavior: before sending, these handlers fail a case with "Response content missing for candidate N" if it has no response content. They now skip that error when the case names an interaction (`interactions_data_source.interaction` is non-empty). For step-based LLM metrics, `agent_data` already skipped it, and an interaction now does too.
- An `interactions_data_source` with an empty `interaction` doesn't count. The case still fails with "Response content missing", and nothing is sent.
- Wire format: unchanged. An interaction-only case is sent with `interactionsDataSource` and no `agent_eval_data`.

## What it means for Go
- No library code change. Go doesn't port client-side `evaluate()` or `EvalCase` (D17), so the changed handlers have no Go counterpart.
- The closest Go path is `Client.Score(MetricInstance(Instance, LLM(...)))`. It already behaves the way the commit makes the reference behave:
  - Go has never required `Instance.Response` for any metric kind, so an instance with only an `Interaction` is accepted and sent as `interactionsDataSource` with no `agent_eval_data`.
  - An `InteractionSource` with an empty `Interaction` is already rejected before sending (D39: `interaction` is required by the docs). The error names the interaction field rather than "response missing", and that wording difference already existed.
- Go has no separate step-based LLM metric constructor, so the step-based half of the change has nothing to port beyond what the tests below cover.
- Classification: none of the buckets apply to Go. No exported identifier, behavior or doc changed. Only tests were added.

## Files changed
- `wire_test.go`: two new tests.
- `UPSTREAM.md`: reference commit → fabbfb2b9ecd87cd878d6ffc4432b382c30f61d5.
- `SYNC_NOTES.md`: this file.

## Tests added / updated
- `TestScoreLLMMetricInteractionOnly` mirrors `test_llm_metric_accepts_interaction_only_case` and `test_handler_accepts_interaction_only_case`. It sends an LLM metric with an instance that has only an interaction, and checks that the request goes out with `interactionsDataSource` and no `agent_eval_data`.
- `TestScoreLLMMetricEmptyInteractionRejected` mirrors `test_llm_metric_rejects_empty_interactions_data_source`. It checks that an empty interaction source gets a validation error and that no request is sent.

## New ledger entries
- None. D17 (evaluate() out of slice) and D39 (interaction required, checked before sending) already cover it.

## Skipped
- The handler changes themselves (the response-missing check in `evaluate()`): they belong to the out-of-slice client-side `evaluate()` (D17).
- `API.md` / `BETA.md`: unchanged, because the public surface didn't change.
- The upstream diff had no instructions aimed at the agent.
