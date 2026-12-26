# Inventory (slice 1, reference 10e9927)

Every operation below is Vertex-only in the reference ("only supported in
Gemini Enterprise Agent Platform mode"). Paths are relative to
`{api_version}/projects/{p}/locations/{l}/` unless they start with `projects/`.

## Operations

- create_evaluation_set: POST `evaluationSets`; converter _CreateEvaluationSetParameters_to_vertex; returns EvaluationSet
- get_evaluation_set (strips name to ID): GET `evaluationSets/{name}`; converter _GetEvaluationSetParameters_to_vertex; returns EvaluationSet
- list_evaluation_sets: GET `evaluationSets?pageSize&pageToken&filter&orderBy`; converter _ListEvaluationSetsConfig_to_vertex; returns ListEvaluationSetsResponse
- delete_evaluation_set (strips; returns None): DELETE `evaluationSets/{name}`; converter _DeleteEvaluationSetParameters_to_vertex; returns DeleteEvaluationSetOperation (discarded)
- import_evaluation_set (LRO, not polled): POST `evaluationSets:import`; converter _ImportEvaluationSetParameters_to_vertex; returns ImportEvaluationSetOperation
- get_import_evaluation_set_operation (5f33314b8): GET `{operation_name}` (verbatim); converter _GetImportEvaluationSetOperationParameters_to_vertex; returns ImportEvaluationSetOperation; Vertex-only
- create_evaluation_item: POST `evaluationItems`; converter _CreateEvaluationItemParameters_to_vertex; returns EvaluationItem
- get_evaluation_item (strips; hydrates from GCS): GET `evaluationItems/{name}`; converter _GetEvaluationItemParameters_to_vertex; returns EvaluationItem
- create_evaluation_run (handwritten wrapper): POST `evaluationRuns`; converter _CreateEvaluationRunParameters_to_vertex; returns EvaluationRun (_EvaluationRun_from_vertex)
- get_evaluation_run (strips; optional item conversion): GET `evaluationRuns/{name}`; converter _GetEvaluationRunParameters_to_vertex; returns EvaluationRun
- create_evaluation_experiment: POST `evaluationExperiments`; converter _CreateEvaluationExperimentParameters_to_vertex; returns EvaluationExperiment
- get_evaluation_experiment: GET `{name}`; converter _GetEvaluationExperimentParameters_to_vertex; returns EvaluationExperiment
- list_evaluation_experiments: GET `evaluationExperiments?...`; converter _ListEvaluationExperimentsConfig_to_vertex; returns ListEvaluationExperimentsResponse
- update_evaluation_experiment: PATCH `{name}?updateMask=`; converter _UpdateEvaluationExperimentConfig_to_vertex (fields go to body); returns EvaluationExperiment
- delete_evaluation_experiment: DELETE `{name}`; converter _DeleteEvaluationExperimentParameters_to_vertex; returns DeleteEvaluationExperimentOperation
- create_evaluation_metric (returns name str): POST `evaluationMetrics`; converter _CreateEvaluationMetricParameters_to_vertex + t_metric_for_registry; returns EvaluationMetric (_EvaluationMetric_from_vertex)
- get_evaluation_metric: GET `{evaluation_metric}`; converter _GetEvaluationMetricParameters_to_vertex; returns EvaluationMetric
- list_evaluation_metrics: GET `evaluationMetrics?...`; converter _ListEvaluationMetricsConfig_to_vertex; returns ListEvaluationMetricsResponse
- delete_evaluation_metric (returns None): DELETE `{evaluation_metric}`; converter _DeleteEvaluationMetricParameters_to_vertex; returns DeleteEvaluationMetricOperation (discarded)
- evaluate_instances: POST `:evaluateInstances`; converter _EvaluateInstancesRequestParameters_to_vertex + t_metrics + t_metric_sources; returns EvaluateInstancesResponse
- (LRO poll, from _poll_operation): GET `{operation.name}`; converter —; returns operation

## Handwritten logic in scope

- create_evaluation_run: exclusivity checks; auto inference config from
  agent/agent_info (DEFAULT_CANDIDATE_NAME "candidate-1", user simulator
  max_turn default 5, Gemini Agent vs Agent Engine); managed-agent metric
  check; metric resolution (_resolve_evaluation_run_metrics,
  _prebuilt_evaluation_run_metric, t_metrics); loss configs
  (_resolve_eval_run_loss_configs, _resolve_metric_name); red teaming
  (_resolve_red_teaming_config); _resolve_inference_configs (agent configs,
  _normalize_inference_model_name, _get_default_prompt_template);
  _add_evaluation_run_labels; display name fallback (`evaluation_run_{uuid4}`);
  experiment auto-creation (`SDK Experiment {M/D/YYYY, H:MM:SS AM}`).
- get_evaluation_item: GCS hydration (_convert_gcs_to_evaluation_item_*).
- get_evaluation_run(include_evaluation_items): fetch set + items, then pandas
  conversion (_convert_evaluation_run_results).
- Predefined catalog: LazyLoadedPrebuiltMetric / PrebuiltMetricLoader
  (RubricMetric), SUPPORTED_PREDEFINED_METRICS, METRIC_LATEST_SPEC_NAME.
- create_evaluation_metric: resolve RubricMetric, display_name fallback.

## Request types and unions (oneOf)

- EvaluationRunDataSource: `evaluation_set` | `bigquery_request_set` | `harbor_dataset`
  (39cecd9c2: SDK-only, never sent; create_evaluation_run imports it into a new
  set, waits up to 30 min, and runs on that set) (+ SDK-only EvaluationDataset
  input, converted via pandas + GCS upload).
- EvaluationRunPromptTemplate: `prompt_template` | `gcs_uri` ("Only one ... If
  both are provided, an error will be raised").
- Import source: `gcs_source` | `inline_source` | `cloud_trace_source` | `harbor_dataset` (bbeab40a5)
- Import mode (enum, bbeab40a5): IMPORT_MODE_UNSPECIFIED (create new set) | OVERWRITE (replace items of `evaluation_set.name`; Harbor sets only; c96a4e6e3: `evaluation_set.encryption_spec` must match that set, other fields ignored)
  (exactly one, checked by the reference).
- EvaluateInstancesRequest input: bleu | exact_match | rouge | pointwise |
  pairwise | tool_call_valid | tool_name_match | tool_parameter_key_match |
  tool_parameter_kv_match | rubric_based | (metrics + instance) |
  (metric_sources + instance).
- UnifiedMetric: bleu_spec | rouge_spec | pointwise_metric_spec |
  llm_based_metric_spec | custom_code_execution_spec | predefined_metric_spec
  | computation_based_metric_spec | step_based_llm_metric_spec.
- Metric (SDK): API predefined | LLMMetric | CodeExecutionMetric |
  StepBasedLLMMetric | registered (metric_resource_name) | lazy RubricMetric.
- InstanceData: `text` | `contents`. PointwiseMetricInstance /
  RubricBasedMetricInstance: `json_instance` | `content_map_instance` (|
  `rubric_enhanced_contents`).
- AgentDataPreprocessor: `filter_config` | `code_config` (exactly one).
- ImportEvaluationSetOperation / Delete*Operation: name, metadata, done, error; ImportEvaluationSetOperation also `response: ImportEvaluationSetResponse{evaluation_set}` (set on success, 5f33314b8).

## Required fields

- create_evaluation_set: evaluation_items. create_evaluation_item:
  evaluation_item_type, gcs_uri. import: evaluation_set, exactly one
  source; gcs_destination required unless the source is harbor_dataset, and
  forbidden with it (bbeab40a5). create_evaluation_run: dataset, dest, metrics. get/delete/update:
  name ("name cannot be empty" for sets/items/runs).
- LossAnalysisConfig.metric, .candidate ("Required."; oracle allows candidate
  None). InteractionsDataSource.interaction ("Required by the backend").
- BleuInstance/RougeInstance/... prediction and reference ("Required"),
  instances ("Required. Repeated"), metric_spec ("Required").
- Rubric.rubric_id, content ("Required").

## Documented limits

- LLMMetric.judge_model_sampling_count: 1..32.
- LLMMetric.prompt_template: non-empty, not blank.
- Metric.name: non-empty (lower-cased by the validator).
- CodeExecutionMetric.custom_function must contain `def evaluate`.
- StepBasedLLMMetric: step_id `[a-z][a-z0-9_]*`, unique, prompt_template
  required, at least one step.
- inline_source: "small payloads (< 4MB)".
- evaluate_instances metrics: "only support evaluating a single metric".
- judge_model_step_configs keys: intent_extraction, rubric_generation,
  rubric_validation.
- UserSimulatorConfig.max_turn default 5 (SDK).
- SessionInput: user_id, state (wire `sessionState`); app_name local-only, never sent (41d1c1610).
- (b9fe3278f) EvaluationRunInferenceConfig.harbor_run_config {coding_agent{agent, agent_model, agent_model_config (GenerationConfig: only thinking_config.thinking_level supported; empty config for models without a thinking level)}, batch_job_config{network_spec{enable_internet_access (default false), network, subnetwork}}, harbor_output_config (OutputConfig, "Required.")}; wire `harborRunConfig`, value passed through as is. If set, the run must set `service_account`.
- (b9fe3278f) EvaluationRun.service_account (response field `serviceAccount`); not in the create-run request converter.

## Mutually exclusive pairs

- agent_info vs inference_configs (create_evaluation_run).
- loss_analysis_metrics vs loss_analysis_configs.
- prompt_template vs gcs_uri (EvaluationRunPromptTemplate).
- gcs_source vs inline_source vs cloud_trace_source.
- interactions_data_source vs any other agent data source (EvaluationInstance).
- preprocessor.filter_config vs code_config.
- (out of slice) agent vs agent_info in generate_conversation_scenarios.

## Out of scope (not ported)

evaluate(), run_inference(), batch_evaluate(), generate_rubrics(),
generate_conversation_scenarios(), _generate_user_scenarios,
generate_loss_clusters(), visualization/show(), pandas, local ADK agents,
the AsyncEvals mirror.
- (4019ef60f) EvaluationItemResult.harbor_task (HarborTask{dataset, task, gcs_uri}, output only; set for results of runs over HARBOR_TASK items). CandidateResult.error and CandidateResponse.error (google.rpc.Status, output only; a failed metric sets error instead of score). Read via get_evaluation_item's GCS payload; nothing new is sent.
