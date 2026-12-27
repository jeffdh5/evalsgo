# Decision ledger (evalsgo, slice 1, reference 10e9927)

Format per the go-sdk-taste skill (v2). A human edits `status: agent` to
`status: human: <letter>`. No prior human decisions existed.

## Needs human (read these)

- **D2** Take `*genai.ClientConfig` in `NewClient` (a core type in an exported signature, R24 tension).
- **D4** `evaluate_instances` is `Client.Score`; CRUD uses Create/Get/List/Update/Delete.
- **D5** One runtime-checked `Option` type for all calls instead of per-call typed option families.
- **D6** `Metrics.Create` returns `*EvaluationMetric`, not the resource-name string.
- **D8** Import `Operation.Wait` returns the finished op with an untyped `Response` map; reference has no response type.
- **D21** Metric union shape: 5 constructors; validation errors deferred to first use; no step-based LLM metric constructor.
- **D22** Catalog: GCS-backed prebuilt metrics (COHERENCE, FLUENCY, ...) and the GROUNDEDNESS alias are not exposed.
- **D28** Managed-agent metric check uses resolved spec names (diverges from reference, which rejects RubricMetric objects).
- **D35** GCS payload reading via a second core client + new `WithStorageBaseURL` ClientOption.
- **D36** `Runs.Get(WithResultItems())` returns raw items instead of the reference's pandas-built EvaluationResult.
- **D41** Inline import limit "< 4MB" enforced as < 4 MiB before sending.
- **D44** Per-call `http_options` not exposed.
- **D48** genai Tool / Content / GenerationConfig fields are `map[string]any` in wire form.
- **D39** `Instance` is a plain text-only struct; multimodal contents only via WithRaw.
- **D49** Second-tier fields (agent_config, run evaluationConfig, Harbor, comet/metricx, multimodal instances) are Raw()/WithRaw only.
- **D57** Harbor import is a separate `Sets.ImportHarbor(ctx, gcsURI, opts...)`, not a fourth `ImportSource` variant (sync bbeab40a5).
- **D58** Import mode OVERWRITE is `WithOverwrite(setName)` on ImportHarbor only; combining it with WithDisplayName/WithMetadata errors before sending.
- **D61** get_import_evaluation_set_operation is `Sets.GetImportOperation(ctx, name)` returning the existing `*Operation` handle (sync 5f33314b8).
- **D62** Typed import result is an `Operation.ImportedSet() (string, bool)` accessor; `Response` stays an untyped map (revisits D8, sync 5f33314b8).
- **D64** `AgentRunConfig.SessionInput` changes from a wire map to a typed `*SessionInput{UserID, State}` (breaking field type, sync 41d1c1610).
- **D68** Harbor run config is typed (`InferenceConfig.HarborRun *HarborRunConfig`), not Raw-only; revises D49 for this field (sync b9fe3278f).
- **D73** Harbor dataset as a run data source is a fourth `DataSource` constructor `FromHarborDataset(gcsURI)`; Runs.Create imports and waits (sync 39cecd9c2).
- **D76** Partially failed Harbor imports are reported with `slog.Warn` on the default logger (first logging in the package) (sync 39cecd9c2).
- **D78** Harbor task on evaluation results is typed (`ItemResultPayload.HarborTask *HarborTask`), revising D49 for this field only (sync 4019ef60f).
- **D69** New `WithServiceAccount` option on Runs.Create (the reference now sends `service_account` too, bcdfd1c46); Harbor service account checked before sending (sync b9fe3278f; output-folder check removed by D71).

- **D82** No pre-send region check and no automatic cross-region for the new latest-version judges (served only from us/eu); unversioned metrics from other locations now fail server-side unless the caller pins a version or sets WithCrossRegionModel (sync dc2ec5ef8).

- **D80** Harbor reward aggregates (`harbor_result` mean/stdev/failed count, renamed item metrics, candidate-over-item error) are not ported: they live only in the reference's client-side EvaluationResult, which Go does not build (D16/D36); inputs stay reachable raw (sync 981e63eb7).

- **D83** `WithEncryptionKey` is now accepted by Sets.ImportHarbor, for new and overwritten sets; the match with the overwritten set's key is documented, not checked (sync c96a4e6e3).

Total decisions: 83 (D1–D83), plus 23 surprises (S1–S23).

---

## A. Feature coverage (port / WithRaw-only / skip)

### D1: Package path and stability
- options: A) `evalsgo`, documented EXPERIMENTAL (v1beta1 API, community port) B) put it under an `x/`/experimental path now (R16)
- pick: A — why: import path mandated by the task; R16 satisfied by package doc stating no compat promise
- confidence: high
- blast radius: public-api
- status: agent

### D16: Reference-language-only features (R25)
- options: A) skip B) approximate in Go
- pick: A — skipped: `EvaluationDataset` inputs to create_evaluation_run (pandas DataFrame / EvalCase → DataFrame → GCS upload), the pandas EvaluationResult built by include_evaluation_items, `show()`/visualization, `LLMMetric.load`/`to_yaml_file`, the `AsyncEvals` mirror (Go callers use goroutines), `_validate_dataset_agent_data` (EvaluationDataset only)
- confidence: high
- blast radius: public-api
- status: agent

### D17: Out-of-slice operations
- options: A) skip and list B) stub
- pick: A — not ported: evaluate, run_inference, batch_evaluate, generate_rubrics, generate_conversation_scenarios, _generate_user_scenarios, generate_loss_clusters, local ADK agents (permanently out of scope)
- confidence: high
- blast radius: public-api
- status: agent

### D18: `name` parameter of create_evaluation_run
- options: A) drop it B) keep as `WithRunName`
- pick: A — why: reference comment: "The backend rejects a caller-supplied `name` ... `name` is only used as a display_name fallback"; `WithDisplayName` covers it. Note the experiment display name never used `name` either.
- confidence: high
- blast radius: public-api
- status: agent

### D49: Fields not typed (reachable via WithRaw / Raw())
- options: A) type everything B) type the common path, raw for the rest
- pick: B — (41d1c1610: AgentRunConfig.session_input is now typed, see D64; b9fe3278f: EvaluationRunInferenceConfig.harbor_run_config and EvaluationRun.service_account are typed, see D68–D70) untyped: EvaluationRunInferenceConfig.agent_config (EvaluationRunAgentConfig), EvaluationRunConfig.autorater_config / prompt_template, EvaluationRun.evaluationConfig / analysisConfigs / evaluation_set_snapshot details, HarborTask/HarborDataset (4019ef60f: except `EvaluationItemResult.harbor_task`, typed, see D78), comet/metricx results, multimodal InstanceData.contents and content_map_instance, rubric_enhanced_contents
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D50: Example coverage (R18)
- options: A) Example for every exported identifier B) also for interface methods
- pick: A — 165 runnable examples at slice 1 (39cecd9c2 adds ExampleFromHarborDataset, ExampleDataSource_HarborDataset) cover every exported type, func, method, var and the catalog const group; the 12 `UnmarshalJSON` methods (json.Unmarshaler plumbing) have none
- confidence: high
- blast radius: internal
- status: agent

