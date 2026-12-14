# Sync notes: 5f33314b8 (from bbeab40a5)

## Change summary (language-neutral)
- New operation: fetch the state of an evaluation-set import by its operation resource name. Wire: `GET {operationName}` with the name used verbatim as the path, no body, no query. Only supported on the Agent Platform (Vertex) backend.
- The import operation result is now typed: when the import succeeds, the operation's `response` carries `{"@type": "...ImportEvaluationSetResponse", "evaluationSet": "<full resource name of the created/overwritten set>"}`. While running (or on failure) there is no `response`.
- New per-call config for the new operation: only HTTP option overrides. No new defaults, no new client-side checks.
- Reference tests (oracle): the request is a GET whose path equals the operation name; a done operation exposes the imported set name; a running operation (`{"name": ...}` only) is not done and has no response.

## What it means for Go
- Polling an import was already possible through the handle (`Operation.Poll`/`Wait`, D8/D54). What is new is resuming from a stored name, so it is ported as `Sets.GetImportOperation(ctx, name, opts...)`, returning the same handle (D61).
- Typed result: `Operation.ImportedSet() (string, bool)`; `Response` stays a raw map (D62, revisits D8 non-breakingly).
- Name sent verbatim; empty rejected before sending (D63).
- Vertex-only error: no change; the Go client already refuses non-Vertex backends at construction.
- Per-call http_options: not exposed (D44 unchanged). Async mirror: skipped (D16).

## Files changed
- `sets.go`: `Sets.GetImportOperation`.
- `plumbing.go`: `Operation.ImportedSet`; `Response` doc comment updated.
- `options.go`: op name `Sets.GetImportOperation` (accepts WithRaw/WithoutValidation via allOps).
- `fake_test.go`: canned import-done operation now uses the reference response shape (`@type` + `evaluationSet`) instead of the old guessed `{"name": ...}`.
- `example_test.go`: `ExampleOperation_Wait` uses ImportedSet; new `ExampleSets_GetImportOperation`, `ExampleOperation_ImportedSet`.
- `wire_test.go`: `TestSetsImportWire` asserts via ImportedSet; new `TestSetsGetImportOperationWire`.
- `DECISIONS.md`, `API.md`, `INVENTORY.md`, `UPSTREAM.md`.

## Tests added
- `TestSetsGetImportOperationWire` (oracle: test_get_import_evaluation_set_operation_gets_operation_name / _returns_imported_set / _returns_running_operation): GET on the verbatim name with empty body; done op → ImportedSet; running op → not done, no response, ok=false; empty name and foreign option fail before sending; delete op → ok=false.
- `ExampleSets_GetImportOperation`, `ExampleOperation_ImportedSet`.

## New ledger entries
- D61 (needs-human), D62 (needs-human), D63; surprise S16. Note appended to D8; D50 example count updated to 164.

## Skipped
- Async variant (D16: Go callers use goroutines).
- `config.http_options` (D44).
- Replay tests (live autopush Harbor import; no recorded responses available to the port). Their assertions are covered by the unit-test oracle above.
