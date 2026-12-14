# Sync notes: bcdfd1c46 (Support Harbor coding agents in create_evaluation_run)

## Change summary (language-neutral)
- Wire: the create-run request now carries a top-level `serviceAccount` string (previously only read from responses).
- Behavior (create run), for each inference config that sets a Harbor run config, on a copy of the config (the caller's config is unchanged and can be reused with another destination):
  - the coding agent's model is expanded to a full resource name with the client's project and the `global` location when it is `publishers/{p}/models/{m}`, `{google|anthropic}/{m}`, or a bare ID starting with `gemini-` / `claude-`; full (`projects/...`) and unrecognized names are sent unchanged; a short name with no client project is an error before sending;
  - a missing agent model config is sent as an empty object;
  - a missing Harbor output config is filled with the run's destination prefix;
  - the default prompt-template lookup (fetching the evaluation set and its first item) is skipped.
- Defaults: the metrics list is optional (an inference-only run, e.g. a coding agent on Harbor tasks); none means an empty list. The service still requires metrics for a BigQuery source.
- Docs: the service account is required when any inference config sets a Harbor run; the agent model config should set a thinking level if the model accepts one.

## What it means for Go
- `serviceAccount`: already sent by `WithServiceAccount` (D69). No code change; ledger note added (S19 resolved upstream).
- Optional metrics: `Runs.Create` already takes `metrics []Metric` that may be nil and sends `metrics: []`. Doc-only change.
- Harbor defaults: ported into `Runs.Create` (D71). Removed D69's pre-send `OutputURIPrefix` check, which the new default makes moot.
- Service-account pre-send check kept (D72), although the reference still does not check it.

## Files changed
- runs.go: `resolveHarbor`, `normalizeHarborAgentModel`; Harbor configs skip prompt-template lookup; `validateHarbor` only checks the service account; Create doc.
- run_types.go: doc comments on `InferenceConfig.HarborRun`, `HarborRunConfig.OutputURIPrefix`, `HarborCodingAgent.Model`, `HarborCodingAgent.ModelConfig`.
- options.go: `WithoutValidation` doc (no more output-folder check).
- wire_test.go: tests below; `TestRunsCreateHarborRequirements` case "no output folder" replaced (it now succeeds by default).
- DECISIONS.md, API.md, UPSTREAM.md, SYNC_NOTES.md.

## Tests added (oracle: TestCreateEvaluationRunHarbor in test_evals.py)
- TestRunsCreateHarborDefaults: dest used as output, empty model config, service account sent, nil metrics sends none, no evaluation-set fetch (only POST evaluationRuns), set values kept.
- TestRunsCreateHarborReusedConfigUsesNewDest: reuse with a second dest; caller config unchanged.
- TestRunsCreateHarborAgentModel: 5 expanded + 3 unchanged names (the reference's two parametrized tables).
- TestRunsCreateHarborAgentModelNoProject: short name without project errors before sending.

## New ledger entries
- D71 (Harbor defaults in Runs.Create, behavior, high), D72 (keep service-account pre-send check, behavior, med), S20; notes on D69 and S19.

## Skipped
- Async create mirror (D16: no AsyncEvals in Go); its test is covered by the sync tests.
- Replay test `test_create_eval_run_with_harbor_run_config` (needs a live autopush backend); its assertions are covered by the unit-level tests above.
- `managed-agent metrics or []`: Go already handles nil metrics.
