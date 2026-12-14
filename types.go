package evalsgo

import (
	"encoding/json"
	"time"
)

// ItemType is the type of an evaluation item.
type ItemType string

// Evaluation item types.
const (
	// ItemRequest is a request to evaluate.
	ItemRequest ItemType = "REQUEST"
	// ItemResult is the result of an evaluation.
	ItemResult ItemType = "RESULT"
	// ItemHarborTask is a Harbor task. Only a Harbor import
	// (Sets.ImportHarbor) creates items of this type, so Items.Create rejects it.
	ItemHarborTask ItemType = "HARBOR_TASK"
)

// RunState is the state of an evaluation run.
type RunState string

// Evaluation run states.
const (
	RunStateUnspecified       RunState = "UNSPECIFIED"
	RunStatePending           RunState = "PENDING"
	RunStateRunning           RunState = "RUNNING"
	RunStateSucceeded         RunState = "SUCCEEDED"
	RunStateFailed            RunState = "FAILED"
	RunStateCancelled         RunState = "CANCELLED"
	RunStateInference         RunState = "INFERENCE"
	RunStateGeneratingRubrics RunState = "GENERATING_RUBRICS"
)

// MergeStrategy says how the runs of an experiment relate.
type MergeStrategy string

// Experiment merge strategies.
const (
	// MergeSequentialHistory (the server default) treats runs as an
	// independent, sequential history.
	MergeSequentialHistory MergeStrategy = "SEQUENTIAL_HISTORY"
	// MergeSharedResultSet treats runs as parallel iterations contributing
	// to a shared result set.
	MergeSharedResultSet MergeStrategy = "SHARED_RESULT_SET"
)

// EncryptionSpec is the customer-managed encryption key of a resource.
type EncryptionSpec struct {
	KMSKeyName string `json:"kmsKeyName,omitempty"`
}

// EvaluationSet is a stored set of evaluation items.
type EvaluationSet struct {
	Name           string          `json:"name,omitempty"`
	DisplayName    string          `json:"displayName,omitempty"`
	Items          []string        `json:"evaluationItems,omitempty"`
	CreateTime     time.Time       `json:"createTime,omitempty"`
	UpdateTime     time.Time       `json:"updateTime,omitempty"`
	Metadata       map[string]any  `json:"metadata,omitempty"`
	EncryptionSpec *EncryptionSpec `json:"encryptionSpec,omitempty"`

	raw map[string]any
}

func (s *EvaluationSet) setRaw(m map[string]any) { s.raw = m }

// Raw returns the resource as returned by the server.
func (s *EvaluationSet) Raw() map[string]any { return s.raw }

// EvaluationItem is a single, immutable evaluation request or result.
type EvaluationItem struct {
	Name        string            `json:"name,omitempty"`
	DisplayName string            `json:"displayName,omitempty"`
	Type        ItemType          `json:"evaluationItemType,omitempty"`
	GCSURI      string            `json:"gcsUri,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	Metadata    map[string]any    `json:"metadata,omitempty"`
	CreateTime  time.Time         `json:"createTime,omitempty"`
	Error       *Status           `json:"error,omitempty"`
	// Request is the evaluated request. Items.Get loads it from GCSURI
	// for ItemRequest items, as the reference does.
	Request *ItemRequestPayload `json:"evaluationRequest,omitempty"`
	// Result is the evaluation result. Items.Get loads it from GCSURI for
	// ItemResult items, as the reference does.
	Result *ItemResultPayload `json:"evaluationResponse,omitempty"`

	raw        map[string]any
	payloadErr error
}

func (it *EvaluationItem) setRaw(m map[string]any) { it.raw = m }

// Raw returns the resource as returned by the server (without the payload
// loaded from Cloud Storage).
func (it *EvaluationItem) Raw() map[string]any { return it.raw }

// PayloadErr reports why the Cloud Storage payload of the item could not be
// loaded. Like the reference, Items.Get does not fail in that case; it
// leaves Request/Result empty.
func (it *EvaluationItem) PayloadErr() error { return it.payloadErr }

// ItemRequestPayload is a single evaluation request (EvaluationItemRequest).
type ItemRequestPayload struct {
	Prompt             *Prompt             `json:"prompt,omitempty"`
	GoldenResponse     *CandidateResponse  `json:"goldenResponse,omitempty"`
	CandidateResponses []CandidateResponse `json:"candidateResponses,omitempty"`
	Rubrics            map[string]any      `json:"rubrics,omitempty"`
	ExtraContext       map[string]any      `json:"extraContext,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (p *ItemRequestPayload) UnmarshalJSON(b []byte) error {
	type alias ItemRequestPayload
	return lenientUnmarshal(b, (*alias)(p))
}

