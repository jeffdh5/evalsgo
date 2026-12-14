package evalsgo

import (
	"sort"
	"strings"
)

type metricKind int

const (
	kindPredefined metricKind = iota + 1
	kindLLM
	kindCode
	kindRegistered
	kindRunConfig
)

func (k metricKind) String() string {
	switch k {
	case kindPredefined:
		return "Predefined"
	case kindLLM:
		return "LLM"
	case kindCode:
		return "CodeExecution"
	case kindRegistered:
		return "Registered"
	case kindRunConfig:
		return "RunMetric"
	}
	return "unknown"
}

// Metric is a metric used by Runs.Create, Score and Metrics.Create. Build it
// with one of the constructors: Predefined, LLM, CodeExecution, Registered or
// RunMetric. The zero value is invalid.
type Metric struct {
	kind metricKind
	name string

	// predefined
	version    string
	specParams map[string]any
	stepJudges map[string]AutoraterConfig

	// LLM
	promptTemplate    string
	systemInstruction string
	judgeModel        string
	judgeGenConfig    map[string]any
	samplingCount     int
	rubricGroup       string
	returnRawOutput   bool
	resultParser      string

	// code execution
	customFunction string

	// registered
	resourceName string

	// raw run metric
	runConfig map[string]any

	err error
}

// Name returns the metric name as given to the constructor (lower-cased for
// LLM, CodeExecution and Registered metrics, like the reference).
func (m Metric) Name() string { return m.name }

// SpecOption configures a metric built by Predefined or LLM. Each option
// documents which constructor accepts it; a mismatch is reported when the
// metric is used, before anything is sent.
type SpecOption struct {
	name  string
	kinds []metricKind
	apply func(*Metric)
}

// --- the predefined catalog (RubricMetric) ------------------------------------

// Names of the predefined (API-backed) metrics, for Predefined. Without
// WithVersion each resolves to its latest spec (e.g. general_quality_v3,
// safety_v4, final_response_match_v4). The latest judges are served from the
// us and eu multi-region endpoints; from other locations use
// WithCrossRegionModel or pin an earlier version, e.g. WithVersion("v1").
const (
	GeneralQuality             = "general_quality"
	TextQuality                = "text_quality"
	InstructionFollowing       = "instruction_following"
	Safety                     = "safety"
	MultiTurnGeneralQuality    = "multi_turn_general_quality"
	MultiTurnTextQuality       = "multi_turn_text_quality"
	MultiTurnToolUseQuality    = "multi_turn_tool_use_quality"
	MultiTurnTrajectoryQuality = "multi_turn_trajectory_quality"
	MultiTurnTaskSuccess       = "multi_turn_task_success"
	FinalResponseMatch         = "final_response_match"
	FinalResponseReferenceFree = "final_response_reference_free"
	FinalResponseQuality       = "final_response_quality"
	Hallucination              = "hallucination"
	Grounding                  = "grounding"
	ToolUseQuality             = "tool_use_quality"
	GeckoText2Image            = "gecko_text2image"
	GeckoText2Video            = "gecko_text2video"
)

// supportedPredefined mirrors SUPPORTED_PREDEFINED_METRICS.
var supportedPredefined = setOf(
	"general_quality_v1", "text_quality_v1", "instruction_following_v1", "grounding_v1",
	"safety_v1", "multi_turn_general_quality_v1", "multi_turn_text_quality_v1",
	"multi_turn_tool_use_quality_v1", "multi_turn_trajectory_quality_v1",
	"multi_turn_task_success_v1", "final_response_match_v2", "final_response_reference_free_v1",
	"final_response_quality_v1", "hallucination_v1", "tool_use_quality_v1",
	"gecko_text2image_v1", "gecko_text2video_v1",
	"general_quality_v2", "instruction_following_v2", "text_quality_v2", "grounding_v2",
	"hallucination_v2", "safety_v3", "multi_turn_general_quality_v2",
	"multi_turn_text_quality_v2", "tool_use_quality_v2", "final_response_quality_v2",
	"final_response_match_v3", "final_response_reference_free_v2", "gecko_text2image_v2",
	"gecko_text2video_v2",
	// Latest specs (upstream dc2ec5ef8).
	"general_quality_v3", "instruction_following_v3", "text_quality_v3", "grounding_v3",
	"hallucination_v3", "safety_v4", "multi_turn_general_quality_v3",
	"multi_turn_text_quality_v3", "multi_turn_task_success_v2", "multi_turn_tool_use_quality_v2",
	"multi_turn_trajectory_quality_v3", "tool_use_quality_v3", "final_response_quality_v3",
	"final_response_match_v4", "final_response_reference_free_v3", "gecko_text2image_v3",
	"gecko_text2video_v3",
)

