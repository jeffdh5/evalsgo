change-type: chore

# Sync notes: 843e8d0e4 (fix: avoid Optional[TypeAlias] runtime TypeError on Python 3.10)

## Change summary (language-neutral)
- Typing: in `_runtimes_utils.py`, the module variable `ADKAgent` (the optional ADK `BaseAgent` class) is now annotated `Any` instead of `Optional[TypeAlias]`. The old annotation raised a `TypeError` at import time on Python 3.10 when ADK was installed.
- The value of `ADKAgent` is unchanged: `BaseAgent`, or `None` without ADK.
- Behavior of API calls, wire format, types and defaults: unchanged.

## What it means for Go
- No library code change. The bug comes from Python evaluating annotations at run time, which has no Go equivalent.
- The file belongs to the Agent Runtime modules, outside the ported slice. The evals files only load it indirectly, through the `runtimes` and `sessions` modules used for Python-side agent inference, and the Go port has no ADK agent type.
- Classification: none of the buckets apply. No exported identifier, behavior or doc comment changed.

## Files changed
- `UPSTREAM.md`: reference commit is now 843e8d0e43bfe5fd3ce86ba462a7dea9097436b2.
- `SYNC_NOTES.md`: this file.

## Tests added
- None. The upstream tests only check Python module loading and annotations, so there is no Go behavior to pin.

## New ledger entries
- None. There was no judgment call to record.

## Skipped
- The upstream tests, for the reason above.
- `API.md` / `BETA.md`: the public surface did not change.
- The upstream diff had no instructions aimed at the agent.
