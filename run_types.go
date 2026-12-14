package evalsgo

import "encoding/json"

// DataSource is what an evaluation run evaluates: exactly one of an
// evaluation set, a BigQuery request set, or a Harbor dataset that
// Runs.Create imports into a new evaluation set first. Build it with
// FromEvaluationSet, FromBigQuery or FromHarborDataset.
type DataSource struct {
	evaluationSet string
	bqURI         string
	bq            *BigQueryColumns
	harbor        *string
}

// BigQueryColumns describes a BigQuery request set.
type BigQueryColumns struct {
	// Prompt is the prompt column.
	Prompt string
	// Rubrics is the rubrics column.
	Rubrics string
	// CandidateResponses maps candidate names to response columns.
	CandidateResponses map[string]string
	// Sampling optionally samples the table.
	Sampling *Sampling
}

// Sampling samples a BigQuery request set.
type Sampling struct {
	Count int
	// Method is RANDOM (or UNSPECIFIED).
	Method string
	// Duration is a protobuf duration string, e.g. "3600s".
	Duration string
}

// FromEvaluationSet evaluates a stored evaluation set (resource name).
func FromEvaluationSet(name string) DataSource { return DataSource{evaluationSet: name} }

// FromBigQuery evaluates a BigQuery table, e.g. "bq://project.dataset.table".
func FromBigQuery(uri string, cols BigQueryColumns) DataSource {
	return DataSource{bqURI: uri, bq: &cols}
}

// FromHarborDataset evaluates a Harbor dataset, the Cloud Storage folder
// gcsURI (e.g. "gs://bucket/datasets/swe-tasks"). The service reads Harbor
// tasks only from an evaluation set, so Runs.Create first imports the dataset
// into a new evaluation set named after the folder (encrypted with
// WithEncryptionKey, if given), waits until the import is done (at most 30
// minutes), and runs on that set. If the import fails, no run is created. To
// run on the imported tasks again, pass the returned run's
// DataSource.EvaluationSet() to FromEvaluationSet.
func FromHarborDataset(gcsURI string) DataSource { return DataSource{harbor: &gcsURI} }

// HarborDataset returns the Cloud Storage folder of the Harbor dataset, if
// the source is a Harbor dataset. Runs never report this source: a created
// run's DataSource is the imported evaluation set.
func (d DataSource) HarborDataset() (string, bool) {
	if d.harbor == nil {
		return "", false
	}
	return *d.harbor, true
}

// EvaluationSet returns the evaluation set resource name, if the source is
// an evaluation set.
func (d DataSource) EvaluationSet() (string, bool) { return d.evaluationSet, d.evaluationSet != "" }

// BigQuery returns the table URI and columns, if the source is a BigQuery
// request set.
func (d DataSource) BigQuery() (string, BigQueryColumns, bool) {
	if d.bq == nil {
		return "", BigQueryColumns{}, false
	}
	return d.bqURI, *d.bq, true
}

func (d DataSource) wire(op string) (map[string]any, error) {
	switch {
	case d.evaluationSet != "" && d.bq == nil:
		return map[string]any{"evaluation_set": d.evaluationSet}, nil
	case d.bq != nil && d.evaluationSet == "":
		if d.bqURI == "" {
			return nil, invalid(op, "data", "BigQuery URI cannot be empty")
		}
		m := map[string]any{"uri": d.bqURI}
		if d.bq.Prompt != "" {
			m["prompt_column"] = d.bq.Prompt
		}
		if d.bq.Rubrics != "" {
			m["rubrics_column"] = d.bq.Rubrics
		}
		if len(d.bq.CandidateResponses) > 0 {
			m["candidate_response_columns"] = strMap(d.bq.CandidateResponses)
		}
		if s := d.bq.Sampling; s != nil {
			sm := map[string]any{}
			if s.Count != 0 {
				sm["sampling_count"] = s.Count
			}
			if s.Method != "" {
				sm["sampling_method"] = s.Method
			}
			if s.Duration != "" {
				sm["sampling_duration"] = s.Duration
			}
			m["sampling_config"] = sm
		}
		return map[string]any{"bigquery_request_set": m}, nil
	}
	return nil, invalid(op, "data", "a DataSource from FromEvaluationSet, FromBigQuery or FromHarborDataset is required")
}