// latestSpec mirrors METRIC_LATEST_SPEC_NAME: what a name without a version
// resolves to.
var latestSpec = map[string]string{
	GeneralQuality:             "general_quality_v3",
	InstructionFollowing:       "instruction_following_v3",
	TextQuality:                "text_quality_v3",
	Grounding:                  "grounding_v3",
	Hallucination:              "hallucination_v3",
	Safety:                     "safety_v4",
	MultiTurnGeneralQuality:    "multi_turn_general_quality_v3",
	MultiTurnTextQuality:       "multi_turn_text_quality_v3",
	MultiTurnTaskSuccess:       "multi_turn_task_success_v2",
	MultiTurnToolUseQuality:    "multi_turn_tool_use_quality_v2",
	MultiTurnTrajectoryQuality: "multi_turn_trajectory_quality_v3",
	ToolUseQuality:             "tool_use_quality_v3",
	FinalResponseQuality:       "final_response_quality_v3",
	FinalResponseMatch:         "final_response_match_v4",
	FinalResponseReferenceFree: "final_response_reference_free_v3",
	GeckoText2Image:            "gecko_text2image_v3",
	GeckoText2Video:            "gecko_text2video_v3",
}

// managedAgentMetrics are the metrics supported when the agent is a Gemini
// Agent resource.
var managedAgentMetrics = setOf(
	"safety_v1", "safety_v4",
	"final_response_quality_v1", "final_response_quality_v2", "final_response_quality_v3",
	"multi_turn_task_success_v1", "multi_turn_task_success_v2",
)

var judgeSteps = setOf("intent_extraction", "rubric_generation", "rubric_validation")

