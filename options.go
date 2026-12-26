package evalsgo

import "strings"

// Option is an optional argument to a call. Each option documents which
// calls accept it; passing it to any other call fails before anything is
// sent.
type Option struct {
	name  string
	calls []string // operations accepting this option
	apply func(*callConfig)
}

type callConfig struct {
	displayName   *string
	description   *string
	labels        map[string]string
	metadata      map[string]any
	mergeStrategy MergeStrategy
	encryptionKey string
	serviceAcct   string
	overwrite     *string
	updateMask    []string

	pageSize  int
	pageToken string
	filter    *string
	orderBy   *string

	experiment       string
	agent            string
	agentInfo        *AgentInfo
	userSimulator    *UserSimulatorConfig
	inference        map[string]InferenceConfig
	inferenceOrder   []string
	lossMetrics      []Metric
	lossConfigs      []LossAnalysisConfig
	redTeaming       *RedTeamingConfig
	crossRegion      bool
	autorater        *AutoraterConfig
	resultItems      bool
	raw              []func(map[string]any)
	noValidate       bool
	lossMetricsSet   bool
	lossConfigsSet   bool
	inferenceSetFlag bool
}

// Operation names used to check where an option applies.
const (
	opSetsCreate   = "Sets.Create"
	opSetsGet      = "Sets.Get"
	opSetsList     = "Sets.List"
	opSetsDelete   = "Sets.Delete"
	opSetsImport   = "Sets.Import"
	opSetsHarbor   = "Sets.ImportHarbor"
	opSetsImportOp = "Sets.GetImportOperation"
	opItemsCreate  = "Items.Create"
	opItemsGet     = "Items.Get"
	opRunsCreate   = "Runs.Create"
	opRunsGet      = "Runs.Get"
	opExpCreate    = "Experiments.Create"
	opExpGet       = "Experiments.Get"
	opExpList      = "Experiments.List"
	opExpUpdate    = "Experiments.Update"
	opExpDelete    = "Experiments.Delete"
	opMetricCreate = "Metrics.Create"
	opMetricGet    = "Metrics.Get"
	opMetricList   = "Metrics.List"
	opMetricDelete = "Metrics.Delete"
	opScore        = "Score"
)

var allOps = []string{
	opSetsCreate, opSetsGet, opSetsList, opSetsDelete, opSetsImport, opSetsHarbor, opSetsImportOp,
	opItemsCreate, opItemsGet, opRunsCreate, opRunsGet,
	opExpCreate, opExpGet, opExpList, opExpUpdate, opExpDelete,
	opMetricCreate, opMetricGet, opMetricList, opMetricDelete, opScore,
}

func collect(op string, opts []Option) (*callConfig, error) {
	cc := &callConfig{}
	for _, o := range opts {
		if o.apply == nil {
			return nil, invalid(op, "options", "zero Option value")
		}
		ok := false
		for _, c := range o.calls {
			if c == op {
				ok = true
				break
			}
		}
		if !ok {
			return nil, invalid(op, o.name, "option is not supported by %s (accepted by: %s)", op, strings.Join(o.calls, ", "))
		}
		o.apply(cc)
	}
	return cc, nil
}

// WithDisplayName sets the display name of the resource being created or
// updated. Accepted by Sets.Create, Sets.Import and Sets.ImportHarbor (the
// imported set), Items.Create, Runs.Create, Experiments.Create,
// Experiments.Update and Metrics.Create.
func WithDisplayName(name string) Option {
	return Option{"WithDisplayName", []string{opSetsCreate, opSetsImport, opSetsHarbor, opItemsCreate, opRunsCreate, opExpCreate, opExpUpdate, opMetricCreate},
		func(c *callConfig) { c.displayName = &name }}
}

// WithDescription sets the description of a registered metric. Accepted by
// Metrics.Create.
func WithDescription(d string) Option {
	return Option{"WithDescription", []string{opMetricCreate}, func(c *callConfig) { c.description = &d }}
}

// WithLabels sets resource labels. Accepted by Runs.Create,
// Experiments.Create and Experiments.Update.
func WithLabels(labels map[string]string) Option {
	return Option{"WithLabels", []string{opRunsCreate, opExpCreate, opExpUpdate}, func(c *callConfig) {
		if c.labels == nil {
			c.labels = map[string]string{}
		}
		for k, v := range labels {
			c.labels[k] = v
		}
	}}
}

