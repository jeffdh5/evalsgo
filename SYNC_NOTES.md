# Sync notes: bbeab40a5 (from 10e9927)

## Change summary (language-neutral)
- Import of evaluation sets gains a fourth source kind: a Harbor dataset, given as a Cloud Storage folder. The import creates one HARBOR_TASK item per task in the dataset's manifest.
- Wire: the import request body may carry `harborDataset: {"gcs_uri": "<folder>"}` and `importMode: "<mode>"` (top-level keys camelCase, nested values snake_case as before).
- New enum, import mode: UNSPECIFIED (default; create a new set) | OVERWRITE (replace the items of an existing set). With a mode set, the set in the request is identified only by its full resource name; its other fields are ignored. OVERWRITE is documented as Harbor-only, into a set that was itself imported from Harbor.
- The output Cloud Storage destination is no longer always required: required for every source except Harbor, and must NOT be set with Harbor.
- Client-side checks before sending: exactly one of the four sources; destination forbidden with Harbor; destination required otherwise.
- No change to the response type (still a long-running operation), the URL or other defaults.

## What it means for Go
- New method `Sets.ImportHarbor(ctx, gcsURI, opts...)` (no destination param, so "dest with Harbor" is unrepresentable); `Sets.Import` signature unchanged (dest stays required there). D57.
- New option `WithOverwrite(setName)`, accepted only by ImportHarbor (Harbor-only is enforced by the existing per-call option check); sends `importMode:"OVERWRITE"` + `evaluationSet:{"name":...}`; rejects empty name and combination with WithDisplayName/WithMetadata. D58, D59.
- Shared post-WithRaw body check now mirrors the reference validator (4 sources, destination rules); WithoutValidation still opts out.
- Empty Harbor URI rejected before sending. D60.

## Files changed
- sets.go: `validateImportBody` (shared), `importedSet` helper, `Sets.ImportHarbor`; Import uses the shared check.
- options.go: op name `Sets.ImportHarbor`, `overwrite` config, `WithOverwrite`; WithDisplayName/WithMetadata accept ImportHarbor.
- types.go: ItemHarborTask doc comment points to ImportHarbor.
- wire_test.go, example_test.go: tests below.
- API.md, INVENTORY.md, DECISIONS.md, UPSTREAM.md (now bbeab40a5), SYNC_NOTES.md.

## Tests added
- `TestSetsImportHarborWire` (oracle: the 5 new TestImportEvaluationSet cases + async ones): Harbor body without gcsDestination; OVERWRITE body with target name; rejects dest-with-Harbor (via WithRaw), Harbor plus another source, missing dest without Harbor, empty URI, empty overwrite name, overwrite + display name, WithOverwrite on Sets.Import; asserts no request was sent for any invalid call.
- `ExampleSets_ImportHarbor`, `ExampleWithOverwrite` (R18).

## New ledger entries
- D57 (needs-human), D58 (needs-human), D59, D60; surprise S15.

## Skipped
- Async surface changes: no async mirror in Go (D16).
- Replay tests' autopush base-URL override: test-infra only.
- `ImportMode` enum type not exported (only one non-default value; folded into WithOverwrite, D58).