### D51: Ledger file name
- options: A) DECISIONS.md (workflow + task) B) FLAGS.md ("Done means" in the skill)
- pick: A — why: the task and the skill's workflow section name DECISIONS.md; writing both would duplicate the ledger
- confidence: high
- blast radius: internal
- status: agent

## B. Shape of the calls

### D2: Client constructor input
- options: A) `NewClient(ctx, *genai.ClientConfig, ...ClientOption)` B) own `Config` struct copying Project/Location/Credentials/HTTPOptions
- pick: A — why: R15 reuse core; precedent cloud.google.com/go/agentplatform.NewClient; the task's test instructions use genai.HTTPOptions. Tension with R24 (core type in an exported signature); it is the core's public config, not a generated wire type.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D3: Resource grouping
- options: A) sub-clients `c.Sets/Items/Runs/Experiments/Metrics` B) flat `c.CreateEvaluationSet`
- pick: A — why: R17 (no stutter), agentplatform precedent, mirrors `client.evals.*_evaluation_set` grouping
- confidence: high
- blast radius: public-api
- status: agent

### D4: Verbs
- options: A) CRUD verbs on resources + `Client.Score` for evaluate_instances B) `Client.EvaluateInstances` C) `Client.Evaluate`
- pick: A — why: R3 domain verbs; `Evaluate` is reserved for the out-of-slice client-side evaluate(); Create is the domain verb for stored resources (AIP)
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D5: Option typing
- options: A) one `Option` type; each option lists the calls that accept it; a mismatch fails before sending B) one exported option type per family combination (compile-time safety)
- pick: A — why: B needs ~8 exported option types for shared options (WithDisplayName applies to 7 calls); A keeps R1 and fails before sending (R6 spirit). Metric-builder options are a separate `SpecOption` type, also checked per metric kind.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D6: Return of Metrics.Create
- options: A) `*EvaluationMetric` B) `string` resource name like the reference
- pick: A — why: R2 (T, error) with the full resource; `.Name` gives the reference's value
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D9: Listing
- options: A) single page + `Page[T]` with `Next`/`All` iterator B) auto-paging iterator only
- pick: A — why: reference returns one page (page_size/page_token); genai Go `Page` precedent; `All` gives iter.Seq2 without extra requests until consumed
- confidence: high
- blast radius: public-api
- status: agent

### D44: Per-call HTTP options (config.http_options)
- options: A) not exposed B) `WithHTTPOptions(genai.HTTPOptions)` C) narrow `WithHeader`/`WithTimeout`
- pick: A — why: R24 forbids the core type in signatures; ctx covers deadlines; client-level HTTPOptions cover headers/base URL; WithRaw covers bodies
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D46: Escape hatches (R14)
- options: A) `WithRaw(func(body map[string]any))` on every call + `Raw()` on every response B) only on create calls
- pick: A — body is the exact wire map (see D15); `Raw()` is the server JSON without core's `sdkHttpResponse`
- confidence: high
- blast radius: public-api
- status: agent

## C. Unions (R4/R5/R12)

### D19: Evaluation run data source
- options: A) `FromEvaluationSet` / `FromBigQuery` constructors + `(value, ok)` accessors, also used to decode responses B) struct with two optional fields
- pick: A; zero DataSource is rejected before sending
- note (39cecd9c2): third variant `FromHarborDataset` added, see D73.
- confidence: high
- blast radius: public-api
- status: agent

### D20: Prompt template
- options: A) `InlineTemplate` / `TemplateFromGCS` B) struct
- pick: A — doc: "Only one of `prompt_template` or `gcs_uri` should be set"
- confidence: high
- blast radius: public-api
- status: agent

### D21: Metric union
- options: A) opaque `Metric` from `Predefined`, `LLM`, `CodeExecution`, `Registered`, `RunMetric` (raw UnifiedMetric escape hatch, also used for computation-based metrics); constructor errors are stored and reported at first use, before sending B) constructors return `(Metric, error)` C) also add `StepBased(...)`
- pick: A — why: keeps metric lists literal-friendly (`[]Metric{Predefined(...), LLM(...)}`); step-based LLM metrics (steps, preprocessor, step validation rules) only via `RunMetric` in this slice
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D37: evaluate_instances input union
- options: A) one constructor per input kind (ExactMatch, BLEU, ROUGE, ToolCallValid, ToolNameMatch, ToolParameterKeyMatch, ToolParameterKVMatch, Pointwise, Pairwise, RubricBased, MetricInstance) B) one struct
- pick: A; json_instance is taken as a verbatim string (validated with json.Valid) so the bytes match what the caller writes, as in the reference
- confidence: high
- blast radius: public-api
- status: agent

### D38: metrics vs metric_sources
- options: A) `MetricInstance(instance, metric)`: Registered → `metricSources`, others → `metrics` (as the reference's metric handlers do) B) separate constructors
- pick: A — the reference's own handlers route exactly this way (LLM/predefined handlers → `metrics`, registered-metric handler → `metric_sources`); single metric at type level (doc: "only the first one will be evaluated"); a post-hook check rejects >1 metric added via WithRaw
- confidence: high
- blast radius: public-api
- status: agent

### D39: Evaluation instance
- options: A) plain struct with text fields, `Other` map, raw AgentData/RubricGroups, `*InteractionSource` B) InstanceData union per field
- pick: A — multimodal `contents` only via WithRaw; Interaction vs AgentData exclusivity (doc) checked after hooks; `interaction` required (doc) checked before sending
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D40: Score result accessors (R11/R12)
- options: A) `Score()`, `Scores()`, `Explanation()`, `PairwiseChoice()` returning (v, ok) + typed `MetricResults` + `Raw()` B) typed struct per result kind
- pick: A
- confidence: high
- blast radius: public-api
- status: agent

## D. Helpers: what they mean

### D22: Predefined catalog and version resolution
- options: A) string constants; without WithVersion use the version the reference's RubricMetric property pins (v1; v2 for FINAL_RESPONSE_MATCH); METRIC_LATEST_SPEC_NAME only for unpinned names; full spec names accepted B) resolve unversioned to latest
- pick: A — oracle: TestPrebuiltMetricLoaderVersionPinning; GCS-backed prebuilt metrics (COHERENCE, FLUENCY, VERBOSITY, SUMMARIZATION_QUALITY, QUESTION_ANSWERING_QUALITY, MULTI_TURN_CHAT_QUALITY, MULTI_TURN_SAFETY) need YAML + GCS listing and are rejected at use; deprecated GROUNDEDNESS alias not ported
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (0baa7b2d3): the reference unpinned FINAL_RESPONSE_QUALITY, so `Predefined(FinalResponseQuality)` now resolves through METRIC_LATEST_SPEC_NAME to `final_response_quality_v2`; every other property keeps its pin. Rule A unchanged (it already says "the version the reference's property pins"); see D66.
- note (dc2ec5ef8): the reference removed every remaining pin, so option B is now the reference behavior: every unversioned catalog name resolves through METRIC_LATEST_SPEC_NAME to its latest spec (general_quality_v3, safety_v4, final_response_match_v4, ...). Go's `pinnedVersion` table is gone; see D81/D82. The catalog/GCS/GROUNDEDNESS parts of this entry are unchanged.