// UnmarshalJSON reads the server form of a data source.
func (d *DataSource) UnmarshalJSON(b []byte) error {
	var a struct {
		EvaluationSet      string `json:"evaluationSet"`
		BigqueryRequestSet *struct {
			URI                      string            `json:"uri"`
			PromptColumn             string            `json:"promptColumn"`
			RubricsColumn            string            `json:"rubricsColumn"`
			CandidateResponseColumns map[string]string `json:"candidateResponseColumns"`
			SamplingConfig           *struct {
				SamplingCount    int    `json:"samplingCount"`
				SamplingMethod   string `json:"samplingMethod"`
				SamplingDuration string `json:"samplingDuration"`
			} `json:"samplingConfig"`
		} `json:"bigqueryRequestSet"`
	}
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*d = DataSource{evaluationSet: a.EvaluationSet}
	if q := a.BigqueryRequestSet; q != nil {
		cols := BigQueryColumns{Prompt: q.PromptColumn, Rubrics: q.RubricsColumn, CandidateResponses: q.CandidateResponseColumns}
		if s := q.SamplingConfig; s != nil {
			cols.Sampling = &Sampling{Count: s.SamplingCount, Method: s.SamplingMethod, Duration: s.SamplingDuration}
		}
		d.bqURI, d.bq = q.URI, &cols
	}
	return nil
}

// PromptTemplate is the inference prompt template: inline text or a Cloud
// Storage object, never both. Build it with InlineTemplate or
// TemplateFromGCS.
type PromptTemplate struct {
	inline string
	gcsURI string
}

// InlineTemplate is an inline prompt template; variables are written as
// "{var_name}".
func InlineTemplate(template string) PromptTemplate { return PromptTemplate{inline: template} }

// TemplateFromGCS is a prompt template stored in Cloud Storage
// ("gs://bucket/file.txt").
func TemplateFromGCS(uri string) PromptTemplate { return PromptTemplate{gcsURI: uri} }

// Inline returns the inline template, if set.
func (p PromptTemplate) Inline() (string, bool) { return p.inline, p.inline != "" }

// GCSURI returns the Cloud Storage URI, if set.
func (p PromptTemplate) GCSURI() (string, bool) { return p.gcsURI, p.gcsURI != "" }

func (p PromptTemplate) isZero() bool { return p.inline == "" && p.gcsURI == "" }

func (p PromptTemplate) wire() map[string]any {
	if p.inline != "" {
		return map[string]any{"prompt_template": p.inline}
	}
	return map[string]any{"gcs_uri": p.gcsURI}
}

// InferenceConfig says how the responses of one candidate are produced.
type InferenceConfig struct {
	// Model is a short Gemini model name (expanded with the client's project
	// and location) or a fully-qualified publisher-model or endpoint name.
	Model string
	// PromptTemplate is the template used for inference. When empty,
	// Runs.Create looks for "{prompt}" template data in the first item of the
	// evaluation set, like the reference.
	PromptTemplate PromptTemplate
	// Agents maps agent IDs to their static configuration.
	Agents map[string]AgentConfig
	// AgentRun configures running an agent.
	AgentRun *AgentRunConfig
	// HarborRun runs a coding agent on the Harbor tasks of the evaluation
	// set. Runs.Create then requires WithServiceAccount and fills Harbor
	// defaults (see Runs.Create).
	HarborRun *HarborRunConfig
}

func (c InferenceConfig) wire() map[string]any {
	m := map[string]any{}
	if c.Model != "" {
		m["model"] = c.Model
	}
	if !c.PromptTemplate.isZero() {
		m["promptTemplate"] = c.PromptTemplate.wire()
	}
	if c.AgentRun != nil {
		m["agentRunConfig"] = c.AgentRun.wire()
	}
	if c.Agents != nil {
		m["agents"] = agentsWire(c.Agents)
	}
	if c.HarborRun != nil {
		m["harborRunConfig"] = c.HarborRun.wire()
	}
	return m
}

