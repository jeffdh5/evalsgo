# Upstream reference

- Repository: googleapis/python-aiplatform (`client.evals`, Agent Platform SDK)
- Reference commit: `41d1c1610af537e1540e10a173e22f90a26c00e8` (synced from `10e9927` via bbeab40a5: Harbor import source + import mode; 5f33314b8: get import operation by name + typed import result; 41d1c1610: session input sent as session_state, agentRunConfig keys camelCase)
- Ported slice: slice 1 (see INVENTORY.md for the exact list)
- Files read: `evals.py`, `types/evals.py`, `types/common.py`, `_evals_common.py`,
  `_evals_constant.py`, `_evals_utils.py`, `_evals_metric_loaders.py`,
  `_evals_metric_handlers.py`, `_transformers.py`, `tests/*`

The sync bot diffs from this commit. Wire-relevant reference functions are
named next to the Go code that mirrors them (search for the Python function
name, e.g. `t_metrics`, `_resolve_inference_configs`).
