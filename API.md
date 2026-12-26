# Public surface (one line each; rules that drove it)

## Client
- `NewClient(ctx, cfg *genai.ClientConfig, opts ...ClientOption) (*Client, error)` — R2, R15, R21 (core config held once; D2)
- `WithStorageBaseURL(url) ClientOption` — D35 (GCS payload reader endpoint)
- `Client{Sets, Items, Runs, Experiments, Metrics}` — R17 (no stutter), D3
- `(*Client).Score(ctx, in ScoreInput, opts ...Option) (*ScoreResult, error)` — R3 (domain verb for evaluate_instances), R4 (input union), D4
- `Error{Op, Field, Msg, Status, Err}`, `Error()`, `Unwrap()` — R23
- `Status{Code, Message, Details}`

## Options (one type, checked per call before sending; D5)
- `Option`; `WithDisplayName`, `WithDescription`, `WithLabels`, `WithMetadata`, `WithMergeStrategy`, `WithUpdateMask`, `WithEncryptionKey` — R1
- `WithPageSize`, `WithPageToken`, `WithFilter`, `WithOrderBy` — R1
- `WithCrossRegionModel`, `WithAutorater` — R1
- `WithExperiment`, `WithAgent`, `WithAgentInfo`, `WithUserSimulator`, `WithInferenceConfig`, `WithLossAnalysisMetrics`, `WithLossAnalysisConfigs`, `WithRedTeaming` — R1, R6 (exclusive pairs fail before sending)
- `WithResultItems` — D36
- `WithRaw(func(body map[string]any))`, `WithoutValidation()` — R14, R22

## Pages and operations
- `Page[T]{Items, NextPageToken}`, `Next(ctx)`, `All(ctx) iter.Seq2[*T, error]`, `ErrPageDone` — R2, D9 (genai Page precedent)
- `Operation{Name, Done, Metadata, Error, Response}`, `Poll(ctx) (bool, error)`, `Wait(ctx) (*Operation, error)`, `Raw()` — R20, D7, D8
- `(*Operation).ImportedSet() (name string, ok bool)` — R11, R12; D62

