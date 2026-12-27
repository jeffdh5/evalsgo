change-type: feat

# Sync notes: c96a4e6e3 (docs: update discovery doc)

## Change summary (language-neutral)
- **Import mode, documented contract**: when an import overwrites an existing evaluation set, `evaluation_set.encryption_spec` must match that set's encryption spec (unset if it has none). Before, the doc said every field except `name` was ignored. The other fields are still ignored.
- `AiGeneratedLikelihood` enum: moved within the file, and its description now starts with "Output only." Values are unchanged.
- `DetectContentResponse.model_version`: quote style in the description only.
- Wire format, types and defaults: unchanged. The reference could already send `encryption_spec` on an import.

## What it means for Go
- **feature**: `Sets.ImportHarbor` now accepts `WithEncryptionKey`. Before, it rejected the option, so overwriting an encrypted set was only possible through `WithRaw`. The key is sent as `evaluationSet.encryption_spec.kms_key_name`, with or without `WithOverwrite`.
- The docs of `WithOverwrite`, `WithEncryptionKey` and `ImportHarbor` state the matching rule. Go does not check the match before sending; that is left to the server.
- No exported identifier was added, removed or changed. Calls that worked before send the same body.

## Files changed
- `options.go`, `sets.go`: the option and its docs.
- `wire_test.go`: new test cases.
- `DECISIONS.md`: D83, and an update line on D58.
- `API.md`, `INVENTORY.md`: the matching rule.
- `UPSTREAM.md`: reference commit is now c96a4e6e30a22feb40e15729342367e5f50d0614.
- `SYNC_NOTES.md`: this file.

## Tests added
- Two cases in `TestSetsImportHarborWire`: overwrite with a key, and a new set with a key. The upstream commit has no tests, so the expected bodies come from the enum doc and the reference's import request converter.

## New ledger entries
- D83 (needs-human): `WithEncryptionKey` on `Sets.ImportHarbor`.

## Skipped
- `AiGeneratedLikelihood` and `DetectContentResponse`: content detection is not part of the evals port.
- `WithEncryptionKey` on `Sets.Import`: it cannot overwrite, so this commit does not affect it. It still has no option for encrypting the new set.
- `BETA.md`: beta status did not change.
- The upstream diff had no instructions aimed at the agent.
