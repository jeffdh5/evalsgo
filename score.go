package evalsgo

import (
	"context"
	"encoding/json"
	"net/http"
)

// ScoreInput is the input of Client.Score (the reference's
// evaluate_instances): exactly one kind of evaluation. Build it with
// ExactMatch, BLEU, ROUGE, Pointwise, Pairwise, ToolCallValid,
// ToolNameMatch, ToolParameterKeyMatch, ToolParameterKVMatch, RubricBased or
// MetricInstance.
type ScoreInput struct {
	build func(op string) (map[string]any, error)
}

// Pair is one prediction/reference pair for computation-based scoring.
type Pair struct {
	Prediction string
	Reference  string
}

func examplesInput(key string, spec map[string]any, examples []Pair) ScoreInput {
	return ScoreInput{build: func(op string) (map[string]any, error) {
		if len(examples) == 0 {
			return nil, invalid(op, key+".instances", "at least one instance is required")
		}
		inst := make([]any, len(examples))
		for i, e := range examples {
			inst[i] = map[string]any{"prediction": e.Prediction, "reference": e.Reference}
		}
		return map[string]any{key: map[string]any{"instances": inst, "metric_spec": spec}}, nil
	}}
}

// ExactMatch scores exact matches of predictions against references.
func ExactMatch(examples ...Pair) ScoreInput {
	return examplesInput("exactMatchInput", map[string]any{}, examples)
}

// BLEUSpec configures BLEU scoring.
type BLEUSpec struct {
	UseEffectiveOrder bool
}

// BLEU scores predictions against references with BLEU.
func BLEU(spec BLEUSpec, examples ...Pair) ScoreInput {
	s := map[string]any{}
	if spec.UseEffectiveOrder {
		s["use_effective_order"] = true
	}
	return examplesInput("bleuInput", s, examples)
}

// ROUGESpec configures ROUGE scoring.
type ROUGESpec struct {
	// Type is e.g. "rougeL", "rouge1".
	Type           string
	UseStemmer     bool
	SplitSummaries bool
}

// ROUGE scores predictions against references with ROUGE.
func ROUGE(spec ROUGESpec, examples ...Pair) ScoreInput {
	s := map[string]any{}
	if spec.Type != "" {
		s["rouge_type"] = spec.Type
	}
	if spec.UseStemmer {
		s["use_stemmer"] = true
	}
	if spec.SplitSummaries {
		s["split_summaries"] = true
	}
	return examplesInput("rougeInput", s, examples)
}

// ToolCallValid checks that predicted tool calls are valid.
func ToolCallValid(examples ...Pair) ScoreInput {
	return examplesInput("toolCallValidInput", map[string]any{}, examples)
}

// ToolNameMatch checks predicted tool names against references.
func ToolNameMatch(examples ...Pair) ScoreInput {
	return examplesInput("toolNameMatchInput", map[string]any{}, examples)
}

// ToolParameterKeyMatch checks predicted tool parameter keys against
// references.
func ToolParameterKeyMatch(examples ...Pair) ScoreInput {
	return examplesInput("toolParameterKeyMatchInput", map[string]any{}, examples)
}

// ToolParameterKVMatch checks predicted tool parameter keys and values
// against references; strict asks for strict string matching of values.
func ToolParameterKVMatch(strict bool, examples ...Pair) ScoreInput {
	s := map[string]any{}
	if strict {
		s["use_strict_string_match"] = true
	}
	return examplesInput("toolParameterKvMatchInput", s, examples)
}

func jsonInstanceInput(key, template, instanceJSON string) ScoreInput {
	return ScoreInput{build: func(op string) (map[string]any, error) {
		if template == "" {
			return nil, invalid(op, key+".metric_spec.metric_prompt_template", "prompt template cannot be empty")
		}
		if !json.Valid([]byte(instanceJSON)) {
			return nil, invalid(op, key+".instance.json_instance", "not valid JSON")
		}
		return map[string]any{key: map[string]any{
			"instance":    map[string]any{"json_instance": instanceJSON},
			"metric_spec": map[string]any{"metric_prompt_template": template},
		}}, nil
	}}
}

// Pointwise scores one instance with a judge prompt template. instanceJSON
// is a JSON object of string fields that fill the template, e.g.
// {"prompt": "...", "response": "..."}; it is sent verbatim.
func Pointwise(promptTemplate, instanceJSON string) ScoreInput {
	return jsonInstanceInput("pointwiseMetricInput", promptTemplate, instanceJSON)
}

// Pairwise compares a candidate and a baseline response with a judge prompt
// template. instanceJSON is sent verbatim.
func Pairwise(promptTemplate, instanceJSON string) ScoreInput {
	return jsonInstanceInput("pairwiseMetricInput", promptTemplate, instanceJSON)
}

