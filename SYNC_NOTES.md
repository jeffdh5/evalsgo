# Sync notes: b9fe3278f (from b552013dc)

## Change summary (language-neutral)
- Types: an inference config of an evaluation run gains an optional Harbor run config: a coding agent (agent name, the model it calls, and that model's generation settings, of which only the thinking level is supported; an empty config for models without a thinking level), VM settings (network settings: internet access flag defaulting to false, network, subnetwork), and a Cloud Storage output folder (documented as required).
- Types: an evaluation run gains a service account (the identity the run uses; Harbor tasks run as it). Documented as required when any inference config sets a Harbor run config.
- Wire format: request inference configs send `harborRunConfig`, with the nested value copied as given (nested keys snake_case); responses read `harborRunConfig` and the run's `serviceAccount`. The create-run request has no service account field in the reference.
- Behavior: when reading a run, unknown fields inside each inference config (including inside the Harbor config, and siblings such as a raw trajectory destination) are dropped instead of failing validation.
- Defaults: none changed.

## What it means for Go
- `InferenceConfig.HarborRun *HarborRunConfig` with `HarborCodingAgent`, `HarborModelConfig{ThinkingLevel}`, `HarborBatchJobConfig{Network}`, `NetworkSpec`; sent snake_case (D15), decoded camel or snake; unknown fields ignored by the decoder, kept in `Raw()` (D68, D70).
- `EvaluationRun.ServiceAccount` decoded from `serviceAccount`.
- New `WithServiceAccount(email)` for Runs.Create (top-level `serviceAccount`), since the documented requirement could not otherwise be met without WithRaw (D69, S19).
- Pre-send checks (R19): HarborRun needs `OutputURIPrefix` and WithServiceAccount; they run before experiment auto-creation; WithoutValidation skips them so WithRaw can supply the fields (doc of WithoutValidation updated).

## Files changed
- `run_types.go`: Harbor types, wire/decoding, `InferenceConfig.HarborRun`.
- `types.go`: `EvaluationRun.ServiceAccount`.
- `options.go`: `WithServiceAccount`, callConfig field, WithoutValidation doc.
- `runs.go`: `validateHarbor`, `serviceAccount` in the body, Create doc.
- `wire_test.go`, `example_test.go`: tests and examples.
- `DECISIONS.md` (D68–D70, S19, D49 note, needs-human list, totals), `API.md`, `INVENTORY.md`, `UPSTREAM.md`, `SYNC_NOTES.md`.

## Tests added
- `TestRunsGetHarborFields` (oracle: test_get_evaluation_run_parses_harbor_fields).
- `TestRunsGetHarborDropsUnknownFields` (oracle: test_get_evaluation_run_drops_raw_agent_trajectory_destination, test_get_evaluation_run_drops_unknown_harbor_run_config_fields).
- `TestRunsCreateHarborWire` (request shape from `_EvaluationRunInferenceConfig_to_vertex`; empty model config sent as `{}`).
- `TestRunsCreateHarborRequirements` (pre-send checks, no request sent; WithoutValidation + WithRaw path; service account without Harbor).
- Examples: `ExampleHarborRunConfig`, `ExampleHarborCodingAgent`, `ExampleHarborModelConfig`, `ExampleHarborBatchJobConfig`, `ExampleNetworkSpec`, `ExampleWithServiceAccount`.

## New ledger entries
- D68 (typed Harbor config, needs-human), D69 (WithServiceAccount + pre-send checks, needs-human), D70 (thinking-level-only model config, flattened output prefix). Surprise S19. Totals: 70 decisions, 19 surprises.

## Skipped
- The reference's `_from_response` workaround that strips extra fields inside inference-config dict values: Go's JSON decoding already ignores unknown fields, so nothing to port (pinned by test).
- Client-side validation of `agent_model` format/supported models and of the service account format: the docs say the server rejects and lists supported values; no documented client rule.
