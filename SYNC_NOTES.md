# Sync notes: 39cecd9c2 (Import a Harbor dataset in create_evaluation_run)

## Change summary (language-neutral)
- Types: the evaluation-run data source gains a third variant, a Harbor dataset (a Cloud Storage folder URI). It is client-side only: it is never sent to the service, and it must not be combined with the other two variants. The Harbor dataset type itself is unchanged (moved within the type module).
- Behavior (create run) when the data source is a Harbor dataset:
  - the folder URI must be non-empty, else an error before any request;
  - Harbor inference configs are validated (agent-model expansion etc.) before any request;
  - the SDK imports the dataset into a new evaluation set whose display name is the last folder segment (trailing slashes ignored) and whose encryption spec is the run's;
  - it polls the import operation every 5 s, for at most 30 minutes;
  - a failed operation, or one that finishes without an evaluation set, is an error and no run is created;
  - partially failed items are logged as a warning and the run proceeds;
  - the run is created on the imported set (`dataSource.evaluation_set`).
- Wire: import body `{"evaluationSet":{"display_name":<folder>[,"encryption_spec":{"kms_key_name":…}]},"harborDataset":{"gcs_uri":<uri>}}`; then `GET <operation name>` until done; then the usual create-run request. Per-call HTTP options are forwarded to the import and polls, but per-call body extras are not.
- Defaults: poll interval 5 s; import timeout 30 min.

## What it means for Go
- New `DataSource` variant `FromHarborDataset(gcsURI)` + accessor `HarborDataset()` (D73); exclusivity is type-level.
- `Runs.Create` imports, waits and swaps the data source after all argument checks, before experiment auto-creation and prompt-template lookup (D74); 30-min cap on the wait (D75); partial failures via `slog.Warn` (D76); WithRaw hooks not applied to the import (D77; no per-call HTTP options in Go, D44).

## Files changed
- run_types.go: `DataSource.harbor`, `FromHarborDataset`, `DataSource.HarborDataset`, doc + error text.
- runs.go: Harbor branch in `Create` (inference loop split into resolve / import / prompt-template lookup), `importHarborDataset`, `harborFolderName`, `failedItemCount`, `harborImportTimeout`; Create doc.
- export_test.go (new, test-only): `SetPollInterval`, `SetHarborImportTimeout`.
- fake_test.go: one-shot response `queue` per "METHOD path".
- wire_test.go, example_test.go: tests below.
- DECISIONS.md, API.md, INVENTORY.md, UPSTREAM.md, SYNC_NOTES.md.

## Tests added (oracle: TestCreateEvaluationRunFromHarborDataset in test_evals.py)
- TestRunsCreateHarborDatasetImportsIntoSetNamedAfterFolder (with/without trailing slash)
- TestRunsCreateHarborDatasetEncryption
- TestRunsCreateHarborDatasetWaitsAndRunsOnImportedSet
- TestRunsCreateHarborDatasetPollsUntilDone
- TestRunsCreateHarborDatasetImportFails (failed op; done without set)
- TestRunsCreateHarborDatasetLogsFailedItems
- TestRunsCreateHarborDatasetRejectsBeforeImport (empty URI; missing service account)
- TestRunsCreateHarborDatasetNoProject
- TestRunsCreateHarborDatasetDoesNotSendRawToImport
- TestRunsCreateHarborDatasetImportTimeout (Go-side pin of the 30-min cap)
- TestRunsCreateHarborDatasetCreatesExperimentAfterImport
- ExampleFromHarborDataset, ExampleDataSource_HarborDataset

## New ledger entries
- D73 (public-api, med, needs-human), D74 (behavior, high), D75 (behavior, med), D76 (behavior, low, needs-human), D77 (behavior, high), S21; notes on D19 and D50 (example list).

## Skipped
- `rejects_harbor_dataset_with_another_source`: unrepresentable in Go (one variant per DataSource).
- `forwards_http_options_to_import` / `without_http_options_sends_none`: Go has no per-call HTTP options (D44); client-level options apply to every request.
- Async mirror tests (D16: no AsyncEvals in Go).
- Replay test `test_create_eval_run_with_harbor_dataset` (needs a live backend); covered by the unit tests above.
- Info-level "Imported Harbor dataset" log (D76).
