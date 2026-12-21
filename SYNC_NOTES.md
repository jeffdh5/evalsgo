change-type: chore

# Sync notes: 95787e62a (fix: Skip agent config fetch when an interaction has no agent)

## Change summary (language-neutral)
- Scope: one handwritten helper, `_resolve_interactions_to_eval_cases` in `_evals_common.py`. It turns cases that link to an interaction into full agent traces on the client. It runs when `evaluate()` prepares results for display, and when `create_evaluation_run` gets an `EvaluationDataset` whose cases link to interactions.
- Before: if the case named no agent (`gemini_agent_config` missing or empty), the helper still requested `agents/agent`, a placeholder name. Per the upstream comment, that only returns a 403. The failure was logged as a warning and ignored, so the trace already ended up with a bare `agent` config.
- Now: that request is skipped, and the trace gets the same bare `agent` config without the failed call or the warning. Cases that name an agent still fetch its config.
- Wire format, types and defaults: unchanged. The only wire difference is one fewer GET.

## What it means for Go
- No library code change. Go has no counterpart to this helper:
  - `evaluate()` and its display are not ported (D16, D17).
  - `Runs.Create` is ported, but not its `EvaluationDataset` input (D16), which is the only way it reaches this helper.
- The closest Go path is `Client.Score` with an `Instance.Interaction`. It sends the link and lets the backend load the trace, so it never fetches an interaction or an agent. With no `GeminiAgent` set, it leaves `gemini_agent_config` out of the request.
- Classification: none of the buckets apply to Go. No exported identifier, behavior or doc changed. Only a test was added.

## Files changed
- `wire_test.go`: one new test.
- `UPSTREAM.md`: reference commit → 95787e62a7b2480b561164dd162a5a6fa017eed7.
- `SYNC_NOTES.md`: this file.

## Tests added / updated
- `TestScoreInteractionWithoutAgentSendsOneRequest` is the Go equivalent of `test_resolves_interaction_without_agent_skips_agent_fetch` and `test_compute_metrics_runs_interaction_only_case`. It scores an interaction-only instance with a registered metric, and checks that exactly one request is sent and that it names no agent. It passes without any library change, so it guards existing behavior.

## New ledger entries
- None. D16 and D17 already cover it.

## Skipped
- The helper change itself: out of slice (D16, D17).
- The new upstream replay tests (`test_registered_metric_extra_column`, `test_registered_metric_interaction`, `test_llm_metric_interaction`): they run `evaluate()` against recorded live responses. The request shapes they rely on are already pinned by `TestScoreSendsOtherForEveryMetricKind`, `TestScoreRegisteredMetricSendsInteraction` and `TestScoreLLMMetricInteractionOnly`.
- `API.md` / `BETA.md`: unchanged, because the public surface didn't change.
- The upstream diff had no instructions aimed at the agent.