// Prompt is the prompt of an evaluation request.
type Prompt struct {
	Text  string         `json:"text,omitempty"`
	Value map[string]any `json:"value,omitempty"`
	// TemplateValues are the values of prompt_template_data, keyed by
	// template variable; each value is a Content in wire form.
	TemplateValues map[string]any `json:"-"`
	UserScenario   map[string]any `json:"userScenario,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (p *Prompt) UnmarshalJSON(b []byte) error {
	type alias struct {
		Text               string         `json:"text,omitempty"`
		Value              map[string]any `json:"value,omitempty"`
		PromptTemplateData *struct {
			Values map[string]any `json:"values,omitempty"`
		} `json:"promptTemplateData,omitempty"`
		UserScenario map[string]any `json:"userScenario,omitempty"`
	}
	var a alias
	if err := lenientUnmarshal(b, &a); err != nil {
		return err
	}
	p.Text, p.Value, p.UserScenario = a.Text, a.Value, a.UserScenario
	if a.PromptTemplateData != nil {
		p.TemplateValues = a.PromptTemplateData.Values
	}
	return nil
}

// CandidateResponse is a response of a model or agent under test.
type CandidateResponse struct {
	Candidate string           `json:"candidate,omitempty"`
	Text      string           `json:"text,omitempty"`
	Value     map[string]any   `json:"value,omitempty"`
	Events    []map[string]any `json:"events,omitempty"`
	AgentData map[string]any   `json:"agentData,omitempty"`
	// Error is set (output only) when the model or agent failed to produce
	// a response.
	Error *Status `json:"error,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (r *CandidateResponse) UnmarshalJSON(b []byte) error {
	type alias CandidateResponse
	return lenientUnmarshal(b, (*alias)(r))
}

// ItemResultPayload is the result of evaluating one request
// (EvaluationItemResult).
type ItemResultPayload struct {
	// EvaluationRequest is the resource name of the evaluated request item.
	EvaluationRequest string              `json:"evaluationRequest,omitempty"`
	EvaluationRun     string              `json:"evaluationRun,omitempty"`
	Request           *ItemRequestPayload `json:"request,omitempty"`
	Metric            string              `json:"metric,omitempty"`
	CandidateResults  []CandidateResult   `json:"candidateResults,omitempty"`
	Metadata          map[string]any      `json:"metadata,omitempty"`
	// HarborTask is the Harbor task that was run (output only). It is set
	// for the results of runs over ItemHarborTask items.
	HarborTask *HarborTask `json:"harborTask,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (r *ItemResultPayload) UnmarshalJSON(b []byte) error {
	type alias ItemResultPayload
	return lenientUnmarshal(b, (*alias)(r))
}

// CandidateResult is the result of one metric for one candidate.
type CandidateResult struct {
	Candidate         string          `json:"candidate,omitempty"`
	Metric            string          `json:"metric,omitempty"`
	Score             *float64        `json:"score,omitempty"`
	Explanation       string          `json:"explanation,omitempty"`
	RubricVerdicts    []RubricVerdict `json:"rubricVerdicts,omitempty"`
	AdditionalResults map[string]any  `json:"additionalResults,omitempty"`
	// Error is set (output only) instead of Score when evaluating the
	// candidate for the metric failed.
	Error *Status `json:"error,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (r *CandidateResult) UnmarshalJSON(b []byte) error {
	type alias CandidateResult
	return lenientUnmarshal(b, (*alias)(r))
}

// HarborTask identifies a Harbor task.
type HarborTask struct {
	// Dataset is the Harbor dataset the task belongs to, in org/name
	// format without a version, e.g. "my-org/swebench-verified".
	Dataset string `json:"dataset,omitempty"`
	// Task is the Harbor task name, e.g. "django__django-15098".
	Task string `json:"task,omitempty"`
	// GCSURI is the Cloud Storage folder containing the task.
	GCSURI string `json:"gcsUri,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (t *HarborTask) UnmarshalJSON(b []byte) error {
	type alias HarborTask
	return lenientUnmarshal(b, (*alias)(t))
}

// RubricVerdict is the verdict of one rubric.
type RubricVerdict struct {
	EvaluatedRubric *Rubric `json:"evaluatedRubric,omitempty"`
	// Verdict is true for "pass".
	Verdict   bool   `json:"verdict"`
	Reasoning string `json:"reasoning,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (v *RubricVerdict) UnmarshalJSON(b []byte) error {
	type alias RubricVerdict
	return lenientUnmarshal(b, (*alias)(v))
}

// Rubric is a single testable criterion.
type Rubric struct {
	ID string `json:"rubricId,omitempty"`
	// Description is content.property.description.
	Description string `json:"-"`
	Type        string `json:"type,omitempty"`
	// Importance is HIGH, MEDIUM or LOW.
	Importance string `json:"importance,omitempty"`
}

