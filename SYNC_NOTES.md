# Sync notes: 4019ef60f (Harbor task and error fields on evaluation item results)

## Change summary (language-neutral)
- Types: the evaluation item result gains an output-only Harbor task (dataset name in `org/name` form, task name, Cloud Storage folder URI), set for results of runs over Harbor-task items. The Harbor task type itself is unchanged (moved within the type module).
- Types: a per-metric candidate result gains an output-only error (google.rpc.Status: code, message, details), set instead of the score when evaluating that candidate for the metric failed.
- Types: a candidate response gains an output-only error (google.rpc.Status), set when the model or agent failed to produce a response.
- Wire: read-only. The fields arrive in the result payload that "get evaluation item" reads from Cloud Storage (`harborTask{dataset,task,gcsUri}`, `candidateResults[].error`, `request.candidateResponses[].error`). Nothing new is sent.
- Behavior / defaults: none changed.

## What it means for Go
- `ItemResultPayload.HarborTask *HarborTask` and new type `HarborTask{Dataset, Task, GCSURI}` (D78: typed because the GCS payload has no Raw() fallback; revises D49 for this field only).
- `CandidateResult.Error *Status`, `CandidateResponse.Error *Status` (D79, same shape as `EvaluationItem.Error`).
- Decoding accepts camel and snake keys (D47); no request code changes.

## Files changed
- types.go: two `Error *Status` fields, `ItemResultPayload.HarborTask`, `HarborTask` type + `UnmarshalJSON`.
- wire_test.go, example_test.go: tests below.
- DECISIONS.md (D78, D79, D49 note, needs-human list, total), API.md, INVENTORY.md, UPSTREAM.md, SYNC_NOTES.md.

## Tests added (oracle: TestGetEvaluationItem in test_evals.py)
- TestItemsGetHarborResult (reads_harbor_result_from_gcs; camelCase and snake_case payloads)
- TestItemsGetHarborErrors (reads_harbor_errors_from_gcs; error on candidate result and on request candidate response, score stays nil)
- ExampleHarborTask

## New ledger entries
- D78 (public-api, med, needs-human), D79 (public-api, high).

## Skipped
- `EvaluationItem.harbor_task` (HARBOR_TASK items; older reference field, not in this diff) stays Raw-only per D49; noted in D78.
- Export-list reordering in the reference type module: no Go meaning.
