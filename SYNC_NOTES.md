change-type: chore

# Sync notes: a023d7343 (fix: Fix Pydantic 2.12 deprecation warning from Metric.validate_name)

## Change summary (language-neutral)
- The reference's `Metric` type registered its name validator in a form that Pydantic 2.12 deprecates, so importing the types emitted a warning. The validator is now registered through a small private method that calls the same public `validate_name`.
- The rule is unchanged: a metric name cannot be empty and is lower-cased.
- Behavior (apart from the warning), wire format, types and defaults: unchanged.

## What it means for Go
- No library code change. Go has no Pydantic, so the warning never existed here.
- Go already applies the rule (D23): `LLM`, `CodeExecution` and `Registered` lower-case the name, and an empty name is an error before anything is sent.
- Classification: none of the buckets apply. No exported identifier, behavior or doc comment changed.

## Files changed
- `wire_test.go`: one new test.
- `UPSTREAM.md`: reference commit is now a023d73430c9940a6ec6a41fb59c6cbd340c1495.
- `SYNC_NOTES.md`: this file.

## Tests added
- `TestMetricNameValidation`: mirrors `test_metric_name_validation_lowercase` and `test_metric_subclass_name_validation` for the three constructors above. It passes without any library change, so it guards existing behavior.

## New ledger entries
- None. D23 already covers it.

## Skipped
- `test_metric_validate_name_class_call` and `test_metric_validate_name_instance_call`: Go has no public validator, and a metric's name cannot be changed after construction.
- `test_common_types_import_emits_no_pydantic_212_deprecation`: Python only.
- `API.md` / `BETA.md`: the public surface did not change.
- The upstream diff had no instructions aimed at the agent.