func setOf(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// Predefined returns an API-predefined metric (the reference's RubricMetric
// catalog). name is a catalog constant such as GeneralQuality, or a full
// spec name such as "general_quality_v2". The spec name is resolved when the
// metric is used; an unknown name or version is an error then.
// Accepts WithVersion, WithSpecParameters and WithStepJudge.
func Predefined(name string, opts ...SpecOption) Metric {
	m := Metric{kind: kindPredefined, name: name}
	if name == "" {
		m.err = invalid("Predefined", "name", "metric name cannot be empty")
	}
	m.applyOpts(opts)
	return m
}

// SpecName returns the API spec name a Predefined metric resolves to, e.g.
// "general_quality_v3". It returns "" and false for other metric kinds and
// for names that are not API-predefined metrics.
func (m Metric) SpecName() (string, bool) {
	if m.kind != kindPredefined {
		return "", false
	}
	s, ok := resolveSpec(m.name, m.version)
	return s, ok
}

func resolveSpec(name, version string) (string, bool) {
	base := strings.ToLower(name)
	if version != "" {
		cand := base + "_" + strings.ToLower(version)
		return cand, supportedPredefined[cand]
	}
	if s, ok := latestSpec[base]; ok {
		return s, true
	}
	if supportedPredefined[base+"_v1"] {
		return base + "_v1", true
	}
	if supportedPredefined[base] {
		return base, true
	}
	return "", false
}

// WithVersion pins the version of a Predefined metric, e.g. "v2".
func WithVersion(v string) SpecOption {
	return SpecOption{"WithVersion", []metricKind{kindPredefined}, func(m *Metric) { m.version = v }}
}

// WithSpecParameters sets steering parameters of a Predefined metric
// (metric_spec_parameters).
func WithSpecParameters(params map[string]any) SpecOption {
	return SpecOption{"WithSpecParameters", []metricKind{kindPredefined}, func(m *Metric) { m.specParams = params }}
}

// WithStepJudge overrides the judge of one step of a Predefined metric.
// step is "intent_extraction", "rubric_generation" or "rubric_validation".
func WithStepJudge(step string, cfg AutoraterConfig) SpecOption {
	return SpecOption{"WithStepJudge", []metricKind{kindPredefined}, func(m *Metric) {
		if !judgeSteps[step] {
			m.err = invalid("WithStepJudge", "step", "unknown step %q (want intent_extraction, rubric_generation or rubric_validation)", step)
			return
		}
		if m.stepJudges == nil {
			m.stepJudges = map[string]AutoraterConfig{}
		}
		m.stepJudges[step] = cfg
	}}
}

// LLM returns an LLM-as-a-judge metric. promptTemplate must not be blank.
// Accepts WithJudgeModel, WithJudgeSystemInstruction,
// WithJudgeGenerationConfig, WithJudgeSamplingCount, WithRubricGroup,
// WithRawOutput and WithResultParser.
func LLM(name, promptTemplate string, opts ...SpecOption) Metric {
	m := Metric{kind: kindLLM, name: strings.ToLower(name), promptTemplate: promptTemplate}
	switch {
	case name == "":
		m.err = invalid("LLM", "name", "metric name cannot be empty")
	case strings.TrimSpace(promptTemplate) == "":
		m.err = invalid("LLM", "promptTemplate", "prompt template cannot be empty")
	}
	m.applyOpts(opts)
	return m
}

// WithJudgeModel sets the judge model of an LLM metric.
func WithJudgeModel(model string) SpecOption {
	return SpecOption{"WithJudgeModel", []metricKind{kindLLM}, func(m *Metric) { m.judgeModel = model }}
}

// WithJudgeSystemInstruction sets the judge system instruction of an LLM
// metric.
func WithJudgeSystemInstruction(s string) SpecOption {
	return SpecOption{"WithJudgeSystemInstruction", []metricKind{kindLLM}, func(m *Metric) { m.systemInstruction = s }}
}

// WithJudgeGenerationConfig sets the judge generation config (temperature,
// top_k, ...) of an LLM metric, in wire form.
func WithJudgeGenerationConfig(cfg map[string]any) SpecOption {
	return SpecOption{"WithJudgeGenerationConfig", []metricKind{kindLLM}, func(m *Metric) { m.judgeGenConfig = cfg }}
}

// WithJudgeSamplingCount sets how many judge samples an LLM metric takes;
// it must be between 1 and 32.
func WithJudgeSamplingCount(n int) SpecOption {
	return SpecOption{"WithJudgeSamplingCount", []metricKind{kindLLM}, func(m *Metric) {
		if n < 1 || n > 32 {
			m.err = invalid("WithJudgeSamplingCount", "judge_model_sampling_count", "must be between 1 and 32, got %d", n)
			return
		}
		m.samplingCount = n
	}}
}

// WithRubricGroup names the rubric group (rubric_group_key) an LLM metric
// grades against.
func WithRubricGroup(name string) SpecOption {
	return SpecOption{"WithRubricGroup", []metricKind{kindLLM}, func(m *Metric) { m.rubricGroup = name }}
}

// WithRawOutput asks an LLM metric to return the raw judge output.
func WithRawOutput() SpecOption {
	return SpecOption{"WithRawOutput", []metricKind{kindLLM}, func(m *Metric) { m.returnRawOutput = true }}
}

// WithResultParser sets Python source of a parse_results function that
// parses the judge output of an LLM metric.
func WithResultParser(pythonSource string) SpecOption {
	return SpecOption{"WithResultParser", []metricKind{kindLLM}, func(m *Metric) { m.resultParser = pythonSource }}
}

// CodeExecution returns a metric computed by running Python code on the
// server. customFunction must define `def evaluate(instance)`.
func CodeExecution(name, customFunction string) Metric {
	m := Metric{kind: kindCode, name: strings.ToLower(name), customFunction: customFunction}
	switch {
	case name == "":
		m.err = invalid("CodeExecution", "name", "metric name cannot be empty")
	case customFunction == "":
		m.err = invalid("CodeExecution", "customFunction", "custom function cannot be empty")
	case !strings.Contains(customFunction, "def evaluate"):
		m.err = invalid("CodeExecution", "customFunction", "must contain a 'def evaluate(instance):' signature")
	}
	return m
}

// Registered returns a reference to a metric registered with
// Metrics.Create. resourceName has the form
// projects/{p}/locations/{l}/evaluationMetrics/{id}.
func Registered(name, resourceName string) Metric {
	m := Metric{kind: kindRegistered, name: strings.ToLower(name), resourceName: resourceName}
	switch {
	case name == "":
		m.err = invalid("Registered", "name", "metric name cannot be empty")
	case !metricResourceRE.MatchString(resourceName):
		m.err = invalid("Registered", "resourceName", "want projects/{p}/locations/{l}/evaluationMetrics/{id}, got %q", resourceName)
	}
	return m
}

// RunMetric is the escape hatch for evaluation-run metric configs this
// package does not model (for example computation-based metrics). config is
// a UnifiedMetric with snake_case top-level keys, e.g.
// {"computation_based_metric_spec": {"type": "EXACT_MATCH"}}. Only
// Runs.Create accepts it.
func RunMetric(name string, config map[string]any) Metric {
	m := Metric{kind: kindRunConfig, name: name, runConfig: config}
	if name == "" {
		m.err = invalid("RunMetric", "name", "metric name cannot be empty")
	}
	return m
}

func (m *Metric) applyOpts(opts []SpecOption) {
	for _, o := range opts {
		if o.apply == nil {
			continue
		}
		ok := false
		for _, k := range o.kinds {
			if k == m.kind {
				ok = true
			}
		}
		if !ok {
			if m.err == nil {
				m.err = invalid(m.kind.String(), o.name, "option is not supported by %s metrics", m.kind)
			}
			continue
		}
		o.apply(m)
	}
}

func (m Metric) check(op string) error {
	if m.kind == 0 {
		return invalid(op, "metric", "zero Metric value; use Predefined, LLM, CodeExecution, Registered or RunMetric")
	}
	if m.err != nil {
		return m.err
	}
	if m.kind == kindPredefined {
		if _, ok := m.SpecName(); !ok {
			return invalid(op, "metric", "%q (version %q) is not an API-predefined metric; GCS-backed prebuilt metrics are not supported by this package", m.name, m.version)
		}
	}
	return nil
}

// pyName is the name the reference's Metric object would carry.
func (m Metric) pyName() string {
	if m.kind == kindPredefined {
		s, _ := m.SpecName()
		return s
	}
	if m.kind == kindRunConfig {
		return m.name
	}
	return strings.ToLower(m.name)
}

// tMetrics mirrors _transformers.t_metrics for one metric. Null values are
// kept, as in the reference's evaluateInstances payload.
func (m Metric) tMetrics(op string) (map[string]any, error) {
	name := m.pyName()
	out := map[string]any{}
	switch {
	case name == "exact_match":
		out["exact_match_spec"] = map[string]any{}
	case name == "bleu":
		out["bleu_spec"] = map[string]any{}
	case strings.HasPrefix(name, "rouge"):
		out["rouge_spec"] = map[string]any{"rouge_type": strings.ReplaceAll(name, "_", "")}
	case supportedPredefined[name]:
		spec := map[string]any{"metric_spec_name": name, "metric_spec_parameters": nilIfEmpty(m.specParams)}
		if len(m.stepJudges) > 0 {
			spec["step_autorater_configs"] = stepJudgesWire(m.stepJudges)
		}
		out["predefined_metric_spec"] = spec
	case m.customFunction != "":
		out["custom_code_execution_spec"] = map[string]any{"evaluation_function": m.customFunction}
	case m.promptTemplate != "":
		spec := map[string]any{"metric_prompt_template": m.promptTemplate}
		if m.systemInstruction != "" {
			spec["system_instruction"] = m.systemInstruction
		}
		if m.rubricGroup != "" {
			spec["rubric_group_key"] = m.rubricGroup
		}
		if m.returnRawOutput {
			spec["custom_output_format_config"] = map[string]any{"return_raw_output": true}
		}
		if ac := m.judgeAutorater(); len(ac) > 0 {
			spec["judge_autorater_config"] = ac
		}
		if m.resultParser != "" {
			spec["result_parser_config"] = map[string]any{"custom_code_parser_config": map[string]any{"parsing_function": m.resultParser}}
		}
		out["llm_based_metric_spec"] = spec
	case m.resourceName != "":
		// registered metric: empty payload, like the reference
	default:
		return nil, invalid(op, "metric", "unsupported metric type or invalid metric name: %s", name)
	}
	return out, nil
}

func nilIfEmpty(m map[string]any) any {
	if m == nil {
		return nil
	}
	return m
}

func (m Metric) judgeAutorater() map[string]any {
	ac := map[string]any{}
	if m.judgeModel != "" {
		ac["autorater_model"] = m.judgeModel
	}
	if len(m.judgeGenConfig) > 0 {
		ac["generation_config"] = m.judgeGenConfig
	}
	if m.samplingCount != 0 {
		ac["sampling_count"] = m.samplingCount
	}
	return ac
}

func stepJudgesWire(s map[string]AutoraterConfig) map[string]any {
	out := map[string]any{}
	keys := make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out[k] = s[k].wire()
	}
	return out
}

