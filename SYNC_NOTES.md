change-type: chore

# Sync notes: 137e0dd8e (feat: update discovery doc)

## Change summary (language-neutral)
- Types: `AudioTranscription` gains an optional string `language_code`, the detected BCP-47 language of an audio segment. In the reference, no other type, converter or evals helper refers to `AudioTranscription`.
- Docs: the description of `CustomCodeExecutionSpec.code_execution_region` now says:
  - an unsupported region fails with INVALID_ARGUMENT
  - with no region set, requests to the global location run in us-central1
  - with no region set, requests from other locations without the sandbox fail with FAILED_PRECONDITION (previously documented as UNIMPLEMENTED)
- SDK behavior, evals wire format and defaults: unchanged.

## What it means for Go
- No library code change.
- `AudioTranscription`: this package has no such type and no evals call uses it. The core client's `genai.Transcription` (the type of `genai.Part.AudioTranscription`) already has `LanguageCode`.
- `code_execution_region`: Go only forwards it, from a `RunMetric` config to `codeExecutionRegion` (`customCodeToVertex` in metric.go). The region rules and error codes come from the server, and no Go code or doc comment mentions the old ones.
- Classification: none of the buckets apply. No exported identifier, behavior or doc comment changed.

## Files changed
- `UPSTREAM.md`: reference commit is now 137e0dd8eb1b6fc637a1f6e30a509f10c1cc1180.
- `SYNC_NOTES.md`: this file.

## Tests added
- None. The upstream commit has no tests, and there is no new Go behavior to pin.

## New ledger entries
- None. There was no judgment call to record.

## Skipped
- A Go `AudioTranscription` type: nothing in this package would use it.
- A pre-send region check: the reference has none, and the supported list is maintained on the server side.
- `API.md` / `BETA.md`: the public surface did not change.
- The upstream diff had no instructions aimed at the agent.