### D23: Metric validation
- options: A) mirror pydantic validators (name non-empty and lower-cased; LLM template non-blank; sampling 1..32; CodeExecution must contain `def evaluate`; Registered name must match `projects/*/locations/*/evaluationMetrics/*`; step judge keys intent_extraction/rubric_generation/rubric_validation) B) server-side only
- pick: A (R7/R19); note the reference's `CodeExecutionMetric()` helper skips the `def evaluate` check, the class does not — Go always checks
- confidence: med
- blast radius: behavior
- status: agent

### D24: Registrable metrics
- options: A) only LLM and CodeExecution (t_metric_for_registry raises otherwise) B) also predefined
- pick: A, error before sending
- confidence: high
- blast radius: behavior
- status: agent

### D25: Metrics.Create display name
- options: A) default to the (lower-cased) metric name B) none
- pick: A — reference fallback
- confidence: high
- blast radius: behavior
- status: agent

### D29: Loss analysis configs
- options: A) metric required for explicit configs, candidate optional; metric names via `_resolve_metric_name` (spec name for Predefined) B) both required (docs say "Required.")
- pick: A — oracle `test_loss_analysis_metrics_no_inference_configs` sends candidate None
- confidence: med
- blast radius: behavior
- status: agent

### D52: "Required" string fields of instances
- options: A) only check "at least one instance" B) also reject empty prediction/reference
- pick: A — Go cannot tell unset from empty and an empty model output is a valid prediction
- confidence: med
- blast radius: behavior
- status: agent

### D53: Experiments.Update mask
- options: A) send only what WithUpdateMask gives B) compute a mask from the set options
- pick: A — reference does not compute one
- confidence: high
- blast radius: behavior
- status: agent

### D55: Red-teaming config
- options: A) any WithRedTeaming (even empty) sends one analysis config B) drop empty
- pick: A — an empty pydantic model is truthy in the reference
- confidence: med
- blast radius: behavior
- status: agent

## E. Lifecycles

### D7: Delete results
- options: A) every Delete returns `*Operation` B) mirror the reference (None for sets/metrics, op for experiments)
- pick: A — R20; the server returns an operation in all three cases
- confidence: high
- blast radius: public-api
- status: agent

### D8: Import long-running operation
- options: A) `*Operation` with `Poll`/`Wait` (5 s interval from `_poll_operation`), finished-with-error → `*Error{Status}`; result as untyped `Response` map B) typed `*ImportOp` returning `*EvaluationSet`
- pick: A — reference's ImportEvaluationSetOperation has no response field, so typing the result would be a guess
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (5f33314b8): the reference now types the result (`response.evaluation_set`); see D62 for how Go exposes it. The handle shape itself is unchanged.

### D33: Experiment auto-creation in Runs.Create
- options: A) hidden, as in the reference (POST evaluationExperiments with display name = run display name or `SDK Experiment M/D/YYYY, H:MM:SS AM` local time), opt out with WithExperiment B) require an experiment
- pick: A
- confidence: high
- blast radius: behavior
- status: agent

### D36: include_evaluation_items
- options: A) `WithResultItems()` fetches the results set and each item into `ResultItems` (errors returned) B) skip entirely
- pick: A — the fetch is reference behavior; the pandas EvaluationResult conversion is skipped (D16)
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (981e63eb7): the skipped conversion now carries Harbor-specific business logic (reward aggregates, metric renaming, error precedence); see D80. Revisiting D36 to B-plus-a-typed-result would bring all of it in.

## F. Constraints: type-level, pre-send, or server

### D41: Import sources
- options: A) union constructors (type-level single source) + post-hook "exactly one" body check (R22, opt out with WithoutValidation); inline payload must be < 4 MiB; dest non-empty B) server-side
- pick: A — "< 4MB" read as 4·2^20 bytes; the exact unit is not documented
- confidence: low
- blast radius: behavior
- status: agent — needs-human

### D43: Item type on create
- options: A) only REQUEST/RESULT B) any
- pick: A — doc: "Only `import_evaluation_set` creates items of this type" (HARBOR_TASK)
- confidence: high
- blast radius: behavior
- status: agent

### D13: Empty names
- options: A) reject before sending for every name-taking call B) only where the reference does (sets/items/runs)
- pick: A
- confidence: high
- blast radius: behavior
- status: agent

### D56: Exclusive pairs in Runs.Create (R6)
- options: A) error before sending for WithAgentInfo+WithInferenceConfig and WithLossAnalysisMetrics+WithLossAnalysisConfigs B) last wins
- pick: A — reference raises ValueError for both
- confidence: high
- blast radius: behavior
- status: agent

## G. "SDK does it for you"

### D30: Auto inference config
- options: A) mirror: when no inference config and WithAgent/WithAgentInfo, build `{name or "candidate-1": {agents, agentRunConfig{agent_engine | gemini_agent_config, user_simulator_config(max_turn default 5)}}}` B) expose only explicit configs
- pick: A
- confidence: high
- blast radius: behavior
- status: agent

### D31: Model name expansion
- options: A) mirror `_normalize_inference_model_name` (short Gemini names, publishers/, endpoints/, tunedModels/, models/; error without project/location; reject others) B) send as given
- pick: A
- confidence: high
- blast radius: behavior
- status: agent

### D32: Default prompt template lookup
- options: A) mirror: for each inference config without a template and an evaluation-set source, GET the set, GET its first item (+ payload) and use "{prompt}" if its prompt template data has `prompt`; lookup errors ignored (reference logs a warning) B) never look up
- pick: A — note it adds 2–3 requests per candidate before the run is created
- confidence: med
- blast radius: behavior
- status: agent

### D34: Agent Engine label
- options: A) mirror `_add_evaluation_run_labels` B) skip
- pick: A
- confidence: high
- blast radius: behavior
- status: agent

### D35: Item payloads from Cloud Storage
- options: A) a second core client (`genai.NewInternalAPIClient` with the main client's credentials/HTTP client, BaseURL = Storage JSON API, collection scope) reading `b/{bucket}/o/{object}?alt=media`; `WithStorageBaseURL` to override; failures leave the payload empty and are reported by `PayloadErr()` (reference logs and continues) B) skip hydration C) own storage client
- pick: A — why: core has no GCS reader, and a per-request BaseURLResourceScope is ignored by core's option merge, so a second core client is the only way to reuse core auth/retries (R15)
- confidence: low
- blast radius: public-api
- status: agent — needs-human

### D11: Names of sets/items/runs
- options: A) mirror the reference: a full name is reduced to its ID and resolved in the client's project/location B) use full names as given
- pick: A — keeps URLs identical to the reference; caveat: a name from another project/location is silently re-homed (S9)
- confidence: med
- blast radius: behavior
- status: agent