// registryPayload mirrors t_metric_for_registry.
func (m Metric) registryPayload(op string) (map[string]any, error) {
	out := map[string]any{}
	switch {
	case m.customFunction != "":
		out["custom_code_execution_spec"] = map[string]any{"evaluation_function": m.customFunction}
	case m.promptTemplate != "" || m.rubricGroup != "":
		spec := map[string]any{}
		if m.promptTemplate != "" {
			spec["metric_prompt_template"] = m.promptTemplate
		}
		if m.systemInstruction != "" {
			spec["system_instruction"] = m.systemInstruction
		}
		if m.rubricGroup != "" {
			spec["rubric_group_key"] = m.rubricGroup
		}
		if ac := m.judgeAutorater(); len(ac) > 0 {
			spec["judge_autorater_config"] = ac
		}
		if m.resultParser != "" {
			spec["result_parser_config"] = map[string]any{"custom_code_parser_config": map[string]any{"parsing_function": m.resultParser}}
		}
		out["llm_based_metric_spec"] = spec
	default:
		return nil, invalid(op, "metric", "unsupported metric type: %s (only LLM and CodeExecution metrics can be registered)", m.pyName())
	}
	return out, nil
}

// unifiedKeys mirrors _UnifiedMetric_to_vertex.
var unifiedKeys = map[string]string{
	"bleu_spec":                     "bleuSpec",
	"rouge_spec":                    "rougeSpec",
	"pointwise_metric_spec":         "pointwiseMetricSpec",
	"llm_based_metric_spec":         "llmBasedMetricSpec",
	"custom_code_execution_spec":    "customCodeExecutionSpec",
	"predefined_metric_spec":        "predefinedMetricSpec",
	"computation_based_metric_spec": "computationBasedMetricSpec",
	"step_based_llm_metric_spec":    "stepBasedLlmMetricSpec",
}