// RubricSpec configures RubricBased scoring.
type RubricSpec struct {
	// PromptTemplate is the judge prompt template.
	PromptTemplate string
	// Judge configures the judge model.
	Judge *AutoraterConfig
	// InlineRubrics are rubrics given directly.
	InlineRubrics []Rubric
	// RubricGroupKey refers to a rubric group of the input.
	RubricGroupKey string
	// RubricGeneration is a RubricGenerationSpec in wire form.
	RubricGeneration map[string]any
}

// RubricBased scores one instance (a JSON object, sent verbatim) against
// rubrics.
func RubricBased(spec RubricSpec, instanceJSON string) ScoreInput {
	return ScoreInput{build: func(op string) (map[string]any, error) {
		if !json.Valid([]byte(instanceJSON)) {
			return nil, invalid(op, "rubricBasedMetricInput.instance.json_instance", "not valid JSON")
		}
		ms := map[string]any{}
		if spec.PromptTemplate != "" {
			ms["metricPromptTemplate"] = spec.PromptTemplate
		}
		if spec.Judge != nil {
			ms["judgeAutoraterConfig"] = spec.Judge.wire()
		}
		if spec.InlineRubrics != nil {
			rs := make([]any, len(spec.InlineRubrics))
			for i, r := range spec.InlineRubrics {
				rs[i] = r.wire()
			}
			ms["inline_rubrics"] = map[string]any{"rubrics": rs}
		}
		if spec.RubricGroupKey != "" {
			ms["rubricGroupKey"] = spec.RubricGroupKey
		}
		if spec.RubricGeneration != nil {
			ms["rubricGenerationSpec"] = spec.RubricGeneration
		}
		return map[string]any{"rubricBasedMetricInput": map[string]any{
			"metricSpec": ms,
			"instance":   map[string]any{"json_instance": instanceJSON},
		}}, nil
	}}
}

// Instance is one instance scored by MetricInstance. Text fields fill the
// {prompt}, {response} and {reference} placeholders; Other fills the rest.
type Instance struct {
	Prompt    string
	Response  string
	Reference string
	// Other maps placeholder names to text.
	Other map[string]string
	// Interaction makes the backend load agent data from an Interactions
	// API interaction. It cannot be combined with AgentData.
	Interaction *InteractionSource
	// AgentData is an agent trace in wire form (sent as agent_eval_data).
	AgentData map[string]any
	// RubricGroups are named rubric groups in wire form.
	RubricGroups map[string]any
}

// InteractionSource points at an Interactions API interaction.
type InteractionSource struct {
	// Interaction is projects/{p}/locations/{l}/interactions/{id}. Required.
	Interaction string
	// GeminiAgent is the Gemini Agent that produced it, if any.
	GeminiAgent string
}

func (in Instance) wire(op string) (map[string]any, error) {
	m := map[string]any{}
	text := func(s string) map[string]any { return map[string]any{"text": s} }
	if in.Prompt != "" {
		m["prompt"] = text(in.Prompt)
	}
	if in.Response != "" {
		m["response"] = text(in.Response)
	}
	if in.Reference != "" {
		m["reference"] = text(in.Reference)
	}
	if in.Other != nil {
		mi := map[string]any{}
		for k, v := range in.Other {
			mi[k] = text(v)
		}
		m["otherData"] = map[string]any{"map_instance": mi}
	}
	if in.AgentData != nil {
		m["agent_eval_data"] = in.AgentData
	}
	if in.RubricGroups != nil {
		m["rubricGroups"] = in.RubricGroups
	}
	if in.Interaction != nil {
		if in.Interaction.Interaction == "" {
			return nil, invalid(op, "instance.interactions_data_source.interaction", "interaction is required")
		}
		src := map[string]any{"interaction": in.Interaction.Interaction}
		if in.Interaction.GeminiAgent != "" {
			src["gemini_agent_config"] = map[string]any{"gemini_agent": in.Interaction.GeminiAgent}
		}
		m["interactionsDataSource"] = src
	}
	return m, nil
}

// MetricInstance scores one instance with one metric (the server evaluates
// a single metric per request). A Registered metric is sent as a metric
// source; other metrics are sent inline. RunMetric metrics are not
// accepted.
func MetricInstance(instance Instance, metric Metric) ScoreInput {
	return ScoreInput{build: func(op string) (map[string]any, error) {
		if err := metric.check(op); err != nil {
			return nil, err
		}
		inst, err := instance.wire(op)
		if err != nil {
			return nil, err
		}
		body := map[string]any{"instance": inst}
		switch metric.kind {
		case kindRunConfig:
			return nil, invalid(op, "metric", "RunMetric metrics are only accepted by Runs.Create")
		case kindRegistered:
			body["metricSources"] = []any{map[string]any{"metric_resource_name": metric.resourceName}}
		default:
			p, err := metric.tMetrics(op)
			if err != nil {
				return nil, err
			}
			body["metrics"] = []any{p}
		}
		return body, nil
	}}
}