// WithMetadata sets free-form metadata. Accepted by Experiments.Create,
// Experiments.Update, Sets.Import and Sets.ImportHarbor (metadata of the
// imported set).
func WithMetadata(md map[string]any) Option {
	return Option{"WithMetadata", []string{opExpCreate, opExpUpdate, opSetsImport, opSetsHarbor}, func(c *callConfig) { c.metadata = md }}
}

// WithOverwrite makes Sets.ImportHarbor replace the items of an existing
// evaluation set instead of creating a new one. setName is the full resource
// name (projects/{p}/locations/{l}/evaluationSets/{id}) of a set that was
// itself imported from a Harbor dataset; it is sent as given. If that set has
// an encryption key, pass the same key with WithEncryptionKey; if it has none,
// leave WithEncryptionKey out. It cannot be combined with WithDisplayName or
// WithMetadata, which the server would ignore. Accepted by Sets.ImportHarbor.
func WithOverwrite(setName string) Option {
	return Option{"WithOverwrite", []string{opSetsHarbor}, func(c *callConfig) { c.overwrite = &setName }}
}

// WithMergeStrategy sets the merge strategy of an experiment. Accepted by
// Experiments.Create and Experiments.Update.
func WithMergeStrategy(s MergeStrategy) Option {
	return Option{"WithMergeStrategy", []string{opExpCreate, opExpUpdate}, func(c *callConfig) { c.mergeStrategy = s }}
}

// WithUpdateMask sets the field paths an update touches (joined with ","
// into updateMask, e.g. "display_name"). Accepted by Experiments.Update.
func WithUpdateMask(paths ...string) Option {
	return Option{"WithUpdateMask", []string{opExpUpdate}, func(c *callConfig) { c.updateMask = append(c.updateMask, paths...) }}
}

// WithEncryptionKey secures the created resource with a customer-managed
// Cloud KMS key (encryptionSpec.kms_key_name). With WithOverwrite it must
// instead match the key of the existing set. Accepted by Sets.Create,
// Sets.ImportHarbor (the imported set), Runs.Create and Metrics.Create.
func WithEncryptionKey(kmsKeyName string) Option {
	return Option{"WithEncryptionKey", []string{opSetsCreate, opSetsHarbor, opRunsCreate, opMetricCreate}, func(c *callConfig) { c.encryptionKey = kmsKeyName }}
}

// WithServiceAccount sets the service account the evaluation run uses to
// access Google Cloud resources (serviceAccount, e.g.
// "eval-runner@my-project.iam.gserviceaccount.com"). Required when an
// inference config sets HarborRun; the Harbor tasks run as it. Accepted by
// Runs.Create.
func WithServiceAccount(email string) Option {
	return Option{"WithServiceAccount", []string{opRunsCreate}, func(c *callConfig) { c.serviceAcct = email }}
}

// WithPageSize sets the page size of a list call. Accepted by all List calls.
func WithPageSize(n int) Option {
	return Option{"WithPageSize", []string{opSetsList, opExpList, opMetricList}, func(c *callConfig) { c.pageSize = n }}
}

// WithPageToken resumes a list call from a page token. Accepted by all List
// calls.
func WithPageToken(token string) Option {
	return Option{"WithPageToken", []string{opSetsList, opExpList, opMetricList}, func(c *callConfig) { c.pageToken = token }}
}

// WithFilter sets an AIP-160 filter, e.g. `display_name="my_dataset"`.
// Accepted by all List calls.
func WithFilter(filter string) Option {
	return Option{"WithFilter", []string{opSetsList, opExpList, opMetricList}, func(c *callConfig) { c.filter = &filter }}
}

// WithOrderBy sets the sort order, e.g. "create_time desc". Accepted by all
// List calls.
func WithOrderBy(orderBy string) Option {
	return Option{"WithOrderBy", []string{opSetsList, opExpList, opMetricList}, func(c *callConfig) { c.orderBy = &orderBy }}
}

// WithCrossRegionModel allows models (inference or judge) to be served from
// other regions (allowCrossRegionModel). Accepted by Runs.Create and Score.
func WithCrossRegionModel() Option {
	return Option{"WithCrossRegionModel", []string{opRunsCreate, opScore}, func(c *callConfig) { c.crossRegion = true }}
}

// WithAutorater sets the judge (autorater) configuration of a Score call.
// Accepted by Score.
func WithAutorater(cfg AutoraterConfig) Option {
	return Option{"WithAutorater", []string{opScore}, func(c *callConfig) { c.autorater = &cfg }}
}