func unifiedToVertex(op string, cfg map[string]any) (map[string]any, error) {
	out := map[string]any{}
	keys := make([]string, 0, len(cfg))
	for k := range cfg {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := dropNulls(cfg[k])
		if v == nil {
			continue
		}
		ck, ok := unifiedKeys[k]
		if !ok {
			return nil, invalid(op, "metric_config", "%q is not a UnifiedMetric field", k)
		}
		if k == "custom_code_execution_spec" {
			if inner, ok := v.(map[string]any); ok {
				v = customCodeToVertex(inner)
			}
		}
		out[ck] = v
	}
	return out, nil
}

// customCodeToVertex mirrors _CustomCodeExecutionSpec_to_vertex, including
// its remote_custom_function -> evaluation_function mapping.
func customCodeToVertex(in map[string]any) map[string]any {
	out := map[string]any{}
	if v, ok := in["evaluation_function"]; ok && v != nil {
		out["evaluationFunction"] = v
	}
	if v, ok := in["remote_custom_function"]; ok && v != nil {
		out["evaluation_function"] = v
	}
	if v, ok := in["code_execution_region"]; ok && v != nil {
		out["codeExecutionRegion"] = v
	}
	return out
}

// dropNulls removes nil values recursively (pydantic exclude_none).
func dropNulls(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, x := range t {
			if y := dropNulls(x); y != nil {
				out[k] = y
			}
		}
		return out
	case []any:
		out := make([]any, 0, len(t))
		for _, x := range t {
			if y := dropNulls(x); y != nil {
				out = append(out, y)
			}
		}
		return out
	default:
		return v
	}
}

// runMetricWire builds one entry of evaluationConfig.metrics.
func (m Metric) runMetricWire(op string) (map[string]any, error) {
	if err := m.check(op); err != nil {
		return nil, err
	}
	var cfg map[string]any
	out := map[string]any{"metric": m.pyName()}
	if m.kind == kindRunConfig {
		cfg = m.runConfig
	} else {
		p, err := m.tMetrics(op)
		if err != nil {
			return nil, err
		}
		cfg = p
	}
	if m.resourceName != "" {
		out["metricResourceName"] = m.resourceName
	}
	if len(cfg) > 0 {
		v, err := unifiedToVertex(op, cfg)
		if err != nil {
			return nil, err
		}
		out["metricConfig"] = v
	}
	return out, nil
}

// lossName mirrors _resolve_metric_name.
func (m Metric) lossName() string {
	if s, ok := m.SpecName(); ok {
		return s
	}
	return m.pyNameOrGiven()
}

func (m Metric) pyNameOrGiven() string {
	if n := m.pyName(); n != "" {
		return n
	}
	return m.name
}

// AutoraterConfig configures a judge model.
type AutoraterConfig struct {
	// Model is the judge model (autorater_model).
	Model string
	// SamplingCount is how many samples the judge takes.
	SamplingCount int
	// GenerationConfig is the judge generation config in wire form.
	GenerationConfig map[string]any
}

func (a AutoraterConfig) wire() map[string]any {
	m := map[string]any{}
	if a.Model != "" {
		m["autorater_model"] = a.Model
	}
	if a.SamplingCount != 0 {
		m["sampling_count"] = a.SamplingCount
	}
	if len(a.GenerationConfig) > 0 {
		m["generation_config"] = a.GenerationConfig
	}
	return m
}
