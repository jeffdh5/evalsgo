# Upstream reference

- Repository: googleapis/python-aiplatform (`client.evals`, Agent Platform SDK)
- Reference commit: `95787e62a7b2480b561164dd162a5a6fa017eed7` (synced from `10e9927` via bbeab40a5: Harbor import source + import mode; 5f33314b8: get import operation by name + typed import result; 41d1c1610: session input sent as session_state, agentRunConfig keys camelCase; 0baa7b2d3: FINAL_RESPONSE_QUALITY defaults to final_response_quality_v2; b552013dc: HTTP 529 added to the eval retryable status codes, no Go code change; b9fe3278f: Harbor run config on inference configs + run service account; bcdfd1c46: Harbor defaults in create_evaluation_run (short agent model, empty model config, output = dest), service_account sent, metrics optional; 39cecd9c2: Harbor dataset as a create_evaluation_run data source, imported and awaited first; 4019ef60f: Harbor task + error fields on evaluation item results; 981e63eb7: Harbor rewards in the client-side EvaluationResult of get_evaluation_run, no Go code change (D80); dc2ec5ef8: predefined metrics default to their latest versions (D81, D82); bb3da8640: docstring-only refresh, no Go code change; 0e4099733: client-side evaluate() sends all custom EvalCase fields as other_data, no Go code change (D17), Score already sends Instance.Other for every metric kind; 8f44f6d65: client-side evaluate() sends interactions_data_source for registered metrics, no Go code change (D17, D39), Score already sends Instance.Interaction for every metric kind; fabbfb2b9: client-side evaluate() accepts interaction-only cases for LLM and step-based LLM metrics, no Go code change (D17, D39), Score never requires a response and already rejects an empty interaction before sending; 95787e62a: resolving an interaction with no agent skips the agent config fetch, no Go code change (D16, D17), Go never fetches interactions or agent configs)
- Ported slice: slice 1 (see INVENTORY.md for the exact list)
- Files read: `evals.py`, `types/evals.py`, `types/common.py`, `_evals_common.py`,
  `_evals_constant.py`, `_evals_utils.py`, `_evals_metric_loaders.py`,
  `_evals_metric_handlers.py`, `_transformers.py`, `tests/*`

The sync bot diffs from this commit. Wire-relevant reference functions are
named next to the Go code that mirrors them (search for the Python function
name, e.g. `t_metrics`, `_resolve_inference_configs`).