### D12: Bare IDs for experiments/metrics
- options: A) expand a bare ID to `evaluationExperiments/{id}` / `evaluationMetrics/{id}` B) send as given (the reference would build a broken URL)
- pick: A — full names produce exactly the reference URL
- confidence: med
- blast radius: behavior
- status: agent

## H. Wire format and plumbing

### D10: Query string order
- options: A) hand-built in reference order (pageSize, pageToken, filter, orderBy; urlencode quoting) B) `genai.InternalCreateURLQuery` (sorts keys)
- pick: A — byte-identical URLs to the reference
- confidence: high
- blast radius: behavior
- status: agent

### D14: evaluateInstances path
- options: A) send ":evaluateInstances" relative, like the reference (core yields `.../locations/{l}/:evaluateInstances`, same as the reference's client) B) build `.../locations/{l}:evaluateInstances`
- pick: A — wire parity; see S6
- confidence: med
- blast radius: behavior
- status: agent

### D15: Key casing
- options: A) mirror the converters exactly: top-level keys camelCase, values the converters pass through keep snake_case (e.g. `dataSource.evaluation_set`, `outputConfig.gcs_destination.output_uri_prefix`, `encryptionSpec.kms_key_name`) B) camelCase everywhere
- pick: A — wire parity with the reference; the API accepts both
- confidence: high
- blast radius: behavior
- status: agent
- note (41d1c1610): the reference now converts `agentRunConfig` itself: its keys are camelCase (`agentEngine`, `userSimulatorConfig`, `geminiAgentConfig`, `sessionInput{userId, sessionState}`), while the user-simulator and Gemini-agent values still pass through snake_case (`max_turn`, `gemini_agent`). Go mirrors this.

### D26: Run metric payloads
- options: A) mirror t_metrics → UnifiedMetric (exclude_none) → `_UnifiedMetric_to_vertex`; unknown UnifiedMetric keys rejected (pydantic extra=forbid), so metrics named exact_match/bleu/rouge* fail in runs (S13) B) pass anything
- pick: A
- confidence: med
- blast radius: behavior
- status: agent

### D27: Nulls in evaluateInstances metrics
- options: A) keep `metric_spec_parameters: null` (reference sends raw t_metrics output) B) drop nulls
- pick: A
- confidence: med
- blast radius: behavior
- status: agent

### D28: Managed-agent metric check
- options: A) check resolved spec names (Predefined(Safety) → safety_v1 passes) B) mirror the reference, which checks pre-resolution names and so rejects every RubricMetric object (name "SAFETY" → "safety")
- pick: A — B looks like a reference bug (S5); Registered/LLM/Code names and RunMetric names behave as in the reference
- note (dc2ec5ef8): `safety_v4`, `final_response_quality_v3` and `multi_turn_task_success_v2` added, so the new unversioned defaults of Safety/FinalResponseQuality/MultiTurnTaskSuccess pass for Gemini Agents (the reference's new test resolves them first, agreeing with A).
- note (0baa7b2d3): `final_response_quality_v2` added to the supported set, as in the reference. Under A, `Predefined(FinalResponseQuality)` with a Gemini Agent resolves to v2 and passes (the reference's new test resolves the RubricMetric first, so it agrees with A on this case; S5 still holds for unresolved objects).
- confidence: low
- blast radius: behavior
- status: agent — needs-human

### D42: Inline import bytes
- options: A) `[]byte` → standard base64 (Go encoding/json, as go-genai does for Blob data) B) URL-safe base64 like the reference's encode_unserializable_types
- pick: A — the API accepts both; core precedent
- confidence: med
- blast radius: behavior
- status: agent

### D45: Errors (R23)
- options: A) single `*Error{Op, Field, Msg, Status, Err}`; transport errors wrapped (`errors.As(err, &genai.APIError{})` works); validation errors name the field B) return core errors bare
- pick: A — note `genai.APIError` is not comparable (S11), so use errors.As, never errors.Is/==
- confidence: high
- blast radius: public-api
- status: agent

### D47: Response decoding
- options: A) decode the server's camelCase JSON directly (the reference snake-cases it via `_from_vertex` / `_camel_key_to_snake`); payload types (item request/result, verdicts, inference configs) accept both cases per level so map keys (template variables) are never rewritten B) snake-case the whole map first
- pick: A — B would corrupt user keys such as `golden_schema` → `goldenSchema`
- confidence: med
- blast radius: internal
- status: agent

### D48: Generated core types in inputs (R24)
- options: A) `map[string]any` in wire form for genai Tool (AgentConfig.Tools), GenerateContentConfig (UserSimulatorConfig.ModelConfig), GenerationConfig (judge), Content (prompt template values) B) use genai types
- pick: A — R24; loses compile-time checking of those nested shapes
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D54: Operation polling details
- options: A) `Poll` returns (done, err) and refreshes the handle; `Wait` polls immediately, then every 5 s, honoring ctx B) exponential backoff
- pick: A — `_poll_operation` precedent
- confidence: high
- blast radius: behavior
- status: agent

## I. Sync bbeab40a5 (Harbor datasets + import modes in import_evaluation_set)

### D57: Shape of the Harbor import source
- options: A) fourth `ImportSource` constructor `ImportFromHarbor(uri)`, keep positional `dest` and require `""` for Harbor B) move `dest` into the three non-Harbor constructors and drop it from `Import` (breaking) C) separate `Sets.ImportHarbor(ctx, gcsURI, opts...)` without a dest param; `Sets.Import` unchanged
- pick: C — why: R5 (a field only some variants need/allow must be shaped by the variant): Harbor forbids `gcs_destination`, every other source requires it, so C makes both rules type-level with no breaking change; A would make `Import(ctx, harbor, "")` the only valid call (invalid states representable); B breaks every existing call. Both methods hit the same `evaluationSets:import` endpoint and share the post-hook body check (R22): exactly one of 4 sources; `gcsDestination` forbidden with `harborDataset`, required without it (mirrors `_validate_import_evaluation_set_sources`). Note this supersedes D49 for the Harbor *import source*; HarborTask item payloads stay raw.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D58: Import mode (IMPORT_MODE_UNSPECIFIED | OVERWRITE)
- options: A) `WithOverwrite(setName)` accepted only by ImportHarbor: sends `importMode:"OVERWRITE"` and `evaluationSet:{"name": setName}`; combining with WithDisplayName/WithMetadata errors before sending B) exported `ImportMode` enum + `WithImportMode(mode)` plus a separate target-name option on both import calls C) `WithOverwrite` on both Import and ImportHarbor, left to the server
- pick: A — why: the enum has one non-default value, and `evaluation_set.name` matters only with it, so the option carries both (R5/R6); doc "supported only for harbor_dataset" → R19 type-level via the per-call option check; doc "the other fields are ignored" → reject display name/metadata instead of silently dropping them (R19; the reference does not check this). IMPORT_MODE_UNSPECIFIED is the default and not exposed. Reference oracle body: `{"importMode":"OVERWRITE","evaluationSet":{"name":...}}`.
- update (c96a4e6e3): the enum doc no longer lists `encryption_spec` among the ignored fields; it must match the existing set, see D83. The pick is unchanged.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D59: Overwrite target name format
- options: A) send the name as given (reference behavior; doc requires the full `projects/{p}/locations/{l}/evaluationSets/{id}` form), reject only empty B) expand a bare ID with the client's project/location like D12 C) reduce to ID like D11
- pick: A — the name goes in the body, not the URL, and the reference test sends the full name verbatim; D11/D12 are URL concerns
- confidence: med
- blast radius: behavior
- status: agent