// UnmarshalJSON accepts camelCase and snake_case keys.
func (r *Rubric) UnmarshalJSON(b []byte) error {
	type alias struct {
		ID      string `json:"rubricId,omitempty"`
		Content *struct {
			Property *struct {
				Description string `json:"description,omitempty"`
			} `json:"property,omitempty"`
		} `json:"content,omitempty"`
		Type       string `json:"type,omitempty"`
		Importance string `json:"importance,omitempty"`
	}
	var a alias
	if err := lenientUnmarshal(b, &a); err != nil {
		return err
	}
	r.ID, r.Type, r.Importance = a.ID, a.Type, a.Importance
	if a.Content != nil && a.Content.Property != nil {
		r.Description = a.Content.Property.Description
	}
	return nil
}

func (r Rubric) wire() map[string]any {
	m := map[string]any{}
	if r.ID != "" {
		m["rubric_id"] = r.ID
	}
	if r.Description != "" {
		m["content"] = map[string]any{"property": map[string]any{"description": r.Description}}
	}
	if r.Type != "" {
		m["type"] = r.Type
	}
	if r.Importance != "" {
		m["importance"] = r.Importance
	}
	return m
}

// EvaluationRun is a server-side evaluation run.
type EvaluationRun struct {
	Name                  string            `json:"name,omitempty"`
	DisplayName           string            `json:"displayName,omitempty"`
	State                 RunState          `json:"state,omitempty"`
	CreateTime            time.Time         `json:"createTime,omitempty"`
	CompletionTime        time.Time         `json:"completionTime,omitempty"`
	Error                 *Status           `json:"error,omitempty"`
	EvaluationSetSnapshot string            `json:"evaluationSetSnapshot,omitempty"`
	Labels                map[string]string `json:"labels,omitempty"`
	Metadata              map[string]any    `json:"metadata,omitempty"`
	// DataSource is what the run evaluates.
	DataSource DataSource `json:"dataSource"`
	// Results is set once the run has results (wire: evaluationResults).
	Results *RunResults `json:"evaluationResults,omitempty"`
	// InferenceConfigs maps candidate names to their inference config.
	InferenceConfigs map[string]InferenceConfig `json:"inferenceConfigs,omitempty"`
	EncryptionSpec   *EncryptionSpec            `json:"encryptionSpec,omitempty"`
	// ServiceAccount is the service account the run uses to access Google
	// Cloud resources; Harbor tasks run as it.
	ServiceAccount string `json:"serviceAccount,omitempty"`
	// ResultItems is filled by Runs.Get with WithResultItems.
	ResultItems []*EvaluationItem `json:"-"`

	raw map[string]any
}

func (r *EvaluationRun) setRaw(m map[string]any) { r.raw = m }

// Raw returns the run as returned by the server (evaluationConfig,
// analysisConfigs and other fields not typed here live in it).
func (r *EvaluationRun) Raw() map[string]any { return r.raw }

// Done reports whether the run reached a final state (succeeded, failed or
// cancelled).
func (r *EvaluationRun) Done() bool {
	switch r.State {
	case RunStateSucceeded, RunStateFailed, RunStateCancelled:
		return true
	}
	return false
}

// RunResults are the results of an evaluation run.
type RunResults struct {
	// EvaluationSet holds the item-level results.
	EvaluationSet string `json:"evaluationSet,omitempty"`
	// SummaryMetrics is the run-level summary in wire form.
	SummaryMetrics map[string]any `json:"summaryMetrics,omitempty"`
}

// EvaluationExperiment groups evaluation runs.
type EvaluationExperiment struct {
	Name          string            `json:"name,omitempty"`
	DisplayName   string            `json:"displayName,omitempty"`
	Runs          []string          `json:"evaluationRuns,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	MergeStrategy MergeStrategy     `json:"mergeStrategy,omitempty"`
	Metadata      map[string]any    `json:"metadata,omitempty"`
	CreateTime    time.Time         `json:"createTime,omitempty"`
	UpdateTime    time.Time         `json:"updateTime,omitempty"`

	raw map[string]any
}

func (e *EvaluationExperiment) setRaw(m map[string]any) { e.raw = m }

// Raw returns the experiment as returned by the server.
func (e *EvaluationExperiment) Raw() map[string]any { return e.raw }

// EvaluationMetric is a metric definition registered on the server.
type EvaluationMetric struct {
	Name        string `json:"name,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Description string `json:"description,omitempty"`
	// Spec is the metric configuration (a UnifiedMetric) in wire form.
	Spec           map[string]any  `json:"metric,omitempty"`
	EncryptionSpec *EncryptionSpec `json:"encryptionSpec,omitempty"`

	raw map[string]any
}

func (m *EvaluationMetric) setRaw(r map[string]any) { m.raw = r }

// Raw returns the metric as returned by the server.
func (m *EvaluationMetric) Raw() map[string]any { return m.raw }

var _ json.Unmarshaler = (*Prompt)(nil)