## Evaluation sets
- `(*Sets).Create(ctx, items []string, opts...) (*EvaluationSet, error)` — R1, R2
- `(*Sets).Get(ctx, name, opts...) (*EvaluationSet, error)` — D11
- `(*Sets).List(ctx, opts...) (*Page[EvaluationSet], error)` — D9, D10
- `(*Sets).Delete(ctx, name, opts...) (*Operation, error)` — R20, D7
- `(*Sets).Import(ctx, src ImportSource, dest string, opts...) (*Operation, error)` — R1, R4, R20, R22
- `(*Sets).ImportHarbor(ctx, gcsURI string, opts...) (*Operation, error)` — R5 (no dest for Harbor), R19, R20, R22; D57
- `(*Sets).GetImportOperation(ctx, operationName string, opts...) (*Operation, error)` — R2, R20; D61, D63
- `WithOverwrite(setName string) Option` (Sets.ImportHarbor only; import mode OVERWRITE; `WithEncryptionKey` must match the set's key) — R1, R6, R19; D58, D83
- `ImportSource`; `ImportFromGCS(uri, ImportSchema)`, `ImportInline([]byte, ImportSchema)`, `ImportFromCloudTrace(project, traceIDs, sessionIDs)` — R4, R5, R7 (4MB)
- `ImportSchema{DataFormat, DataFormatVersion}`
- `EvaluationSet{...}`, `Raw()`; `EncryptionSpec{KMSKeyName}` — R11, R14

## Evaluation items
- `(*Items).Create(ctx, ItemType, gcsURI string, opts...) (*EvaluationItem, error)` — R1, R19 (no HARBOR_TASK)
- `(*Items).Get(ctx, name, opts...) (*EvaluationItem, error)` — D35 (GCS payload)
- `ItemType` (`ItemRequest`, `ItemResult`, `ItemHarborTask`)
- `EvaluationItem{..., Request, Result}`, `Raw()`, `PayloadErr()` — R11, R14, D35
- `ItemRequestPayload`, `Prompt`, `CandidateResponse`, `ItemResultPayload`, `CandidateResult`, `RubricVerdict`, `Rubric` — D47
- `ItemResultPayload.HarborTask *HarborTask{Dataset, Task, GCSURI}` — D78 (4019ef60f)
- `CandidateResult.Error`, `CandidateResponse.Error` (`*Status`, output only) — D79 (4019ef60f)

## Evaluation runs
- `(*Runs).Create(ctx, data DataSource, dest string, metrics []Metric, opts...) (*EvaluationRun, error)` — R1, R2, D18, D30–D34
- `(*Runs).Get(ctx, name, opts...) (*EvaluationRun, error)` — D11, D36
- `DataSource`; `FromEvaluationSet(name)`, `FromBigQuery(uri, BigQueryColumns)`, `FromHarborDataset(gcsURI)`; `EvaluationSet() (string, bool)`, `BigQuery() (string, BigQueryColumns, bool)`, `HarborDataset() (string, bool)` — R4, R12, D19, D73 (Runs.Create imports a Harbor dataset into a new set first and waits: D74–D77)
- `BigQueryColumns`, `Sampling`
- `PromptTemplate`; `InlineTemplate(t)`, `TemplateFromGCS(uri)`; `Inline()`, `GCSURI()` — R4, R12, D20
- `InferenceConfig`, `AgentRunConfig`, `UserSimulatorConfig`, `AgentInfo`, `AgentConfig` — D48
- `SessionInput{UserID, State}` (`AgentRunConfig.SessionInput`; wire `sessionInput{userId, sessionState}`, no app_name) — D64, D65
- `HarborRunConfig{CodingAgent, BatchJob, OutputURIPrefix}` (`InferenceConfig.HarborRun`), `HarborCodingAgent{Agent, Model, ModelConfig}`, `HarborModelConfig{ThinkingLevel}`, `HarborBatchJobConfig{Network}`, `NetworkSpec{EnableInternetAccess, Network, Subnetwork}` — D68, D70; Runs.Create fills Harbor defaults on a copy (short agent model, empty model config, output = dest) — D71
- `WithServiceAccount(email)` (Runs.Create; required with HarborRun, checked before sending) — R19, D69
- `LossAnalysisConfig`, `RedTeamingConfig`, `VulnerableTool`
- `EvaluationRun{..., DataSource, Results, InferenceConfigs, ServiceAccount, ResultItems}`, `Raw()`, `Done()`; `RunResults`; `RunState` — R11, R14

## Experiments
- `(*Experiments).Create(ctx, opts...)`, `Get(ctx, name, opts...)`, `List(ctx, opts...)`, `Update(ctx, name, opts...)`, `Delete(ctx, name, opts...) (*Operation, error)` — R1, R2, D12
- `EvaluationExperiment{...}`, `Raw()`; `MergeStrategy` (`MergeSequentialHistory`, `MergeSharedResultSet`)

## Registered metrics
- `(*Metrics).Create(ctx, m Metric, opts...) (*EvaluationMetric, error)` — D6, D24, D25
- `(*Metrics).Get`, `List`, `Delete (*Operation, error)` — D12
- `EvaluationMetric{...}`, `Raw()`

## Metrics (inputs) and catalog
- `Metric`; `Predefined(name, ...SpecOption)`, `LLM(name, template, ...SpecOption)`, `CodeExecution(name, fn)`, `Registered(name, resourceName)`, `RunMetric(name, config)` — R4, R5, R7, D21, D23
- `Name()`, `SpecName() (string, bool)` — R12
- catalog constants `GeneralQuality` … `GeckoText2Video` — D22
- `SpecOption`; `WithVersion`, `WithSpecParameters`, `WithStepJudge` (Predefined); `WithJudgeModel`, `WithJudgeSystemInstruction`, `WithJudgeGenerationConfig`, `WithJudgeSamplingCount`, `WithRubricGroup`, `WithRawOutput`, `WithResultParser` (LLM) — R1, R7
- `AutoraterConfig{Model, SamplingCount, GenerationConfig}`

## Score (evaluate_instances)
- `ScoreInput`; `ExactMatch(...Pair)`, `BLEU(BLEUSpec, ...Pair)`, `ROUGE(ROUGESpec, ...Pair)`, `ToolCallValid`, `ToolNameMatch`, `ToolParameterKeyMatch`, `ToolParameterKVMatch(strict, ...Pair)`, `Pointwise(template, json)`, `Pairwise(template, json)`, `RubricBased(RubricSpec, json)`, `MetricInstance(Instance, Metric)` — R4, R5, R7, D37, D38
- `Pair`, `BLEUSpec`, `ROUGESpec`, `RubricSpec`, `Instance`, `InteractionSource` — R6 (interaction vs agent data), D39
- `ScoreResult{MetricResults}`, `Score()`, `Scores()`, `Explanation()`, `PairwiseChoice()`, `Raw()`; `MetricResult` — R11, R12, D40