### D60: Empty Harbor `gcs_uri`
- options: A) reject before sending (precedent: ImportFromGCS rejects an empty URI) B) send `{}`/empty as the reference allows (`gcs_uri` is Optional)
- pick: A — a Harbor import without a dataset folder cannot work; consistent with the GCS source
- confidence: med
- blast radius: behavior
- status: agent

## J. Sync 5f33314b8 (poll an evaluation set import by operation name)

### D61: Shape of "get import operation by name"
- options: A) `Sets.GetImportOperation(ctx, operationName, opts...) (*Operation, error)` returning the same Poll/Wait handle B) port nothing: `Operation.Poll`/`Wait` already poll the import (D8, D54) C) generic `Client.Operation(ctx, name)` for any operation
- pick: A — why: B covers polling inside one process but not resuming from a stored name, which is the new capability; R20 is kept because the result is a handle, not a bare status; C would claim a scope (delete ops, other services) the reference does not have. Named after the reference method and go-genai's `Operations.GetVideosOperation` precedent. Accepts WithRaw only (config carries only http_options, D44).
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D62: Typed import result (`ImportEvaluationSetResponse.evaluation_set`)
- options: A) keep `Operation.Response map[string]any` and add `ImportedSet() (name string, ok bool)` reading `response.evaluationSet` B) replace `Response` with a typed struct (breaking; `Operation` is shared by deletes) C) a separate `*ImportOp` type for imports (breaking for Import/ImportHarbor callers)
- pick: A — why: R11/R12 (common answer exposed, `(value, ok)` accessor), non-breaking, raw map stays reachable (R14); ok is false while running, on failure, and for delete operations. Decodes the server's camelCase key only (D47); the `@type` marker is not checked.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D63: Operation name format in GetImportOperation
- options: A) send the name as given, reject only empty B) expand/strip like D11/D12
- pick: A — reference formats the path as `{operationName}` verbatim and its test asserts the request path equals the full name; operation names are not evaluation-set IDs, so D11/D12 do not apply. Empty is rejected before sending (D13).
- confidence: high
- blast radius: behavior
- status: agent

## K. Sync 41d1c1610 (session input sent as session_state)

### D64: Shape of `AgentRunConfig.SessionInput`
- options: A) typed `*SessionInput{UserID string; State map[string]string}` whose wire form is `{"userId", "sessionState"}` (breaking: the field was `map[string]any`) B) keep the wire map and document that callers must write `sessionState` C) keep the map and rename a `state` key on send
- pick: A — why: the upstream fix exists because the SDK-side name (`state`) differs from the API name (`session_state`); a typed field makes that rename the SDK's job (R24/R11 spirit, D49 tiering: this is now a converter-backed type in the reference); B leaves the exact bug the commit fixes to every caller; C rewrites user maps silently. `State` stays `map[string]string` as in the reference (`dict[str, str]`). The full AgentRunConfig is still reachable via WithRaw. Decoding reads `sessionState` (camel or snake); the reference reads only `sessionState` too.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D65: `SessionInput.app_name`
- options: A) not exposed B) expose and send C) expose but never send
- pick: A — why: the reference's converter drops it ("`app_name` is local-only"; only used for local ADK Runner/Session), local ADK agents are out of scope (D17), and R22 says do not expose what the API does not take
- confidence: high
- blast radius: public-api
- status: agent

## L. Sync 0baa7b2d3 (FINAL_RESPONSE_QUALITY defaults to v2)

### D66: Follow the new unversioned default for FinalResponseQuality
- options: A) follow the reference: unversioned `Predefined(FinalResponseQuality)` resolves to `final_response_quality_v2`; `WithVersion("v1")` pins v1 B) keep resolving to v1 in Go for existing callers and document WithVersion("v2")
- pick: A — why: defaults are reference business logic (skill: never invent it), the commit is explicitly a default change with "pass version explicitly when pinning" as the migration, and the oracle tests (test_final_response_quality_defaults_to_v2, TestJudgeModelStepConfigs) assert v2. No API change: same constant, same option. Callers that relied on the old default silently get a different judge spec, which is the same effect reference users get; called out in the doc comment on the catalog constants.
- confidence: high
- blast radius: behavior
- status: agent

## M. Sync b552013dc (HTTP 529 is retryable)

### D67: Where 529 (Overloaded) retries live in Go
- options: A) change nothing: core (go-genai) already lists 529 in its default retryable codes and retries when the caller sets `HTTPOptions.RetryOptions`; pin it with a test B) add an evalsgo-level retry loop (reference `_call_with_retry`: 5 attempts, `2^attempt + U(0,1)` s) around Score/other calls C) turn core retries on by default in `NewClient`
- pick: A — why: R15 (never re-implement retries); the reference's retry wrapper and its retryable-code set are only used by client-side metric handlers (evaluate), inference and agent runs, all out of slice (D17); the reference's own `evaluate_instances` / CRUD methods call the API client directly with no wrapper, so Go's Score/CRUD keep core's opt-in retry semantics. The reference's other codes (409, 499) only matter to those out-of-slice paths too. C would change behavior for every existing caller and is not what the reference does for in-slice calls.
- confidence: high
- blast radius: behavior
- status: agent

## N. Sync b9fe3278f (Harbor run config + run service account)