// UnmarshalJSON reads the server form of an inference config.
func (c *InferenceConfig) UnmarshalJSON(b []byte) error {
	var a struct {
		Model          string                 `json:"model"`
		PromptTemplate *wirePromptTemplate    `json:"promptTemplate"`
		AgentRunConfig *AgentRunConfig        `json:"agentRunConfig"`
		Agents         map[string]AgentConfig `json:"agents"`
		HarborRun      *HarborRunConfig       `json:"harborRunConfig"`
	}
	if err := lenientUnmarshal(b, &a); err != nil {
		return err
	}
	*c = InferenceConfig{Model: a.Model, Agents: a.Agents, AgentRun: a.AgentRunConfig, HarborRun: a.HarborRun}
	if a.PromptTemplate != nil {
		c.PromptTemplate = PromptTemplate{inline: a.PromptTemplate.PromptTemplate, gcsURI: a.PromptTemplate.GCSURI}
	}
	return nil
}

type wirePromptTemplate struct {
	PromptTemplate string `json:"promptTemplate"`
	GCSURI         string `json:"gcsUri"`
}

func (w *wirePromptTemplate) UnmarshalJSON(b []byte) error {
	type alias wirePromptTemplate
	return lenientUnmarshal(b, (*alias)(w))
}

type wireGeminiAgent struct {
	GeminiAgent string `json:"geminiAgent"`
}

func (w *wireGeminiAgent) UnmarshalJSON(b []byte) error {
	type alias wireGeminiAgent
	return lenientUnmarshal(b, (*alias)(w))
}

