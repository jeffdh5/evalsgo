package evalsgo

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// Runs manages evaluation runs.
type Runs struct{ c *Client }

// defaultCandidate mirrors DEFAULT_CANDIDATE_NAME.
const defaultCandidate = "candidate-1"

// Create starts a server-side evaluation run of data, writing results under
// the Cloud Storage prefix dest and computing metrics (which may be empty,
// e.g. for a red-teaming-only run).
//
// Like the reference it:
//   - builds the inference config from WithAgent/WithAgentInfo when no
//     WithInferenceConfig is given (user simulator MaxTurn defaults to 5);
//   - expands short model names with the client's project and location;
//   - fills a missing prompt template with "{prompt}" when the first item of
//     the evaluation set carries "prompt" template data (extra GET calls);
//   - labels Agent Engine runs with their engine ID;
//   - creates a new experiment unless WithExperiment is given.
//
// Accepts WithDisplayName, WithExperiment, WithAgent, WithAgentInfo,
// WithUserSimulator, WithInferenceConfig, WithLabels,
// WithLossAnalysisMetrics, WithLossAnalysisConfigs, WithRedTeaming,
// WithEncryptionKey, WithServiceAccount, WithCrossRegionModel and WithRaw.
//
// An inference config with HarborRun needs WithServiceAccount and
// HarborRun.OutputURIPrefix; both are checked before anything is sent
// (WithoutValidation skips the check, e.g. when WithRaw sets them).
func (r *Runs) Create(ctx context.Context, data DataSource, dest string, metrics []Metric, opts ...Option) (*EvaluationRun, error) {
	const op = opRunsCreate
	cc, err := collect(op, opts)
	if err != nil {
		return nil, err
	}
	if cc.lossMetricsSet && cc.lossConfigsSet {
		return nil, invalid(op, "WithLossAnalysisMetrics", "cannot be combined with WithLossAnalysisConfigs")
	}
	if cc.agentInfo != nil && cc.inferenceSetFlag {
		return nil, invalid(op, "WithAgentInfo", "cannot be combined with WithInferenceConfig")
	}
	if dest == "" {
		return nil, invalid(op, "dest", "destination prefix cannot be empty")
	}
	dataWire, err := data.wire(op)
	if err != nil {
		return nil, err
	}
	if !cc.noValidate {
		if err := validateHarbor(op, cc); err != nil {
			return nil, err
		}
	}

	agentInfo := AgentInfo{}
	if cc.agentInfo != nil {
		agentInfo = *cc.agentInfo
	}
	inference := map[string]InferenceConfig{}
	order := append([]string(nil), cc.inferenceOrder...)
	for k, v := range cc.inference {
		inference[k] = v
	}

	// Auto-construct the inference config from the agent.
	if len(inference) == 0 && (cc.agentInfo != nil || cc.agent != "") {
		if agentInfo.Name == "" {
			agentInfo.Name = defaultCandidate
		}
		usc := UserSimulatorConfig{}
		if cc.userSimulator != nil {
			usc = *cc.userSimulator
		}
		if usc.MaxTurn == 0 {
			usc.MaxTurn = 5
		}
		run := &AgentRunConfig{UserSimulator: &usc}
		if cc.agent != "" && isGeminiAgentResource(cc.agent) {
			run.GeminiAgent = cc.agent
		} else {
			run.AgentEngine = cc.agent
		}
		inference[agentInfo.Name] = InferenceConfig{Agents: agentInfo.Agents, AgentRun: run}
		order = []string{agentInfo.Name}
	}

	if err := validateManagedAgentMetrics(op, cc.agent, metrics); err != nil {
		return nil, err
	}

	metricsWire := []any{}
	for i, m := range metrics {
		w, err := m.runMetricWire(op)
		if err != nil {
			if e, ok := err.(*Error); ok && e.Field == "metric" {
				e.Field = fmt.Sprintf("metrics[%d]", i)
			}
			return nil, err
		}
		metricsWire = append(metricsWire, w)
	}

	evalConfig := map[string]any{
		"metrics":      metricsWire,
		"outputConfig": map[string]any{"gcs_destination": map[string]any{"output_uri_prefix": dest}},
	}
	loss, err := lossConfigs(op, cc, inference)
	if err != nil {
		return nil, err
	}
	if loss != nil {
		evalConfig["lossAnalysisConfig"] = loss
	}
	if cc.crossRegion {
		evalConfig["allowCrossRegionModel"] = true
	}

	// Resolve inference configs (agent configs, model names, prompt template).
	if agentInfo.Name != "" {
		if cfg, ok := inference[defaultCandidate]; ok && agentInfo.Name != defaultCandidate {
			delete(inference, defaultCandidate)
			inference[agentInfo.Name] = cfg
			for i, k := range order {
				if k == defaultCandidate {
					order[i] = agentInfo.Name
				}
			}
		}
		cfg, ok := inference[agentInfo.Name]
		if !ok {
			order = append(order, agentInfo.Name)
		}
		cfg.Agents = agentInfo.Agents
		inference[agentInfo.Name] = cfg
	}
	project, location := r.c.ac.ClientConfig().Project, r.c.ac.ClientConfig().Location
	for _, k := range order {
		cfg := inference[k]
		if cfg.Model != "" {
			m, err := normalizeModel(op, cfg.Model, project, location)
			if err != nil {
				return nil, err
			}
			cfg.Model = m
		}
		if cfg.PromptTemplate.isZero() {
			if set, ok := data.EvaluationSet(); ok && r.c.firstItemHasPromptData(ctx, set) {
				cfg.PromptTemplate = InlineTemplate("{prompt}")
			}
		}
		inference[k] = cfg
	}

	labels := cc.labels
	if cc.agent != "" && strings.Contains(cc.agent, "reasoningEngines/") && !isGeminiAgentResource(cc.agent) {
		if labels == nil {
			labels = map[string]string{}
		}
		parts := strings.Split(cc.agent, "reasoningEngines/")
		labels["vertex-ai-evaluation-agent-engine-id"] = parts[len(parts)-1]
	}

	displayName := ""
	if cc.displayName != nil {
		displayName = *cc.displayName
	}
	runDisplay := displayName
	if runDisplay == "" {
		runDisplay = "evaluation_run_" + uuid4()
	}

	experiment := cc.experiment
	if experiment == "" {
		expName := displayName
		if expName == "" {
			expName = "SDK Experiment " + localTimestamp()
		}
		exp, err := r.c.Experiments.Create(ctx, WithDisplayName(expName))
		if err != nil {
			return nil, err
		}
		experiment = exp.Name
	}

	body := map[string]any{
		"displayName":          runDisplay,
		"dataSource":           dataWire,
		"evaluationConfig":     evalConfig,
		"evaluationExperiment": experiment,
	}
	if labels != nil {
		body["labels"] = strMap(labels)
	}
	if len(inference) > 0 {
		ic := map[string]any{}
		for k, v := range inference {
			ic[k] = v.wire()
		}
		body["inferenceConfigs"] = ic
	}
	if cc.redTeaming != nil {
		body["analysisConfigs"] = []any{map[string]any{"red_teaming_analysis_config": cc.redTeaming.wire()}}
	}
	if cc.encryptionKey != "" {
		body["encryptionSpec"] = map[string]any{"kms_key_name": cc.encryptionKey}
	}
	if cc.serviceAcct != "" {
		body["serviceAccount"] = cc.serviceAcct
	}
	resp, err := r.c.send(ctx, op, http.MethodPost, "evaluationRuns", body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeRun(op, resp)
}

func decodeRun(op string, m map[string]any) (*EvaluationRun, error) {
	out := &EvaluationRun{}
	if err := decode(op, m, out); err != nil {
		return nil, err
	}
	out.raw = m
	return out, nil
}

// validateHarbor checks the documented Harbor requirements (D69): an
// inference config with a Harbor run needs the run's service account and
// the Harbor output folder.
func validateHarbor(op string, cc *callConfig) error {
	for _, k := range cc.inferenceOrder {
		h := cc.inference[k].HarborRun
		if h == nil {
			continue
		}
		if h.OutputURIPrefix == "" {
			return invalid(op, fmt.Sprintf("inferenceConfigs[%q].HarborRun.OutputURIPrefix", k), "is required when HarborRun is set")
		}
		if cc.serviceAcct == "" {
			return invalid(op, "WithServiceAccount", "is required when inference config %q sets HarborRun", k)
		}
	}
	return nil
}

func validateManagedAgentMetrics(op, agent string, metrics []Metric) error {
	if agent == "" || !isGeminiAgentResource(agent) {
		return nil
	}
	var bad []string
	for _, m := range metrics {
		name := strings.ToLower(m.pyNameOrGiven())
		if name != "" && !managedAgentMetrics[name] {
			bad = append(bad, name)
		}
	}
	if len(bad) > 0 {
		supported := make([]string, 0, len(managedAgentMetrics))
		for k := range managedAgentMetrics {
			supported = append(supported, k)
		}
		sort.Strings(supported)
		return invalid(op, "metrics", "metrics %v are not supported for Managed Agent evaluation; supported metrics: %v", bad, supported)
	}
	return nil
}

func lossConfigs(op string, cc *callConfig, inference map[string]InferenceConfig) ([]any, error) {
	if len(cc.lossMetrics) == 0 && len(cc.lossConfigs) == 0 {
		return nil, nil
	}
	out := []any{}
	if len(cc.lossConfigs) > 0 {
		for i, l := range cc.lossConfigs {
			if l.Metric == "" {
				return nil, invalid(op, fmt.Sprintf("loss_analysis_config[%d].metric", i), "metric is required")
			}
			out = append(out, l.wire())
		}
		return out, nil
	}
	candidate := ""
	if len(inference) == 1 {
		for k := range inference {
			candidate = k
		}
	} else if len(inference) > 1 {
		keys := make([]string, 0, len(inference))
		for k := range inference {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return nil, invalid(op, "WithLossAnalysisMetrics", "cannot infer candidate for loss analysis: multiple candidates %v; use WithLossAnalysisConfigs with explicit candidates", keys)
	}
	for _, m := range cc.lossMetrics {
		out = append(out, LossAnalysisConfig{Metric: m.lossName(), Candidate: candidate}.wire())
	}
	return out, nil
}

// normalizeModel mirrors _normalize_inference_model_name.
func normalizeModel(op, model, project, location string) (string, error) {
	if strings.HasPrefix(model, "projects/") {
		return model, nil
	}
	prefix := "projects/" + project + "/locations/" + location + "/"
	need := func() error {
		if project == "" || location == "" {
			return invalid(op, "model", "cannot expand model name %q: the client has no project or location; pass a fully-qualified projects/{project}/locations/{location}/publishers/google/models/{model} name", model)
		}
		return nil
	}
	switch {
	case strings.HasPrefix(model, "publishers/"), strings.HasPrefix(model, "endpoints/"), strings.HasPrefix(model, "tunedModels/"):
		if err := need(); err != nil {
			return "", err
		}
		return prefix + model, nil
	case strings.HasPrefix(model, "models/"):
		if err := need(); err != nil {
			return "", err
		}
		return prefix + "publishers/google/" + model, nil
	case !strings.Contains(model, "/") && strings.HasPrefix(model, "gemini-"):
		if err := need(); err != nil {
			return "", err
		}
		return prefix + "publishers/google/models/" + model, nil
	}
	return "", invalid(op, "model", "unrecognized model name %q: use a Gemini model name (e.g. gemini-2.5-flash) or a fully-qualified publisher-model or endpoint resource name", model)
}

// firstItemHasPromptData mirrors _get_default_prompt_template: errors are
// ignored, as the reference only logs them.
func (c *Client) firstItemHasPromptData(ctx context.Context, set string) bool {
	es, err := c.Sets.Get(ctx, set)
	if err != nil || len(es.Items) == 0 {
		return false
	}
	it, err := c.Items.Get(ctx, es.Items[0])
	if err != nil || it.Request == nil || it.Request.Prompt == nil {
		return false
	}
	_, ok := it.Request.Prompt.TemplateValues["prompt"]
	return ok
}

// Get returns an evaluation run by resource name or ID. Like the reference,
// a full resource name is reduced to its ID. With WithResultItems it also
// fetches the result evaluation set and all its items into ResultItems.
// Accepts WithResultItems and WithRaw.
func (r *Runs) Get(ctx context.Context, name string, opts ...Option) (*EvaluationRun, error) {
	cc, err := collect(opRunsGet, opts)
	if err != nil {
		return nil, err
	}
	id, err := shortID(opRunsGet, name)
	if err != nil {
		return nil, err
	}
	resp, err := r.c.send(ctx, opRunsGet, http.MethodGet, "evaluationRuns/"+id, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	run, err := decodeRun(opRunsGet, resp)
	if err != nil {
		return nil, err
	}
	if cc.resultItems && run.Results != nil && run.Results.EvaluationSet != "" {
		set, err := r.c.Sets.Get(ctx, run.Results.EvaluationSet)
		if err != nil {
			return nil, err
		}
		for _, n := range set.Items {
			it, err := r.c.Items.Get(ctx, n)
			if err != nil {
				return nil, err
			}
			run.ResultItems = append(run.ResultItems, it)
		}
	}
	return run, nil
}