### D68: Typed or Raw-only Harbor run config
- options: A) typed `InferenceConfig.HarborRun *HarborRunConfig{CodingAgent *HarborCodingAgent, BatchJob *HarborBatchJobConfig{Network *NetworkSpec}, OutputURIPrefix}`, sent and decoded B) Raw()/WithRaw only, per D49's second-tier list (Harbor was listed there for HarborTask/HarborDataset)
- pick: A — why: the reference now has dedicated types and converter support for it, and its only tests (oracle: TestGetEvaluationRun) assert the typed parse; it sits next to `AgentRun`, which is typed, so the name `HarborRun` follows that precedent. Nesting mirrors the reference (batch_job_config → network_spec) so a future VM setting has a home without a breaking change. Decoding accepts camel and snake keys per level (D47); unknown fields (incl. `rawAgentTrajectoryDestination` next to it) are dropped from the typed view, as the reference test demands, and stay in `Raw()`. Sent with snake_case nested keys because the reference converter copies the value as is (D15). Validation of `agent_model` format/support is left to the server (doc: "the error lists the supported models").
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D69: Service account on create + Harbor pre-send checks
- options: A) `WithServiceAccount(email)` on Runs.Create (top-level `serviceAccount`), plus pre-send checks: HarborRun needs a service account and `OutputURIPrefix`; checks run before experiment auto-creation and are skipped by WithoutValidation (so WithRaw can supply the fields) B) no option; post-hook body check, caller sets `serviceAccount` via WithRaw (exactly the reference's surface) C) no option, no check (server-side only)
- pick: A — why: the docs say a run with harbor_run_config "must set service_account" and the output config is "Required." → R19 pre-send checks; but the reference's create converter has no `service_account`, so under B every Harbor run would need WithRaw for a required field (S19). A adds one option for a documented API field rather than business logic. Pre-send (not post-hook) so a failed check does not leave an auto-created experiment behind (D33); WithoutValidation's doc now names this exception to "Go argument checks still run". The service account is not otherwise validated (format left to the server) and is allowed without Harbor (the field is general).
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (bcdfd1c46): the reference now accepts `service_account` in create_evaluation_run and sends it as top-level `serviceAccount`, exactly what `WithServiceAccount` already sends, so S19 is resolved upstream and B is no longer the reference surface. The `OutputURIPrefix` pre-send check is gone: it now defaults to `dest` (D71). The service-account check stays (D72).

### D70: Shapes of the two genai-typed Harbor fields
- options: A) `agent_model_config` → `*HarborModelConfig{ThinkingLevel string}` (nil = unset, non-nil empty = `{}`); `harbor_output_config` → `OutputURIPrefix string` (wire `{gcs_destination:{output_uri_prefix}}`) B) `map[string]any` in wire form for both, per D48
- pick: A — why: R22 (docs: "Only thinking_config.thinking_level is supported", other fields make creation fail, so nothing else is exposed); the docs ask for an empty config for models without a thinking level, so a pointer keeps "unset" and "empty" apart; the output doc says "The Cloud Storage folder", and Runs.Create already flattens its own OutputConfig to a `dest` prefix string. Thinking level is a plain string (no genai type in signatures, R24/D48). Other generation-config or output-config fields returned by the server are only in `Raw()`.
- confidence: med
- blast radius: public-api
- status: agent

## O. Sync bcdfd1c46 (Harbor defaults in create_evaluation_run, optional metrics)

### D71: Where the new Harbor defaults live
- options: A) Runs.Create fills them on a copy of each `HarborRun` (expand short `CodingAgent.Model` with the client project and the `global` location; nil `ModelConfig` → `{}`; empty `OutputURIPrefix` → `dest`), never mutating the caller's pointer; Harbor configs skip the default prompt-template lookup B) exported helper the caller runs first C) leave to the server
- pick: A — why: mirrors `_resolve_harbor_inference_config` / `_normalize_harbor_agent_model`, which are hidden "SDK does it for you" steps like D31/D32; the reference copies so a config can be reused with another dest (oracle: `test_create_evaluation_run_reused_inference_configs_use_new_dest`), and Go's `HarborRun` is a pointer, so the copy is needed for the same guarantee. Unlike D31 (`normalizeModel`, which rejects unknown names), unrecognized agent-model names are sent as given, as the reference does (the server lists supported models). A short name without a client project fails before sending with an `*Error` naming `inferenceConfigs["<candidate>"].HarborRun.CodingAgent.Model`. This removes D69's pre-send `OutputURIPrefix` check (dest is required non-empty, so the field is always filled).
- confidence: high
- blast radius: behavior
- status: agent

### D72: Keep the pre-send service-account check for Harbor
- options: A) keep D69's check (HarborRun without WithServiceAccount errors before sending; WithoutValidation skips it) B) drop it, as the reference never checks and its new unit tests create Harbor runs without a service account
- pick: A — why: the reference docstring now says `service_account` is "Required if an inference config sets harbor_run_config" (R19: documented requirements become pre-send checks); the reference tests omit it only because they assert the request body against a mock. D69 stays as decided; this entry only records that the new tests do not change it.
- confidence: med
- blast radius: behavior
- status: agent

## P. Sync 39cecd9c2 (import a Harbor dataset in create_evaluation_run)

### D73: Shape of the Harbor dataset run source
- options: A) fourth `DataSource` constructor `FromHarborDataset(gcsURI)` + `HarborDataset() (string, bool)` accessor; Runs.Create imports it into a new set, waits, and runs on that set B) separate `Runs.CreateFromHarbor(ctx, gcsURI, dest, metrics, opts...)` C) port nothing: callers chain `Sets.ImportHarbor` + `Wait` + `FromEvaluationSet`
- pick: A — why: the reference models it as a third variant of EvaluationRunDataSource (R4, D19 precedent), so "Set only one of evaluation_set, bigquery_request_set, harbor_dataset" becomes type-level and needs no runtime check; B duplicates every Create option; C drops reference business logic (the hidden import + wait is the feature, like D33). The variant is never sent; the run's returned DataSource is the imported set. An empty `gcsURI` is rejected before sending (reference: "`harbor_dataset.gcs_uri` must be set"; D60 precedent). The set is named after the last folder segment (trailing slashes ignored) and uses WithEncryptionKey, as in the reference.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D74: What runs before the import
- options: A) every Go argument check of Runs.Create (exclusive pairs, dest, metrics, loss configs, model names, Harbor defaults/agent model, service account D72) runs before the import; experiment auto-creation (D33) and the default prompt-template lookup (D32, on the imported set for non-Harbor configs) run after it, as in the reference B) mirror the reference's exact order (only Harbor configs and managed-agent metrics are checked before the import; metric/loss/model errors come after it)
- pick: A — why: the reference comment states the intent ("Raise config errors before the import creates an evaluation set"); checking more before is strictly fewer orphaned sets and changes no successful request sequence (oracle: import → poll → run). Import failure or an import without a result set returns an `*Error` (Field `data`, Status set for a failed operation) and creates neither experiment nor run.
- confidence: high
- blast radius: behavior
- status: agent

### D75: Bounding the import wait
- options: A) wait with the shared 5 s poll interval (D54) under a 30-minute deadline derived from the caller's ctx (reference `_IMPORT_EVALUATION_SET_TIMEOUT_SECONDS`); a timeout is an `*Error` wrapping `context.DeadlineExceeded` B) caller's ctx only, no cap (as `Operation.Wait`, D54) C) `WithImportTimeout` option
- pick: A — why: the cap is a reference default inside a hidden "SDK does it for you" step (skill: never invent or drop business logic), and the caller's ctx still wins when shorter; C adds API the reference does not have. As in the reference, a timed-out import keeps running server-side and may still create a set.
- confidence: med
- blast radius: behavior
- status: agent

