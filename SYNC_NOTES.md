# Sync notes: dc2ec5ef8 (predefined metrics default to their latest versions)

## Change summary (language-neutral)
- Defaults: every predefined (API-backed) catalog metric used without a version now resolves to its latest spec, whether picked from the catalog or given as a plain name (e.g. "general_quality"). Before, each catalog entry was pinned to v1 (v2 for final-response-match). New defaults: general/instruction/text quality, grounding, hallucination, multi-turn general/text quality, multi-turn trajectory, tool use, final-response quality, final-response reference-free, gecko image/video → v3; safety → v4; final-response match → v4; multi-turn task success, multi-turn tool use → v2.
- Supported spec names: 17 new latest specs added (listed above). Earlier versions stay supported and can still be pinned explicitly.
- Managed (Gemini Agent) evaluation: the latest safety, final-response-quality and multi-turn-task-success specs are now accepted.
- Region: the latest judges are served from the us and eu multi-region endpoints only; elsewhere callers must allow cross-region models or pin an earlier version. Documented only, no client-side check.
- Client-side evaluate: the "no tool call found" warning now applies to every tool-use-quality version and names the actual metric.
- Wire format and types: unchanged (only the spec name values sent by default change).

## What it means for Go
- metric.go: dropped the per-constant pinned-version table; unversioned names go through the latest-spec table (now 17 entries, mirroring the reference); added the 17 new specs to the supported set and the 3 new specs to the managed-agent set; catalog doc comment rewritten (latest by default, us/eu, WithCrossRegionModel / WithVersion).
- Decisions: D81 (follow the new defaults, as D66 did), D82 (no pre-send region check, needs-human), S23; notes on D22, D28, S4 (obsolete).
- No change for the tool-use warning: it lives in the client-side metric handler of evaluate(), out of slice (D17).

## Files changed
- metric.go: catalog doc, `supportedPredefined`, `latestSpec`, `managedAgentMetrics`, `resolveSpec` (pin lookup removed), SpecName doc example.
- wire_test.go: TestPredefinedResolution rewritten; TestPredefinedLatestVersion added; TestFinalResponseQualityDefault → v3; TestManagedAgentFinalResponseQualityV2 replaced by TestManagedAgentDefaultMetrics; TestRunsCreateModelWire loss metric → multi_turn_task_success_v2.
- example_test.go: outputs of ExampleWithLossAnalysisMetrics, ExampleMetric_SpecName, ExampleGeneralQuality, ExampleWithSpecParameters.
- DECISIONS.md: D81, D82 (+ section S), S23, notes on D22/D28/S4, needs-human list, totals.
- UPSTREAM.md: reference commit → dc2ec5ef8.
- SYNC_NOTES.md: this file.

## Tests added / updated
- TestPredefinedLatestVersion (new): all 17 catalog constants resolve to their latest spec, and each latest spec is itself a supported full spec name (test_unversioned_metric_resolves_to_latest, test_rubric_metric_property_resolves_to_latest).
- TestPredefinedResolution: explicit-version table (test_predefined_property_accepts_explicit_version, test_earlier_version_can_be_pinned), plain string name → latest (test_string_metric_name_resolves_to_latest), unknown v4 general quality rejected.
- TestFinalResponseQualityDefault: default → final_response_quality_v3 on the wire (test_final_response_quality_defaults_to_latest, TestJudgeModelStepConfigs).
- TestManagedAgentDefaultMetrics (replaces TestManagedAgentFinalResponseQualityV2): default Safety/FinalResponseQuality/MultiTurnTaskSuccess pass for Gemini Agents (test_resolved_default_metric_passes); a non-supported spec is still rejected before sending.

## New ledger entries
- D81 (behavior, high), D82 (behavior, med, needs-human), surprise S23.

## Skipped
- Tool-use-quality warning change: client-side evaluate handler, out of slice (D17).
- Replay test edits (batch_evaluate, evaluate, evaluate_instances, generate_rubrics, predefined-metric replays now pin v1/v2): they only pin versions in out-of-slice or recorded-replay calls; Go's own wire tests that relied on the default were updated instead.
- TestEvalsRunEvaluation summary names (hallucination_v3 / tool_use_quality_v3): client-side evaluate result, out of slice (D16/D17); the resolution they depend on is covered by TestPredefinedLatestVersion.