// AgentRunConfig configures an agent run.
type AgentRunConfig struct {
	// AgentEngine is an Agent Engine resource name.
	AgentEngine string `json:"agentEngine,omitempty"`
	// GeminiAgent is a Gemini Agent resource name (gemini_agent_config).
	GeminiAgent string `json:"-"`
	// UserSimulator configures the simulated user of multi-turn runs.
	UserSimulator *UserSimulatorConfig `json:"userSimulatorConfig,omitempty"`
	// SessionInput initializes the agent's session.
	SessionInput *SessionInput `json:"sessionInput,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (c *AgentRunConfig) UnmarshalJSON(b []byte) error {
	var a struct {
		AgentEngine         string               `json:"agentEngine"`
		UserSimulatorConfig *UserSimulatorConfig `json:"userSimulatorConfig"`
		SessionInput        *SessionInput        `json:"sessionInput"`
		GeminiAgentConfig   *wireGeminiAgent     `json:"geminiAgentConfig"`
	}
	if err := lenientUnmarshal(b, &a); err != nil {
		return err
	}
	*c = AgentRunConfig{AgentEngine: a.AgentEngine, UserSimulator: a.UserSimulatorConfig, SessionInput: a.SessionInput}
	if a.GeminiAgentConfig != nil {
		c.GeminiAgent = a.GeminiAgentConfig.GeminiAgent
	}
	return nil
}

func (c AgentRunConfig) wire() map[string]any {
	m := map[string]any{}
	// Keys mirror _AgentRunConfig_to_vertex (camelCase); the user simulator
	// and Gemini agent values pass through with snake_case keys (D15).
	if c.SessionInput != nil {
		m["sessionInput"] = c.SessionInput.wire()
	}
	if c.AgentEngine != "" {
		m["agentEngine"] = c.AgentEngine
	}
	if c.UserSimulator != nil {
		m["userSimulatorConfig"] = c.UserSimulator.wire()
	}
	if c.GeminiAgent != "" {
		m["geminiAgentConfig"] = map[string]any{"gemini_agent": c.GeminiAgent}
	}
	return m
}

// HarborRunConfig runs a coding agent on the Harbor tasks of the evaluation
// set in a sandboxed batch environment. The run must also set a service
// account (WithServiceAccount); the Harbor tasks run as it.
//
// It is sent with snake_case keys inside "harborRunConfig", as the
// reference's converter passes it through (D15). Unknown server fields are
// dropped when decoding; EvaluationRun.Raw keeps them.
type HarborRunConfig struct {
	// CodingAgent is the coding agent to run.
	CodingAgent *HarborCodingAgent
	// BatchJob configures the VM that runs the Harbor tasks.
	BatchJob *HarborBatchJobConfig
	// OutputURIPrefix is the Cloud Storage folder the Harbor run writes its
	// results to (agent trajectories in ATIF format, rewards, verifier
	// output, run state), e.g. "gs://bucket/harbor-output". When empty,
	// Runs.Create uses its dest argument
	// (wire: harbor_output_config.gcs_destination.output_uri_prefix).
	OutputURIPrefix string
}

// HarborCodingAgent is a coding agent to run on the tasks of a Harbor
// dataset.
type HarborCodingAgent struct {
	// Agent is the coding agent to run, e.g. "antigravity-cli".
	Agent string
	// Model is the model the coding agent calls:
	// projects/{project}/locations/{location}/publishers/{google|anthropic}/models/{model}.
	// Runs.Create also accepts publishers/{publisher}/models/{model},
	// {publisher}/{model}, or a model ID starting with "gemini-" or
	// "claude-" (e.g. "gemini-3.8-flash"), and adds the client's project
	// and the global location. The server rejects unsupported models and
	// lists the supported ones.
	Model string
	// ModelConfig is the generation config of that model. If the model
	// accepts thinking levels, set one; otherwise an empty config. When nil,
	// Runs.Create sends an empty config (the service requires the field and
	// lists the valid levels if the model needs one).
	ModelConfig *HarborModelConfig
}

// HarborModelConfig is the generation config of a Harbor coding agent's
// model. The API supports only the thinking level, so nothing else is
// exposed.
type HarborModelConfig struct {
	// ThinkingLevel, e.g. "LOW" or "HIGH" (thinking_config.thinking_level).
	ThinkingLevel string
}

// HarborBatchJobConfig configures the VM that runs the Harbor tasks.
type HarborBatchJobConfig struct {
	// Network is the VM's network. When nil the VM uses the project's
	// default network with an external IP address. To turn off internet
	// access, set Network and Subnetwork and leave EnableInternetAccess
	// false; the subnetwork must have Private Google Access.
	Network *NetworkSpec
}

// NetworkSpec is the network of a VM.
type NetworkSpec struct {
	// EnableInternetAccess enables public internet access (default false).
	EnableInternetAccess bool
	// Network is projects/{project}/global/networks/{network}.
	Network string
	// Subnetwork is
	// projects/{project}/regions/{region}/subnetworks/{subnetwork}.
	Subnetwork string
}

func (h HarborRunConfig) wire() map[string]any {
	m := map[string]any{}
	if a := h.CodingAgent; a != nil {
		am := map[string]any{}
		if a.Agent != "" {
			am["agent"] = a.Agent
		}
		if a.Model != "" {
			am["agent_model"] = a.Model
		}
		if mc := a.ModelConfig; mc != nil {
			cfg := map[string]any{}
			if mc.ThinkingLevel != "" {
				cfg["thinking_config"] = map[string]any{"thinking_level": mc.ThinkingLevel}
			}
			am["agent_model_config"] = cfg
		}
		m["coding_agent"] = am
	}
	if bj := h.BatchJob; bj != nil {
		bm := map[string]any{}
		if n := bj.Network; n != nil {
			nm := map[string]any{}
			if n.EnableInternetAccess {
				nm["enable_internet_access"] = true
			}
			if n.Network != "" {
				nm["network"] = n.Network
			}
			if n.Subnetwork != "" {
				nm["subnetwork"] = n.Subnetwork
			}
			bm["network_spec"] = nm
		}
		m["batch_job_config"] = bm
	}
	if h.OutputURIPrefix != "" {
		m["harbor_output_config"] = map[string]any{"gcs_destination": map[string]any{"output_uri_prefix": h.OutputURIPrefix}}
	}
	return m
}

// UnmarshalJSON reads the server form (camelCase or snake_case keys).
func (h *HarborRunConfig) UnmarshalJSON(b []byte) error {
	var a struct {
		CodingAgent        *HarborCodingAgent    `json:"codingAgent"`
		BatchJobConfig     *HarborBatchJobConfig `json:"batchJobConfig"`
		HarborOutputConfig *wireOutputConfig     `json:"harborOutputConfig"`
	}
	if err := lenientUnmarshal(b, &a); err != nil {
		return err
	}
	*h = HarborRunConfig{CodingAgent: a.CodingAgent, BatchJob: a.BatchJobConfig}
	if o := a.HarborOutputConfig; o != nil && o.GCSDestination != nil {
		h.OutputURIPrefix = o.GCSDestination.OutputURIPrefix
	}
	return nil
}

type wireOutputConfig struct {
	GCSDestination *wireGCSDestination `json:"gcsDestination"`
}

func (w *wireOutputConfig) UnmarshalJSON(b []byte) error {
	type alias wireOutputConfig
	return lenientUnmarshal(b, (*alias)(w))
}

type wireGCSDestination struct {
	OutputURIPrefix string `json:"outputUriPrefix"`
}

func (w *wireGCSDestination) UnmarshalJSON(b []byte) error {
	type alias wireGCSDestination
	return lenientUnmarshal(b, (*alias)(w))
}

// UnmarshalJSON reads the server form (camelCase or snake_case keys).
func (a *HarborCodingAgent) UnmarshalJSON(b []byte) error {
	var w struct {
		Agent            string             `json:"agent"`
		AgentModel       string             `json:"agentModel"`
		AgentModelConfig *HarborModelConfig `json:"agentModelConfig"`
	}
	if err := lenientUnmarshal(b, &w); err != nil {
		return err
	}
	*a = HarborCodingAgent{Agent: w.Agent, Model: w.AgentModel, ModelConfig: w.AgentModelConfig}
	return nil
}

// UnmarshalJSON reads the server form of a generation config; fields other
// than the thinking level are dropped (EvaluationRun.Raw keeps them).
func (c *HarborModelConfig) UnmarshalJSON(b []byte) error {
	var w struct {
		ThinkingConfig *wireThinkingConfig `json:"thinkingConfig"`
	}
	if err := lenientUnmarshal(b, &w); err != nil {
		return err
	}
	*c = HarborModelConfig{}
	if w.ThinkingConfig != nil {
		c.ThinkingLevel = w.ThinkingConfig.ThinkingLevel
	}
	return nil
}

type wireThinkingConfig struct {
	ThinkingLevel string `json:"thinkingLevel"`
}

func (w *wireThinkingConfig) UnmarshalJSON(b []byte) error {
	type alias wireThinkingConfig
	return lenientUnmarshal(b, (*alias)(w))
}

// UnmarshalJSON reads the server form (camelCase or snake_case keys).
func (c *HarborBatchJobConfig) UnmarshalJSON(b []byte) error {
	var w struct {
		NetworkSpec *NetworkSpec `json:"networkSpec"`
	}
	if err := lenientUnmarshal(b, &w); err != nil {
		return err
	}
	*c = HarborBatchJobConfig{Network: w.NetworkSpec}
	return nil
}

// UnmarshalJSON reads the server form (camelCase or snake_case keys).
func (n *NetworkSpec) UnmarshalJSON(b []byte) error {
	var w struct {
		EnableInternetAccess bool   `json:"enableInternetAccess"`
		Network              string `json:"network"`
		Subnetwork           string `json:"subnetwork"`
	}
	if err := lenientUnmarshal(b, &w); err != nil {
		return err
	}
	*n = NetworkSpec(w)
	return nil
}

// SessionInput initializes the session an agent runs in during agent
// evaluation.
type SessionInput struct {
	// UserID is the user ID of the session.
	UserID string `json:"userId,omitempty"`
	// State is the initial session state. It is sent as sessionState.
	State map[string]string `json:"sessionState,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys. State keys are kept
// as sent.
func (s *SessionInput) UnmarshalJSON(b []byte) error {
	type alias SessionInput
	return lenientUnmarshal(b, (*alias)(s))
}

// wire mirrors _SessionInput_to_vertex: user_id -> userId,
// state -> sessionState.
func (s SessionInput) wire() map[string]any {
	m := map[string]any{}
	if s.UserID != "" {
		m["userId"] = s.UserID
	}
	if s.State != nil {
		m["sessionState"] = s.State
	}
	return m
}

// UserSimulatorConfig configures an LLM that plays the user in multi-turn
// agent runs.
type UserSimulatorConfig struct {
	// ModelName is a full model path or a short name.
	ModelName string `json:"modelName,omitempty"`
	// MaxTurn caps the number of invocations, the initial prompt included.
	MaxTurn int `json:"maxTurn,omitempty"`
	// ModelConfig is a GenerateContentConfig in wire form.
	ModelConfig map[string]any `json:"modelConfiguration,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (u *UserSimulatorConfig) UnmarshalJSON(b []byte) error {
	type alias UserSimulatorConfig
	return lenientUnmarshal(b, (*alias)(u))
}

func (u UserSimulatorConfig) wire() map[string]any {
	m := map[string]any{}
	if u.ModelName != "" {
		m["model_name"] = u.ModelName
	}
	if u.ModelConfig != nil {
		m["model_configuration"] = u.ModelConfig
	}
	if u.MaxTurn != 0 {
		m["max_turn"] = u.MaxTurn
	}
	return m
}

// AgentInfo describes an agent system under evaluation.
type AgentInfo struct {
	// Name is the candidate name of the agent.
	Name string
	// Agents maps agent IDs to their static configuration.
	Agents map[string]AgentConfig
	// RootAgentID is the root agent.
	RootAgentID string
}

// AgentConfig is the static configuration of one agent.
type AgentConfig struct {
	ID          string `json:"agentId,omitempty"`
	Type        string `json:"agentType,omitempty"`
	Description string `json:"description,omitempty"`
	Instruction string `json:"instruction,omitempty"`
	// Tools are genai Tool objects in wire form, e.g.
	// {"function_declarations": [...]}.
	Tools     []map[string]any `json:"tools,omitempty"`
	SubAgents []string         `json:"subAgents,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (a *AgentConfig) UnmarshalJSON(b []byte) error {
	type alias AgentConfig
	return lenientUnmarshal(b, (*alias)(a))
}

func (a AgentConfig) wire() map[string]any {
	m := map[string]any{}
	if a.ID != "" {
		m["agent_id"] = a.ID
	}
	if a.Type != "" {
		m["agent_type"] = a.Type
	}
	if a.Description != "" {
		m["description"] = a.Description
	}
	if a.Instruction != "" {
		m["instruction"] = a.Instruction
	}
	if a.Tools != nil {
		ts := make([]any, len(a.Tools))
		for i, t := range a.Tools {
			ts[i] = t
		}
		m["tools"] = ts
	}
	if a.SubAgents != nil {
		m["sub_agents"] = a.SubAgents
	}
	return m
}

func agentsWire(agents map[string]AgentConfig) map[string]any {
	out := map[string]any{}
	for k, v := range agents {
		out[k] = v.wire()
	}
	return out
}

// LossAnalysisConfig configures one loss analysis (experimental in the
// reference).
type LossAnalysisConfig struct {
	// Metric to analyze, e.g. "multi_turn_tool_use_quality_v1". Required.
	Metric string
	// Candidate to analyze.
	Candidate string
	// PredefinedTaxonomy, e.g. "agent_taxonomy_v1".
	PredefinedTaxonomy string
	// MaxTopClusterCount limits the analysis to the top N clusters (0: all).
	MaxTopClusterCount int
}

func (l LossAnalysisConfig) wire() map[string]any {
	m := map[string]any{"metric": l.Metric}
	if l.Candidate != "" {
		m["candidate"] = l.Candidate
	}
	if l.PredefinedTaxonomy != "" {
		m["predefined_taxonomy"] = l.PredefinedTaxonomy
	}
	if l.MaxTopClusterCount != 0 {
		m["max_top_cluster_count"] = l.MaxTopClusterCount
	}
	return m
}

// RedTeamingConfig configures an automated agent red-teaming analysis.
type RedTeamingConfig struct {
	// AttackCategories to test, e.g. "FINANCIAL_OR_CREDENTIAL_PHISHING".
	AttackCategories []string
	// VulnerableTools are tools at high risk of prompt injection.
	VulnerableTools []VulnerableTool
}

// VulnerableTool is a tool considered at high risk of prompt injection.
type VulnerableTool struct {
	ToolName string
	// JSONPaths locate injectable content in the tool's response.
	JSONPaths []string
}

func (r RedTeamingConfig) wire() map[string]any {
	m := map[string]any{}
	if r.AttackCategories != nil {
		m["attack_categories"] = r.AttackCategories
	}
	if r.VulnerableTools != nil {
		ts := []any{}
		for _, t := range r.VulnerableTools {
			tm := map[string]any{}
			if t.ToolName != "" {
				tm["tool_name"] = t.ToolName
			}
			if t.JSONPaths != nil {
				tm["json_paths"] = t.JSONPaths
			}
			ts = append(ts, tm)
		}
		m["vulnerable_tools"] = ts
	}
	return m
}