// WithRaw registers a hook that edits the outgoing JSON body right before it
// is sent, so new API fields are usable before this package knows them. The
// body uses the wire keys documented in DECISIONS.md. Validation of the body
// still runs after the hooks unless WithoutValidation is also given.
// Accepted by every call.
func WithRaw(hook func(body map[string]any)) Option {
	return Option{"WithRaw", allOps, func(c *callConfig) { c.raw = append(c.raw, hook) }}
}

// WithoutValidation skips the request-body checks that otherwise run after
// WithRaw hooks (for example "exactly one import source"). Input checks on Go
// arguments still run, except Runs.Create's Harbor service-account
// requirement, which a WithRaw hook may supply. Accepted by every call.
func WithoutValidation() Option {
	return Option{"WithoutValidation", allOps, func(c *callConfig) { c.noValidate = true }}
}

// WithExperiment groups the run under an existing evaluation experiment
// (resource name). Without it, Runs.Create first creates a new experiment, as
// the reference does, so the run is visible in the console. Accepted by
// Runs.Create.
func WithExperiment(name string) Option {
	return Option{"WithExperiment", []string{opRunsCreate}, func(c *callConfig) { c.experiment = name }}
}

// WithAgent sets the agent under evaluation: an Agent Engine resource
// (projects/p/locations/l/reasoningEngines/id) or a Gemini Agent resource
// (projects/p/locations/l/agents/id). Accepted by Runs.Create.
func WithAgent(resourceName string) Option {
	return Option{"WithAgent", []string{opRunsCreate}, func(c *callConfig) { c.agent = resourceName }}
}

// WithAgentInfo describes the agent system under evaluation. It cannot be
// combined with WithInferenceConfig. Accepted by Runs.Create.
func WithAgentInfo(info AgentInfo) Option {
	return Option{"WithAgentInfo", []string{opRunsCreate}, func(c *callConfig) { c.agentInfo = &info }}
}

// WithUserSimulator configures the user simulator used for multi-turn agent
// runs when inference configs are built from WithAgent/WithAgentInfo.
// MaxTurn defaults to 5. Accepted by Runs.Create.
func WithUserSimulator(cfg UserSimulatorConfig) Option {
	return Option{"WithUserSimulator", []string{opRunsCreate}, func(c *callConfig) { c.userSimulator = &cfg }}
}

// WithInferenceConfig adds the inference config of one candidate. It can be
// repeated for several candidates and cannot be combined with
// WithAgentInfo. Accepted by Runs.Create.
func WithInferenceConfig(candidate string, cfg InferenceConfig) Option {
	return Option{"WithInferenceConfig", []string{opRunsCreate}, func(c *callConfig) {
		if c.inference == nil {
			c.inference = map[string]InferenceConfig{}
		}
		if _, ok := c.inference[candidate]; !ok {
			c.inferenceOrder = append(c.inferenceOrder, candidate)
		}
		c.inference[candidate] = cfg
		c.inferenceSetFlag = true
	}}
}

// WithLossAnalysisMetrics (experimental in the reference) asks for loss
// analysis on the given metrics; the candidate is inferred when the run has
// exactly one candidate. It cannot be combined with WithLossAnalysisConfigs.
// Accepted by Runs.Create.
func WithLossAnalysisMetrics(metrics ...Metric) Option {
	return Option{"WithLossAnalysisMetrics", []string{opRunsCreate}, func(c *callConfig) {
		c.lossMetrics = append(c.lossMetrics, metrics...)
		c.lossMetricsSet = true
	}}
}

// WithLossAnalysisConfigs (experimental in the reference) gives full control
// over loss analysis. It cannot be combined with WithLossAnalysisMetrics.
// Accepted by Runs.Create.
func WithLossAnalysisConfigs(cfgs ...LossAnalysisConfig) Option {
	return Option{"WithLossAnalysisConfigs", []string{opRunsCreate}, func(c *callConfig) {
		c.lossConfigs = append(c.lossConfigs, cfgs...)
		c.lossConfigsSet = true
	}}
}

// WithRedTeaming adds an automated agent red-teaming analysis to the run.
// Accepted by Runs.Create.
func WithRedTeaming(cfg RedTeamingConfig) Option {
	return Option{"WithRedTeaming", []string{opRunsCreate}, func(c *callConfig) { c.redTeaming = &cfg }}
}

// WithResultItems makes Runs.Get also fetch the evaluation set holding the
// run's item-level results and every item in it (EvaluationRun.ResultItems).
// Accepted by Runs.Get.
func WithResultItems() Option {
	return Option{"WithResultItems", []string{opRunsGet}, func(c *callConfig) { c.resultItems = true }}
}
