# Upstream reference

- Repository: googleapis/python-aiplatform (`client.evals`, Agent Platform SDK)
- Reference commit: `10e9927db164dfffe1922c2d96ec05eae0df8023`
- Ported slice: slice 1 (see INVENTORY.md for the exact list)
- Files read: `evals.py`, `types/evals.py`, `types/common.py`, `_evals_common.py`,
  `_evals_constant.py`, `_evals_utils.py`, `_evals_metric_loaders.py`,
  `_evals_metric_handlers.py`, `_transformers.py`, `tests/*`

The sync bot diffs from this commit. Wire-relevant reference functions are
named next to the Go code that mirrors them (search for the Python function
name, e.g. `t_metrics`, `_resolve_inference_configs`).