### D76: Reporting items that failed to import
- options: A) `slog.Warn` on `slog.Default()` with failedItemCount, the set and partialFailures, then run on the imported tasks (reference: `logger.warning`) B) silent (precedent D32/S14: the reference's logged warnings were dropped) C) expose the import operation on the returned run (new public field)
- pick: A — why: a run silently evaluating fewer tasks than the dataset has is easy to miss, and the reference surfaces it; slog is stdlib and callers control it via `slog.SetDefault`. This is the package's first log line; B is the conservative alternative if libraries logging is unwanted. The reference's info-level "Imported Harbor dataset ..." message is not ported (Python's default level hides it).
- confidence: low
- blast radius: behavior
- status: agent — needs-human

### D77: Per-call HTTP options and body extras on the import requests
- options: A) nothing to forward: Go has no per-call HTTP options (D44), client-level HTTPOptions apply to all three requests already; the run's WithRaw hooks are applied only to the run request, never to the import or its polls B) also apply WithRaw hooks to the import body
- pick: A — why: oracle `test_create_evaluation_run_does_not_send_extra_body_to_import` (extra_body holds CreateEvaluationRun fields, so the import must not get it); WithRaw is Go's per-call body escape hatch (D46), the same role. The import body is built internally, so WithoutValidation does not affect it.
- confidence: high
- blast radius: behavior
- status: agent

## Q. Sync 4019ef60f (Harbor task and error fields on evaluation item results)

### D78: Typed or Raw-only Harbor task on evaluation results
- options: A) new `HarborTask{Dataset, Task, GCSURI}` type and `ItemResultPayload.HarborTask *HarborTask`, decoded from camel or snake keys B) keep HarborTask untyped per D49 (`map[string]any` field on ItemResultPayload) C) don't expose it
- pick: A — why: D49 relied on Raw() as the escape hatch, but the result payload is read from Cloud Storage and is not in `EvaluationItem.Raw()` (D35), so B/C would leave the field unreachable or untyped with no fallback (R14); the reference oracle (`test_get_evaluation_item_reads_harbor_result_from_gcs`) asserts the typed parse, as D68 did for the run config. Three plain strings, no genai types (R24). Output only, so no pre-send checks (the "Required." docs on dataset/task describe the server resource). Not done here: the existing `EvaluationItem.harbor_task` (HARBOR_TASK items, older reference field) stays Raw-only; typing it now would be easy with this type, but it is not part of this commit.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

### D79: Shape of the new error fields on candidate results/responses
- options: A) `Error *Status` on `CandidateResult` and `CandidateResponse` (nil = no error) B) `map[string]any` C) also an `Err() error` accessor
- pick: A — why: `EvaluationItem.Error` already maps google.rpc.Status to `*Status` (D45/D47 precedent), and a pointer keeps "no error" distinct; `Score` stays nil when the metric failed (reference: "Set instead of `score`"). C adds API the reference doesn't have. `CandidateResponse` is only decoded (from GCS payloads), so the field never goes on the wire from Go.
- confidence: high
- blast radius: public-api
- status: agent

## R. Sync 981e63eb7 (Harbor rewards in the results of get_evaluation_run)

### D80: Port the Harbor reward aggregates of the evaluation result?
- options: A) no code change: the logic lives only in the reference's client-side EvaluationResult conversion (`include_evaluation_items`), which Go skips (D16, D36); Go already exposes every input unchanged: `Run.Results.SummaryMetrics` holds `<candidate>/harbor` (dataset metric object, e.g. `{"mean":0.5}`) and `<candidate>/harbor_failed_items`, and `ResultItems[].Result` holds `harbor/<reward>` scores, `HarborTask` (D78) and both error levels (D79) B) add a Harbor-only typed helper (e.g. `Run.HarborSummary()` returning mean, population stdev, failed count per candidate/reward) C) port the whole EvaluationResult (summary metrics + per-case metric results) as a typed Go result
- pick: A — why: the feature is presentation of an object Go does not have; B would be the first piece of the EvaluationResult in Go and its meaning (stdev over all Harbor items with 0 for missing rewards, a single-key dataset metric read as the only reward, `harbor` → `harbor_result` renaming only on Harbor items, candidate error over item error) is easy to copy wrongly without the rest of the conversion; C is a D36 revisit, not a sync. Pinned by `TestRunsGetHarborSummaryMetricsStayWireForm`. Cost: Go callers wanting the reference's numbers must recompute the stdev themselves.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (bcefa4f2d): the reference fixed that stdev; still no Go code change under A. Callers who recompute it should follow the current rule in S22. The items it newly counts (no readable result) stay in `ResultItems`, pinned by `TestRunsGetHarborKeepsUnreadResultItems`.
- note (1c7263ac9): two more fixes in that conversion; still no Go code change under A. The candidate error now wins over the item error only when it has a message; otherwise the item error is shown. Harbor aggregates are now sorted by metric name, then candidate (compared as `<candidate>/`, so `agent-v2` comes before `agent`), and still come before the other metrics. Go does not merge the errors (both stay reachable, pinned by `TestRunsGetHarborKeepsItemAndCandidateErrors`), and `SummaryMetrics` is a map with no order.

## S. Sync dc2ec5ef8 (predefined metrics default to their latest versions)

### D81: Follow the new unversioned defaults for every catalog metric
- options: A) follow the reference: drop all pins, unversioned `Predefined(X)` (and plain names like "general_quality") resolve to METRIC_LATEST_SPEC_NAME (17 entries, 3 new: multi_turn_task_success, multi_turn_tool_use_quality, multi_turn_trajectory_quality); `WithVersion` pins any earlier version B) keep Go's v1/v2 pins for existing callers and document WithVersion for the latest
- pick: A — why: same reasoning as D66 (defaults are reference business logic; the commit is a deliberate default change whose migration is "pin a version"); oracles TestPrebuiltMetricLatestVersion, test_predefined_property_accepts_explicit_version, test_earlier_version_can_be_pinned, test_grounding_resolves_to_latest. No API change (same constants, same option); every Go caller that relied on the default silently gets a different judge spec, exactly as reference users do. Explicit full spec names and WithVersion are unaffected. Loss-analysis metric names derived from Predefined metrics (D29) follow the new default too.
- confidence: high
- blast radius: behavior
- status: agent

### D82: Region availability of the latest judges
- options: A) change nothing beyond docs: the catalog doc comment says the latest judges are served from us/eu and names WithCrossRegionModel / WithVersion as the remedies; the server reports the error B) pre-send check: unversioned Predefined metric + client location not us/eu/global and no WithCrossRegionModel → error C) silently set allowCrossRegionModel when a latest-version metric is used outside us/eu D) resolve to the earlier (v2/v1) spec outside us/eu
- pick: A — why: the reference only documents the constraint (commit body, METRIC_LATEST_SPEC_NAME comment) and has no client-side check; B would encode a server-side region list that can change and is not stated as a hard API limit (R19 covers documented limits, but here the remedy is a flag the server honours, so the server is the authority); C/D invent business logic. Cost: with a regional client (e.g. us-central1, this package's test default) an unversioned metric now fails at the server instead of working, for Score and Runs.Create alike. Note `WithCrossRegionModel` is accepted only by Runs.Create and Score, which are the only calls that send predefined metrics.
- confidence: med
- blast radius: behavior
- status: agent — needs-human

## Sync c96a4e6e3 (encryption spec when overwriting an evaluation set)

### D83: How to pass the encryption spec an overwrite must match
- options: A) accept the existing `WithEncryptionKey` in Sets.ImportHarbor, with or without WithOverwrite, and leave the match to the server B) accept it only together with WithOverwrite C) docs only, the key goes through WithRaw D) A plus fetching the set first to check or fill in its key
- pick: A — why: the enum doc now says `evaluation_set.encryption_spec` must match the existing set's (unset if it has none), so without the option an encrypted set could not be overwritten except via WithRaw; no new identifier is needed. The field is equally valid on a new set (Runs.Create already sends it on its hidden Harbor import, D73), so B would be an artificial limit. D adds a request the reference does not make. Sent as `encryption_spec.kms_key_name` inside `evaluationSet` (D15). Sets.Import still does not take the option: this commit does not concern it.
- confidence: med
- blast radius: public-api
- status: agent — needs-human