// Score evaluates instances on the server (evaluate_instances in the
// reference) and returns the result. Accepts WithAutorater,
// WithCrossRegionModel, WithRaw and WithoutValidation.
func (c *Client) Score(ctx context.Context, in ScoreInput, opts ...Option) (*ScoreResult, error) {
	cc, err := collect(opScore, opts)
	if err != nil {
		return nil, err
	}
	if in.build == nil {
		return nil, invalid(opScore, "input", "a ScoreInput from one of its constructors is required")
	}
	body, err := in.build(opScore)
	if err != nil {
		return nil, err
	}
	if cc.autorater != nil {
		body["autoraterConfig"] = cc.autorater.wire()
	}
	if cc.crossRegion {
		body["allowCrossRegionModel"] = true
	}
	resp, err := c.send(ctx, opScore, http.MethodPost, ":evaluateInstances", body, cc, validateScoreBody)
	if err != nil {
		return nil, err
	}
	out := &ScoreResult{}
	if err := decode(opScore, resp, out); err != nil {
		return nil, err
	}
	out.raw = resp
	return out, nil
}

func validateScoreBody(b map[string]any) error {
	if ms, ok := b["metrics"].([]any); ok && len(ms) > 1 {
		return invalid("", "metrics", "only one metric per request is evaluated, got %d", len(ms))
	}
	if inst, ok := b["instance"].(map[string]any); ok {
		_, a := inst["agent_eval_data"]
		_, i := inst["interactionsDataSource"]
		if a && i {
			return invalid("", "instance", "interactions data source cannot be combined with agent data")
		}
	}
	return nil
}

// ScoreResult is the result of Client.Score.
type ScoreResult struct {
	// MetricResults holds MetricInstance results.
	MetricResults []MetricResult `json:"metricResults,omitempty"`

	raw map[string]any
}

// MetricResult is the result of one metric on one instance.
type MetricResult struct {
	Score          *float64        `json:"score,omitempty"`
	Explanation    string          `json:"explanation,omitempty"`
	RubricVerdicts []RubricVerdict `json:"rubricVerdicts,omitempty"`
	Error          *Status         `json:"error,omitempty"`
}

// Raw returns the response as returned by the server.
func (r *ScoreResult) Raw() map[string]any { return r.raw }

func num(v any) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

func (r *ScoreResult) obj(key string) (map[string]any, bool) {
	m, ok := r.raw[key].(map[string]any)
	return m, ok
}

// Score returns the single score of a MetricInstance, Pointwise or
// RubricBased evaluation.
func (r *ScoreResult) Score() (float64, bool) {
	if len(r.MetricResults) > 0 && r.MetricResults[0].Score != nil {
		return *r.MetricResults[0].Score, true
	}
	for _, k := range []string{"pointwiseMetricResult", "rubricBasedMetricResult"} {
		if m, ok := r.obj(k); ok {
			if f, ok := num(m["score"]); ok {
				return f, true
			}
		}
	}
	return 0, false
}

// Explanation returns the judge explanation of a MetricInstance, Pointwise
// or Pairwise evaluation.
func (r *ScoreResult) Explanation() (string, bool) {
	if len(r.MetricResults) > 0 && r.MetricResults[0].Explanation != "" {
		return r.MetricResults[0].Explanation, true
	}
	for _, k := range []string{"pointwiseMetricResult", "pairwiseMetricResult"} {
		if m, ok := r.obj(k); ok {
			if s, ok := m["explanation"].(string); ok {
				return s, true
			}
		}
	}
	return "", false
}

// PairwiseChoice returns the winner of a Pairwise evaluation, e.g.
// "CANDIDATE", "BASELINE" or "TIE".
func (r *ScoreResult) PairwiseChoice() (string, bool) {
	if m, ok := r.obj("pairwiseMetricResult"); ok {
		s, ok := m["pairwiseChoice"].(string)
		return s, ok
	}
	return "", false
}

var perInstanceKeys = [][2]string{
	{"exactMatchResults", "exactMatchMetricValues"},
	{"bleuResults", "bleuMetricValues"},
	{"rougeResults", "rougeMetricValues"},
	{"toolCallValidResults", "toolCallValidMetricValues"},
	{"toolNameMatchResults", "toolNameMatchMetricValues"},
	{"toolParameterKeyMatchResults", "toolParameterKeyMatchMetricValues"},
	{"toolParameterKvMatchResults", "toolParameterKvMatchMetricValues"},
}

// Scores returns the per-instance scores of an ExactMatch, BLEU, ROUGE or
// tool-call evaluation, in instance order.
func (r *ScoreResult) Scores() ([]float64, bool) {
	for _, k := range perInstanceKeys {
		m, ok := r.obj(k[0])
		if !ok {
			continue
		}
		vals, _ := m[k[1]].([]any)
		out := make([]float64, 0, len(vals))
		for _, v := range vals {
			vm, _ := v.(map[string]any)
			f, _ := num(vm["score"])
			out = append(out, f)
		}
		return out, true
	}
	return nil, false
}
