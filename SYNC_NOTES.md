# Sync notes: 0baa7b2d3 (from 41d1c1610)

## Change summary (language-neutral)
- Default change in the predefined metric catalog: the "final response quality" metric, when no version is given, now resolves to the latest spec, `final_response_quality_v2` (previously pinned to `final_response_quality_v1`). Giving version `v1` explicitly still yields `final_response_quality_v1`. Every other catalog entry keeps its pinned version.
- The metrics allowed for managed (Gemini Agent) evaluation runs gain `final_response_quality_v2` (alongside `safety_v1`, `final_response_quality_v1`, `multi_turn_task_success_v1`). Previously the new default would have been rejected there.
- Wire format: no new fields. The spec name sent for an unversioned final response quality metric changes from `final_response_quality_v1` to `final_response_quality_v2` (evaluateInstances `metric_spec_name`, evaluation run `metric` / `metric_spec_name`).
- Types: none. Defaults: as above.
- Reference tests (oracle): unversioned resolves to v2 and explicit v1 to v1, independently and in any order; spec parameters + step judge configs carry the v2 spec name; v2 (named or resolved from the default) passes the managed-agent check; replay tests that recorded v1 now pin v1 explicitly.

## What it means for Go
- `Predefined(FinalResponseQuality)` now resolves to `final_response_quality_v2`: removed from the pinned-version table so it falls through to the existing latest-spec table, which already mapped it to v2. `WithVersion("v1")` pins v1. Doc comment on the catalog constants updated.
- Managed-agent allowed set gains `final_response_quality_v2`.
- No API change. Judgment recorded in D66 (follow the reference default).

## Files changed
- `metric.go`: `pinnedVersion` (FinalResponseQuality removed), `managedAgentMetrics` (+v2), doc comments.
- `wire_test.go`: `TestRunsCreateAgentWire` now uses `WithVersion("v1")` (mirrors the reference replay test change; wire body unchanged); new cases in `TestPredefinedResolution`; two new tests below.
- `DECISIONS.md`, `UPSTREAM.md`, `SYNC_NOTES.md`.

## Tests added
- `TestPredefinedResolution`: +2 cases (default → v2, WithVersion("v1") → v1).
- `TestFinalResponseQualityDefault` (oracle: test_final_response_quality_defaults_to_v2 / _explicit_v1 / _cache_isolation, TestJudgeModelStepConfigs): default and pinned resolve independently over repeated rounds; Score sends `metric_spec_name: final_response_quality_v2` with spec parameters.
- `TestManagedAgentFinalResponseQualityV2` (oracle: test_final_response_quality_v2_passes / test_resolved_final_response_quality_passes): default, full spec name and RunMetric v2 all pass the Gemini Agent check and go out as `final_response_quality_v2`.

## New ledger entries
- D66 (agent, not needs-human). Notes appended to D22 and D28; S4 annotated. Total 66 decisions.

## Skipped
- Lazy-metric cache isolation as such: Go has no resolution cache (resolution is a pure function), so the test pins the observable behavior (order independence) only.
- test_evaluate.py replay change (`FINAL_RESPONSE_QUALITY(version="v1")` in agent-data evaluate): no Go test uses that combination; behavior is covered by the explicit-v1 cases.