## Surprises (reference behavior worth a look)

- **S1** `_CustomCodeExecutionSpec_to_vertex` maps `remote_custom_function` to the snake key `evaluation_function` while `evaluation_function` becomes `evaluationFunction`. Mirrored.
- **S2** `_EvaluationInstance_to_vertex` sends `agent_data` as `agent_eval_data`; `_RubricBasedMetricSpec_to_vertex` nests `inline_rubrics` as `inline_rubrics.rubrics`. Mirrored.
- **S3** `create_evaluation_metric(metric=RubricMetric.X)` always raises: `t_metric_for_registry` has no predefined branch.
- **S4** (obsolete since dc2ec5ef8, see S23) `METRIC_LATEST_SPEC_NAME` is unreachable through RubricMetric: every name in it has a property pinned to v1/v2, although its comment says unversioned → latest. The tests confirm pinning. (0baa7b2d3: FINAL_RESPONSE_QUALITY is now the one exception that reaches it.)
- **S5** `_validate_managed_agent_metrics` reads `.name` of lazy RubricMetric objects (`"SAFETY"`), so every RubricMetric is rejected for Gemini Agents. See D28.
- **S6** `:evaluateInstances` is a relative path, so the URL is `.../locations/{l}/:evaluateInstances` (with a slash). The recorded replays imply the backend accepts it.
- **S7** evaluateInstances bodies carry `"metric_spec_parameters": null`.
- **S8** `get_evaluation_item` replaces the payload with an empty object when the GCS read fails, so "no payload" and "empty payload" look the same.
- **S9** Name stripping (`name.split("/")[-1]`) re-homes cross-project/location names into the client's project.
- **S10** delete_evaluation_set/metric discard the operation while delete_evaluation_experiment returns it.
- **S11** `genai.APIError` holds a slice, so `==`/errors.Is on it panics at run time.
- **S12** LossAnalysisConfig.candidate is documented "Required." but the reference sends None when it cannot infer one.
- **S13** `t_metrics` emits `exact_match_spec`, which is not a UnifiedMetric field, so an exact_match Metric fails inside create_evaluation_run.
- **S14** `_get_default_prompt_template` runs for agent-only inference configs too and does network calls per candidate; errors are swallowed.
- **S15** (bbeab40a5) `HarborDataset.gcs_uri` is Optional and `import_mode` is never checked client-side against the source, although the docs say OVERWRITE is Harbor-only; the reference also does not reject `evaluation_set` fields that OVERWRITE ignores. Go checks both (D58, D60).
- **S17** (41d1c1610) Before this commit the reference sent the whole `agentRunConfig` with snake_case keys (`agent_engine`, `session_input.state`) so `state` never reached the API field `session_state` (the commit subject calls this a fix; whether the server rejected or ignored it is not recorded); auto-built agent configs were affected only in key casing, which the API accepts. Now the keys are camelCase but the nested user-simulator and Gemini-agent values still go out snake_case (mixed casing within one object).
- **S16** (5f33314b8) `get_import_evaluation_set_operation` accepts any operation name and does not check that it is an import: a delete operation's name decodes into an ImportEvaluationSetOperation with `response` None. Go behaves the same (`ImportedSet` ok=false). The reference's replay helper caps polling at 60 × 5 s; Go's `Wait` has no cap and relies on ctx (D54, unchanged).
- **S18** (b552013dc) The reference's eval retry set (408, 409, 429, 499, 500, 502, 503, 504, 529) differs from core's default HTTP retry set (408, 429, 500, 502, 503, 504, 529): 409 Aborted and 499 Cancelled are retried only by the eval helpers. Irrelevant in-slice (D67), but worth knowing if client-side evaluate is ever ported.
- **S20** (bcdfd1c46) Harbor agent-model expansion always uses the `global` location, not the client location (all supported models serve from `global`), and it accepts names the inference-model expansion (D31) would reject; unrecognized names go out unchanged. `metrics` became optional, but the service still requires metrics for a BigQuery source, which neither SDK checks.
- **S19** (b9fe3278f; the service-account half was fixed upstream in bcdfd1c46) The docs require `service_account` on any run whose inference config sets `harbor_run_config`, but the reference's create-run request converter (and `create_evaluation_run` signature) has no `service_account`: it is read from responses only. Through the reference SDK a Harbor run can only be created by bypassing the converter. Go adds `WithServiceAccount` (D69). Also, `harbor_run_config` is copied as is, so its nested keys go out snake_case (D15) and the response side needed a special strip of unknown keys inside the `inference_configs` dict values; Go's decoder ignores unknown fields natively.
- **S21** (39cecd9c2) In the reference only Harbor configs and managed-agent metrics are checked before the Harbor import; metric resolution, loss-config candidate inference, inference-model normalization and experiment auto-creation all happen after it, so their errors leave an orphaned evaluation set (Go checks first, D74). The "Set only one of" check exists only in the Harbor branch: `evaluation_set` + `bigquery_request_set` together is still not checked client-side. `failedItemCount` arrives as an int64 string and is parsed with `int(...)`.
- **S22** (981e63eb7) Harbor stdev in the reference: a single-key dataset metric (`{"mean":x}`) takes each task's *first* reward value whatever its name, a task with no reward (failed, missing candidate) counts as 0, and items without a Harbor task are ignored, while `mean_score` is Harbor's own value, so the SDK cannot check that its stdev covers the same tasks as the mean. Summary metric keys are split on the *last* `/`, so a candidate name containing `/` still works; `harbor_failed_items` is truncated with `int(...)`. Updated by bcefa4f2d: the first-reward rule now applies only when the single key is a built-in type (`mean`, `max`, `min`, `sum`) and the tasks have at most one reward name; otherwise a key has a stdev only if it is a reward name (custom metric keys such as `pass@1` have none). Items with no result (e.g. an unreadable result file) now count as tasks with no reward, and there is no stdev at all when more tasks have no reward than `harbor_failed_items` counts. That last check catches unread scored tasks, but only by count, not by task.
- **S23** (dc2ec5ef8) Before this commit every RubricMetric property passed an explicit v1/v2, so METRIC_LATEST_SPEC_NAME was reachable only via plain string names (S4). Now properties and strings agree on "latest", so S4 no longer applies. The latest judges are documented as us/eu-only, yet nothing client-side checks the location (D82). The client-side tool-use warning for `tool_use_quality` now fires for every version (prefix match), not just v1; that handler belongs to the out-of-slice client-side evaluate (D17).
