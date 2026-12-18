change-type: chore

# Sync notes: 0e4099733 (feat: Send all custom EvalCase fields to metrics in evaluate())

## Change summary (language-neutral)
- Scope: only the client-side `evaluate()` metric handlers (`_evals_metric_handlers.py`). These turn an `EvalCase` into an `EvaluationInstance`. No generated converter, type, enum or default changed.
- Behavior: every custom (extra, non-schema) `EvalCase` field now goes into `other_data.map_instance` under its own name, as JSON/text contents. Before, only fields named by an LLM metric's prompt template were sent. Extra fields named like a standard field (`prompt`, `response`, `reference`, `context`, `agent_data`) are not copied in as custom fields. `context` itself still goes under `context`, as before.
- Schema fields such as `conversation_history`, `user_scenario` and `system_instruction` are still sent only when a template references them.
- Missing values (NaN/None) are skipped for custom fields, `context` and template-referenced fields. Array-like values (numpy arrays, Series) are turned into lists first.
- JSON encoding of dict/list values now copes with values plain JSON can't encode: arrays become lists, datetimes become ISO-8601 strings, pydantic models become their JSON dump, and anything else becomes `str()` (e.g. Decimal → `"1.5"`).
- The custom-code-execution and registered-metric handlers now send `other_data` too. Before, they never did.
- Wire format: unchanged (same `other_data.map_instance` shape). It is just filled in more often.

## What it means for Go
- No library code change. Go does not port client-side `evaluate()` or `EvalCase` (D17, D16), so the code that changed has no Go counterpart.
- The closest Go path is `Client.Score(MetricInstance(Instance, Metric))`, and it already does what the commit adds:
  - `Instance.Other` is sent verbatim as `otherData.map_instance`, with no filtering against the prompt template.
  - `Instance.wire` doesn't look at the metric kind, so Registered and CodeExecution metrics have always got `otherData`. That is the gap the reference just closed.
- The numpy/datetime/Decimal/NaN encoding is pandas/Python-only (R25). `Instance.Other` is `map[string]string`, so the caller does the encoding.
- Classification: none of the buckets apply to Go. No exported identifier, behavior or doc changed. Only a test was added.

## Files changed
- `wire_test.go`: new test.
- `UPSTREAM.md`: reference commit → 0e40997339b56a4aef113ce6dc8572ecb8debab3.
- `SYNC_NOTES.md`: this file.

## Tests added / updated
- `TestScoreSendsOtherForEveryMetricKind` mirrors `test_custom_code_execution_metric_sends_custom_fields`, `test_registered_metric_sends_custom_fields` and `test_build_evaluation_instance_sends_custom_fields_without_template`. It checks that an `Other` field the template doesn't reference reaches the request for CodeExecution, Registered, LLM and Predefined metrics.

## New ledger entries
- None. D17 (evaluate() out of slice) and D39 (`Instance` with a caller-filled `Other` map) already cover it.

## Skipped
- The EvalCase → other_data assembly (`_build_other_data`), `_json_default` and the array/NaN handling in `_value_to_content_list`. All of these belong to the out-of-slice client-side `evaluate()` (D17) and to pandas/numpy input types (D16/R25).
- `API.md` / `BETA.md`: unchanged, because the public surface didn't change.
- The upstream diff had no instructions aimed at the agent.
