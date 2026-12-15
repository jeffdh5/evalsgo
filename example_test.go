package evalsgo_test

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jeffdh5/evalsgo"

	"google.golang.org/genai"
)

// demo starts the fake service and a client pointed at it.
func demo() (context.Context, *fake, *evalsgo.Client) {
	f := startFake()
	ctx := context.Background()
	return ctx, f, newClient(ctx, f)
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// ---- client ------------------------------------------------------------------

func ExampleNewClient() {
	f := startFake()
	defer f.Close()
	ctx := context.Background()
	c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
		Backend:  genai.BackendVertexAI,
		Project:  "my-project",
		Location: "us-central1",
		// Only needed to talk to the local fake:
		HTTPClient:  f.Client(),
		HTTPOptions: genai.HTTPOptions{BaseURL: f.URL},
	})
	check(err)
	set, err := c.Sets.Get(ctx, "111")
	check(err)
	fmt.Println(set.DisplayName)
	// Output: golden set
}

func ExampleWithStorageBaseURL() {
	f := startFake()
	defer f.Close()
	ctx := context.Background()
	c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
		Project: "my-project", Location: "us-central1",
		HTTPClient: f.Client(), HTTPOptions: genai.HTTPOptions{BaseURL: f.URL},
	}, evalsgo.WithStorageBaseURL(f.URL+"/"))
	check(err)
	it, err := c.Items.Get(ctx, "1")
	check(err)
	fmt.Println(it.Request.Prompt.Text)
	// Output: What is the capital of France?
}

func ExampleClient() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Experiments.List(ctx)
	check(err)
	fmt.Println(page.Items[0].DisplayName)
	// Output: baseline
}

func ExampleClientOption() {
	var opts []evalsgo.ClientOption
	opts = append(opts, evalsgo.WithStorageBaseURL("https://storage.example.internal/"))
	fmt.Println(len(opts))
	// Output: 1
}

func ExampleClient_Score() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pointwise(
		"Does '{response}' answer '{prompt}'? Score 1-5.",
		`{"prompt": "What is the capital of France?", "response": "Paris"}`))
	check(err)
	score, _ := res.Score()
	why, _ := res.Explanation()
	fmt.Println(score, why)
	// Output: 4 Correct and concise.
}

func ExampleError() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET evaluationSets/missing"] = "!"
	_, err := c.Sets.Get(ctx, "missing")
	var e *evalsgo.Error
	var apiErr genai.APIError
	fmt.Println(errors.As(err, &e), e.Op, errors.As(err, &apiErr), apiErr.Code)
	// Output: true Sets.Get true 404
}

func ExampleError_Error() {
	err := &evalsgo.Error{Op: "Items.Create", Field: "gcs_uri", Msg: "cannot be empty"}
	fmt.Println(err.Error())
	// Output: evalsgo: Items.Create: gcs_uri: cannot be empty
}

func ExampleError_Unwrap() {
	cause := genai.APIError{Code: 403, Message: "denied"}
	err := &evalsgo.Error{Op: "Runs.Get", Err: cause}
	var apiErr genai.APIError
	fmt.Println(errors.As(err.Unwrap(), &apiErr), apiErr.Code)
	// Output: true 403
}

func ExampleStatus() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET evaluationItems/7"] = `{"name":"x","error":{"code":3,"message":"bad payload"}}`
	it, err := c.Items.Get(ctx, "7")
	check(err)
	fmt.Println(it.Error.Code, it.Error.Message)
	// Output: 3 bad payload
}

// ---- options -----------------------------------------------------------------

func ExampleOption() {
	ctx, f, c := demo()
	defer f.Close()
	// Options are checked against the call before anything is sent.
	_, err := c.Sets.Create(ctx, nil, evalsgo.WithLabels(map[string]string{"a": "b"}))
	fmt.Println(err != nil, len(f.requests()))
	// Output: true 0
}

func ExampleWithDisplayName() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Create(ctx, evalsgo.WithDisplayName("prompt v2"))
	check(err)
	fmt.Println(exp.DisplayName)
	// Output: prompt v2
}

func ExampleWithDescription() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Metrics.Create(ctx, evalsgo.LLM("tone", "Rate the tone of {response}"), evalsgo.WithDescription("Checks tone"))
	check(err)
	fmt.Println(f.last().Body["description"])
	// Output: Checks tone
}

func ExampleWithLabels() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Create(ctx, evalsgo.WithLabels(map[string]string{"team": "evals"}))
	check(err)
	fmt.Println(exp.Labels["team"])
	// Output: evals
}

func ExampleWithMetadata() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Experiments.Create(ctx, evalsgo.WithMetadata(map[string]any{"commit": "abc123"}))
	check(err)
	fmt.Println(f.last().Body["metadata"])
	// Output: map[commit:abc123]
}

func ExampleWithMergeStrategy() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Create(ctx, evalsgo.WithMergeStrategy(evalsgo.MergeSharedResultSet))
	check(err)
	fmt.Println(exp.MergeStrategy)
	// Output: SHARED_RESULT_SET
}

func ExampleWithUpdateMask() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Experiments.Update(ctx, "exp-1", evalsgo.WithDisplayName("renamed"), evalsgo.WithUpdateMask("display_name"))
	check(err)
	fmt.Println(f.last().Query)
	// Output: updateMask=display_name
}

func ExampleWithEncryptionKey() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Create(ctx, nil, evalsgo.WithEncryptionKey(kms))
	check(err)
	fmt.Println(set.EncryptionSpec.KMSKeyName == kms)
	// Output: true
}

func ExampleWithPageSize() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Sets.List(ctx, evalsgo.WithPageSize(5))
	check(err)
	fmt.Println(f.last().Query)
	// Output: pageSize=5
}

func ExampleWithPageToken() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Metrics.List(ctx, evalsgo.WithPageToken("page2"))
	check(err)
	fmt.Println(f.last().Query)
	// Output: pageToken=page2
}

func ExampleWithFilter() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Metrics.List(ctx, evalsgo.WithFilter(`display_name="tone-check-v1"`))
	check(err)
	fmt.Println(page.Items[0].DisplayName)
	// Output: tone-check-v1
}

func ExampleWithOrderBy() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Experiments.List(ctx, evalsgo.WithOrderBy("create_time desc"))
	check(err)
	fmt.Println(f.last().Query)
	// Output: orderBy=create_time+desc
}

func ExampleWithCrossRegionModel() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "Hi"}, evalsgo.Predefined(evalsgo.Safety)), evalsgo.WithCrossRegionModel())
	check(err)
	fmt.Println(f.last().Body["allowCrossRegionModel"])
	// Output: true
}

func ExampleWithAutorater() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.Pairwise("Better: {baseline_response} or {candidate_response}?", `{"baseline_response":"a","candidate_response":"b"}`),
		evalsgo.WithAutorater(evalsgo.AutoraterConfig{SamplingCount: 2}))
	check(err)
	fmt.Println(f.last().Body["autoraterConfig"])
	// Output: map[sampling_count:2]
}

func ExampleWithRaw() {
	ctx, f, c := demo()
	defer f.Close()
	// Use a field this package does not know yet.
	_, err := c.Experiments.Create(ctx, evalsgo.WithRaw(func(body map[string]any) {
		body["description"] = "added on day 0"
	}))
	check(err)
	fmt.Println(f.last().Body["description"])
	// Output: added on day 0
}

func ExampleWithoutValidation() {
	ctx, f, c := demo()
	defer f.Close()
	twoSources := evalsgo.WithRaw(func(b map[string]any) { b["gcsSource"] = map[string]any{"gcs_uri": "gs://b/x"} })
	src := evalsgo.ImportFromCloudTrace("my-project", []string{"t1"}, nil)
	_, err := c.Sets.Import(ctx, src, "gs://b/out/", twoSources)
	fmt.Println(err != nil)
	_, err = c.Sets.Import(ctx, src, "gs://b/out/", twoSources, evalsgo.WithoutValidation())
	fmt.Println(err)
	// Output:
	// true
	// <nil>
}

func ExampleWithExperiment() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out",
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality)}, evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	check(err)
	fmt.Println(len(f.requests()), f.last().Body["evaluationExperiment"] == res+"evaluationExperiments/exp-1")
	// Output: 1 true
}

func ExampleWithAgent() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out",
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.FinalResponseQuality)},
		evalsgo.WithAgent("projects/123/locations/us-central1/reasoningEngines/456"))
	check(err)
	fmt.Println(run.InferenceConfigs["candidate-1"].AgentRun.AgentEngine, run.Labels["vertex-ai-evaluation-agent-engine-id"])
	// Output: projects/123/locations/us-central1/reasoningEngines/456 456
}

func ExampleWithAgentInfo() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out", nil,
		evalsgo.WithAgentInfo(agentInfo()), evalsgo.WithAgent("projects/123/locations/us-central1/reasoningEngines/456"))
	check(err)
	fmt.Println(run.InferenceConfigs["agent-1"].Agents["agent-1"].Instruction)
	// Output: agent-1 instruction
}

func ExampleWithUserSimulator() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out", nil,
		evalsgo.WithAgent("projects/p/locations/global/agents/travel"),
		evalsgo.WithUserSimulator(evalsgo.UserSimulatorConfig{ModelName: "gemini-2.5-flash", MaxTurn: 3}))
	check(err)
	ar := run.InferenceConfigs["candidate-1"].AgentRun
	fmt.Println(ar.GeminiAgent, ar.UserSimulator.MaxTurn)
	// Output: projects/p/locations/global/agents/travel 3
}

func ExampleWithInferenceConfig() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out",
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality)},
		evalsgo.WithInferenceConfig("flash", evalsgo.InferenceConfig{Model: "gemini-2.5-flash", PromptTemplate: evalsgo.InlineTemplate("{prompt}")}))
	check(err)
	fmt.Println(run.InferenceConfigs["flash"].Model)
	// Output: projects/my-project/locations/us-central1/publishers/google/models/gemini-2.5-flash
}

func ExampleWithLossAnalysisMetrics() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out", nil,
		evalsgo.WithAgent("projects/123/locations/us-central1/reasoningEngines/456"),
		evalsgo.WithLossAnalysisMetrics(evalsgo.Predefined(evalsgo.MultiTurnTaskSuccess)))
	check(err)
	cfg := f.last().Body["evaluationConfig"].(map[string]any)
	fmt.Println(cfg["lossAnalysisConfig"])
	// Output: [map[candidate:candidate-1 metric:multi_turn_task_success_v2]]
}

func ExampleWithLossAnalysisConfigs() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), "gs://b/out", nil,
		evalsgo.WithLossAnalysisConfigs(evalsgo.LossAnalysisConfig{Metric: "multi_turn_task_success_v1", Candidate: "agent-1", MaxTopClusterCount: 5}))
	check(err)
	cfg := f.last().Body["evaluationConfig"].(map[string]any)
	fmt.Println(cfg["lossAnalysisConfig"])
	// Output: [map[candidate:agent-1 max_top_cluster_count:5 metric:multi_turn_task_success_v1]]
}

func ExampleWithRedTeaming() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("111"), "gs://b/out", nil,
		evalsgo.WithExperiment("exp-1"),
		evalsgo.WithRedTeaming(evalsgo.RedTeamingConfig{AttackCategories: []string{"FINANCIAL_OR_CREDENTIAL_PHISHING"}}))
	check(err)
	fmt.Println(f.last().Body["analysisConfigs"])
	// Output: [map[red_teaming_analysis_config:map[attack_categories:[FINANCIAL_OR_CREDENTIAL_PHISHING]]]]
}

func ExampleWithResultItems() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, "9", evalsgo.WithResultItems())
	check(err)
	fmt.Println(len(run.ResultItems), run.ResultItems[1].Type)
	// Output: 2 RESULT
}

// ---- pages and operations --------------------------------------------------------

func ExamplePage() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Sets.List(ctx, evalsgo.WithPageSize(2))
	check(err)
	fmt.Println(len(page.Items), page.NextPageToken)
	// Output: 2 page2
}

func ExamplePage_Next() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET evaluationSets"] = `{"evaluationSets":[{"name":"a"}]}`
	page, err := c.Sets.List(ctx)
	check(err)
	_, err = page.Next(ctx)
	fmt.Println(err == evalsgo.ErrPageDone)
	// Output: true
}

func ExamplePage_All() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Experiments.List(ctx)
	check(err)
	for exp, err := range page.All(ctx) {
		check(err)
		fmt.Println(exp.Name)
	}
	// Output: projects/my-project/locations/us-central1/evaluationExperiments/exp-1
}

func ExampleOperation() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.Delete(ctx, "111")
	check(err)
	fmt.Println(op.Name, op.Done)
	// Output: projects/my-project/locations/us-central1/operations/del-1 true
}

func ExampleOperation_Wait() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.Import(ctx, evalsgo.ImportFromGCS("gs://b/in.jsonl", evalsgo.ImportSchema{DataFormat: "JSONL"}), "gs://b/out/")
	check(err)
	op, err = op.Wait(ctx)
	check(err)
	set, _ := op.ImportedSet()
	fmt.Println(op.Done, set)
	// Output: true projects/my-project/locations/us-central1/evaluationSets/333
}

func ExampleOperation_Poll() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.Import(ctx, evalsgo.ImportFromCloudTrace("my-project", []string{"t1"}, nil), "gs://b/out/")
	check(err)
	done, err := op.Poll(ctx)
	check(err)
	fmt.Println(done)
	// Output: true
}

func ExampleOperation_ImportedSet() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.GetImportOperation(ctx, "projects/my-project/locations/us-central1/evaluationSets/333/operations/imp-1")
	check(err)
	if set, ok := op.ImportedSet(); ok {
		fmt.Println(set)
	}
	// Output: projects/my-project/locations/us-central1/evaluationSets/333
}

func ExampleSets_GetImportOperation() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset")
	check(err)
	// Later, possibly in another process: resume from the stored name.
	op, err = c.Sets.GetImportOperation(ctx, op.Name)
	check(err)
	fmt.Println(op.Done)
	// Output: true
}

func ExampleOperation_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Metrics.Delete(ctx, "42")
	check(err)
	fmt.Println(op.Raw()["done"])
	// Output: true
}

// ---- evaluation sets ------------------------------------------------------------------

func ExampleSets() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Create(ctx, []string{res + "evaluationItems/1"}, evalsgo.WithDisplayName("golden"))
	check(err)
	fmt.Println(set.Name)
	// Output: projects/my-project/locations/us-central1/evaluationSets/111
}

func ExampleSets_Create() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Create(ctx, []string{res + "evaluationItems/1", res + "evaluationItems/2"}, evalsgo.WithDisplayName("test_eval_set"))
	check(err)
	fmt.Println(set.DisplayName, len(set.Items))
	// Output: test_eval_set 2
}

func ExampleSets_Get() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Get(ctx, res+"evaluationSets/111")
	check(err)
	fmt.Println(f.last().Path, set.Items[0])
	// Output: evaluationSets/111 projects/my-project/locations/us-central1/evaluationItems/1
}

func ExampleSets_List() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Sets.List(ctx, evalsgo.WithFilter(`display_name="a"`))
	check(err)
	fmt.Println(page.Items[0].DisplayName)
	// Output: a
}

func ExampleSets_Delete() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.Delete(ctx, res+"evaluationSets/111")
	check(err)
	fmt.Println(f.last().Method, f.last().Path, op.Done)
	// Output: DELETE evaluationSets/111 true
}

func ExampleSets_Import() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.Import(ctx,
		evalsgo.ImportFromCloudTrace("my-project", nil, []string{"session-1"}),
		"gs://my-bucket/imports/",
		evalsgo.WithDisplayName("traces"))
	check(err)
	op, err = op.Wait(ctx)
	check(err)
	fmt.Println(op.Done)
	// Output: true
}

func ExampleSets_ImportHarbor() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Sets.ImportHarbor(ctx, "gs://my-bucket/harbor/swebench", evalsgo.WithDisplayName("swebench"))
	check(err)
	fmt.Println(f.last().Body["harborDataset"], f.last().Body["gcsDestination"])
	op, err = op.Wait(ctx)
	check(err)
	fmt.Println(op.Done)
	// Output:
	// map[gcs_uri:gs://my-bucket/harbor/swebench] <nil>
	// true
}

func ExampleWithOverwrite() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Sets.ImportHarbor(ctx, "gs://my-bucket/harbor/swebench",
		evalsgo.WithOverwrite("projects/my-project/locations/us-central1/evaluationSets/456"))
	check(err)
	fmt.Println(f.last().Body["importMode"], f.last().Body["evaluationSet"])
	// Output: OVERWRITE map[name:projects/my-project/locations/us-central1/evaluationSets/456]
}

func ExampleImportSource() {
	sources := []evalsgo.ImportSource{
		evalsgo.ImportFromGCS("gs://b/in.jsonl", evalsgo.ImportSchema{}),
		evalsgo.ImportInline([]byte(`{"prompt":"hi"}`), evalsgo.ImportSchema{DataFormat: "JSONL"}),
		evalsgo.ImportFromCloudTrace("my-project", []string{"t1"}, nil),
	}
	fmt.Println(len(sources))
	// Output: 3
}

func ExampleImportFromGCS() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Sets.Import(ctx, evalsgo.ImportFromGCS("gs://b/in.jsonl", evalsgo.ImportSchema{DataFormat: "JSONL"}), "gs://b/out/")
	check(err)
	fmt.Println(f.last().Body["gcsSource"])
	// Output: map[gcs_uri:gs://b/in.jsonl import_schema_config:map[data_format:JSONL]]
}

func ExampleImportInline() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Sets.Import(ctx, evalsgo.ImportInline([]byte("{}"), evalsgo.ImportSchema{}), "gs://b/out/")
	check(err)
	fmt.Println(f.last().Body["inlineSource"])
	// Output: map[content:e30=]
}

func ExampleImportFromCloudTrace() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Sets.Import(ctx, evalsgo.ImportFromCloudTrace("my-project", []string{"t1"}, []string{"s1"}), "gs://b/out/")
	check(err)
	fmt.Println(f.last().Body["cloudTraceSource"])
	// Output: map[project_id:my-project session_ids:[s1] trace_ids:[t1]]
}

func ExampleImportSchema() {
	s := evalsgo.ImportSchema{DataFormat: "JSONL", DataFormatVersion: "1"}
	fmt.Println(s.DataFormat)
	// Output: JSONL
}

func ExampleEvaluationSet() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Create(ctx, nil)
	check(err)
	fmt.Println(set.CreateTime.Year())
	// Output: 2026
}

func ExampleEvaluationSet_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Get(ctx, "111")
	check(err)
	fmt.Println(set.Raw()["displayName"])
	// Output: golden set
}

func ExampleEncryptionSpec() {
	ctx, f, c := demo()
	defer f.Close()
	set, err := c.Sets.Create(ctx, nil, evalsgo.WithEncryptionKey(kms))
	check(err)
	var spec *evalsgo.EncryptionSpec = set.EncryptionSpec
	fmt.Println(spec.KMSKeyName)
	// Output: projects/my-project/locations/us-central1/keyRings/kr/cryptoKeys/k
}

// ---- evaluation items -----------------------------------------------------------------

func ExampleItems() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "2")
	check(err)
	fmt.Println(it.Type, *it.Result.CandidateResults[0].Score)
	// Output: RESULT 0.75
}

func ExampleItems_Create() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Create(ctx, evalsgo.ItemRequest, "gs://eval-bucket/items/request_1.json", evalsgo.WithDisplayName("req 1"))
	check(err)
	fmt.Println(it.Name, it.Type)
	// Output: projects/my-project/locations/us-central1/evaluationItems/1 REQUEST
}

func ExampleItems_Get() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, res+"evaluationItems/1")
	check(err)
	fmt.Println(it.Request.CandidateResponses[0].Text)
	// Output: Paris.
}

func ExampleItemType() {
	for _, t := range []evalsgo.ItemType{evalsgo.ItemRequest, evalsgo.ItemResult, evalsgo.ItemHarborTask} {
		fmt.Println(t)
	}
	// Output:
	// REQUEST
	// RESULT
	// HARBOR_TASK
}

func ExampleEvaluationItem() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "1")
	check(err)
	fmt.Println(it.DisplayName, it.GCSURI)
	// Output: req 1 gs://eval-bucket/items/request_1.json
}

func ExampleEvaluationItem_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "1")
	check(err)
	_, hasPayload := it.Raw()["evaluationRequest"]
	fmt.Println(it.Raw()["evaluationItemType"], hasPayload)
	// Output: REQUEST false
}

func ExampleEvaluationItem_PayloadErr() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET /storage/v1/b/eval-bucket/o/items%2Frequest_1.json"] = "!"
	it, err := c.Items.Get(ctx, "1")
	fmt.Println(err, it.Request == nil, it.PayloadErr() != nil)
	// Output: <nil> true true
}

func ExampleItemRequestPayload() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "1")
	check(err)
	var p *evalsgo.ItemRequestPayload = it.Request
	fmt.Println(p.Prompt.Text)
	// Output: What is the capital of France?
}

func ExamplePrompt() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "1")
	check(err)
	_, ok := it.Request.Prompt.TemplateValues["prompt"]
	fmt.Println(ok)
	// Output: true
}

func ExampleCandidateResponse() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "1")
	check(err)
	r := it.Request.CandidateResponses[0]
	fmt.Println(r.Candidate, r.Text)
	// Output: gemini-2.5-flash Paris.
}

func ExampleItemResultPayload() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "2")
	check(err)
	fmt.Println(it.Result.EvaluationRun)
	// Output: projects/my-project/locations/us-central1/evaluationRuns/9
}

func ExampleCandidateResult() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "2")
	check(err)
	cr := it.Result.CandidateResults[0]
	fmt.Println(cr.Candidate, cr.Metric, *cr.Score)
	// Output: gemini-2.5-flash general_quality_v1 0.75
}

func ExampleHarborTask() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET /storage/v1/b/eval-bucket/o/items%2Fresult_2.json"] = `{"candidateResults":[{"candidate":"coding-agent","metric":"harbor/reward","score":1}],"harborTask":{"dataset":"my-org/my-dataset","task":"task-1","gcsUri":"gs://bucket/dataset/task-1"}}`
	it, err := c.Items.Get(ctx, "2")
	check(err)
	h := it.Result.HarborTask
	fmt.Println(h.Dataset, h.Task, h.GCSURI)
	// Output: my-org/my-dataset task-1 gs://bucket/dataset/task-1
}

func ExampleRubricVerdict() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "2")
	check(err)
	v := it.Result.CandidateResults[0].RubricVerdicts[0]
	fmt.Println(v.Verdict, v.Reasoning)
	// Output: true It is English.
}

func ExampleRubric() {
	ctx, f, c := demo()
	defer f.Close()
	it, err := c.Items.Get(ctx, "2")
	check(err)
	r := it.Result.CandidateResults[0].RubricVerdicts[0].EvaluatedRubric
	fmt.Println(r.ID, r.Importance, r.Description)
	// Output: r1 HIGH The response is in English.
}

// ---- experiments ------------------------------------------------------------------------

func ExampleExperiments() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Get(ctx, "exp-1")
	check(err)
	fmt.Println(exp.Runs[0])
	// Output: projects/my-project/locations/us-central1/evaluationRuns/9
}

func ExampleExperiments_Create() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Create(ctx, evalsgo.WithDisplayName("my-experiment"))
	check(err)
	fmt.Println(exp.Name)
	// Output: projects/my-project/locations/us-central1/evaluationExperiments/exp-1
}

func ExampleExperiments_Get() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Get(ctx, res+"evaluationExperiments/exp-1")
	check(err)
	fmt.Println(exp.DisplayName, exp.MergeStrategy)
	// Output: baseline SEQUENTIAL_HISTORY
}

func ExampleExperiments_List() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Experiments.List(ctx, evalsgo.WithFilter(`display_name="baseline"`))
	check(err)
	fmt.Println(len(page.Items))
	// Output: 1
}

func ExampleExperiments_Update() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Update(ctx, res+"evaluationExperiments/exp-1",
		evalsgo.WithDisplayName("renamed"), evalsgo.WithUpdateMask("display_name"))
	check(err)
	fmt.Println(exp.DisplayName)
	// Output: renamed
}

func ExampleExperiments_Delete() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Experiments.Delete(ctx, "exp-1")
	check(err)
	fmt.Println(op.Done)
	// Output: true
}

func ExampleEvaluationExperiment() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Get(ctx, "exp-1")
	check(err)
	fmt.Println(len(exp.Runs))
	// Output: 1
}

func ExampleEvaluationExperiment_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	exp, err := c.Experiments.Get(ctx, "exp-1")
	check(err)
	fmt.Println(exp.Raw()["mergeStrategy"])
	// Output: SEQUENTIAL_HISTORY
}

func ExampleMergeStrategy() {
	fmt.Println(evalsgo.MergeSequentialHistory, evalsgo.MergeSharedResultSet)
	// Output: SEQUENTIAL_HISTORY SHARED_RESULT_SET
}

// ---- registered metrics ---------------------------------------------------------------

func ExampleMetrics() {
	ctx, f, c := demo()
	defer f.Close()
	m, err := c.Metrics.Get(ctx, "42")
	check(err)
	fmt.Println(m.Description)
	// Output: Checks tone
}

func ExampleMetrics_Create() {
	ctx, f, c := demo()
	defer f.Close()
	m, err := c.Metrics.Create(ctx, evalsgo.LLM("tone", "Rate the tone of {response} from 1 to 5."),
		evalsgo.WithDisplayName("tone-check-v1"))
	check(err)
	fmt.Println(m.Name)
	// Output: projects/my-project/locations/us-central1/evaluationMetrics/42
}

func ExampleMetrics_Get() {
	ctx, f, c := demo()
	defer f.Close()
	m, err := c.Metrics.Get(ctx, res+"evaluationMetrics/42")
	check(err)
	fmt.Println(m.DisplayName)
	// Output: tone-check-v1
}

func ExampleMetrics_List() {
	ctx, f, c := demo()
	defer f.Close()
	page, err := c.Metrics.List(ctx, evalsgo.WithOrderBy("create_time desc"))
	check(err)
	fmt.Println(page.Items[0].Name)
	// Output: projects/my-project/locations/us-central1/evaluationMetrics/42
}

func ExampleMetrics_Delete() {
	ctx, f, c := demo()
	defer f.Close()
	op, err := c.Metrics.Delete(ctx, res+"evaluationMetrics/42")
	check(err)
	fmt.Println(op.Name)
	// Output: projects/my-project/locations/us-central1/operations/del-metric
}

func ExampleEvaluationMetric() {
	ctx, f, c := demo()
	defer f.Close()
	m, err := c.Metrics.Create(ctx, evalsgo.LLM("tone", "Rate {response}"))
	check(err)
	_, isLLM := m.Spec["llmBasedMetricSpec"]
	fmt.Println(m.DisplayName, isLLM)
	// Output: tone true
}

func ExampleEvaluationMetric_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	m, err := c.Metrics.Get(ctx, "42")
	check(err)
	fmt.Println(m.Raw()["description"])
	// Output: Checks tone
}

// ---- metrics (inputs) -----------------------------------------------------------------

func ExampleMetric() {
	metrics := []evalsgo.Metric{
		evalsgo.Predefined(evalsgo.GeneralQuality),
		evalsgo.LLM("fluency", "Rate the fluency of {response} from 1 to 5."),
		evalsgo.CodeExecution("exact", "def evaluate(instance):\n  return 1.0"),
		evalsgo.Registered("tone", res+"evaluationMetrics/42"),
		evalsgo.RunMetric("exact_match", map[string]any{"computation_based_metric_spec": map[string]any{"type": "EXACT_MATCH"}}),
	}
	for _, m := range metrics {
		fmt.Println(m.Name())
	}
	// Output:
	// general_quality
	// fluency
	// exact
	// tone
	// exact_match
}

func ExampleMetric_Name() {
	fmt.Println(evalsgo.LLM("Fluency", "Rate {response}").Name())
	// Output: fluency
}

func ExampleMetric_SpecName() {
	s, ok := evalsgo.Predefined(evalsgo.GeneralQuality).SpecName()
	fmt.Println(s, ok)
	s, ok = evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithVersion("v2")).SpecName()
	fmt.Println(s, ok)
	// Output:
	// general_quality_v3 true
	// general_quality_v2 true
}

func ExamplePredefined() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Prompt: "Hi", Response: "Hello!"}, evalsgo.Predefined(evalsgo.Safety)))
	check(err)
	s, _ := res.Score()
	fmt.Println(s)
	// Output: 1
}

func ExampleGeneralQuality() {
	for _, n := range []string{evalsgo.GeneralQuality, evalsgo.FinalResponseMatch, evalsgo.MultiTurnTaskSuccess} {
		s, _ := evalsgo.Predefined(n).SpecName()
		fmt.Println(s)
	}
	// Output:
	// general_quality_v3
	// final_response_match_v4
	// multi_turn_task_success_v2
}

func ExampleLLM() {
	m := evalsgo.LLM("fluency", "Rate the fluency of {response} from 1 to 5.",
		evalsgo.WithJudgeModel("gemini-2.5-pro"), evalsgo.WithJudgeSamplingCount(3))
	fmt.Println(m.Name())
	// Output: fluency
}

func ExampleCodeExecution() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Metrics.Create(ctx, evalsgo.CodeExecution("exact", "def evaluate(instance):\n  return 1.0"))
	check(err)
	fmt.Println(f.last().Body["metric"].(map[string]any)["custom_code_execution_spec"] != nil)
	// Output: true
}

func ExampleRegistered() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "Hey"}, evalsgo.Registered("tone", res+"evaluationMetrics/42")))
	check(err)
	fmt.Println(f.last().Body["metricSources"])
	// Output: [map[metric_resource_name:projects/my-project/locations/us-central1/evaluationMetrics/42]]
}

func ExampleRunMetric() {
	ctx, f, c := demo()
	defer f.Close()
	bleu := evalsgo.RunMetric("bleu_run", map[string]any{"computation_based_metric_spec": map[string]any{"type": "BLEU"}})
	_, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("111"), "gs://b/out", []evalsgo.Metric{bleu}, evalsgo.WithExperiment("exp-1"))
	check(err)
	cfg := f.last().Body["evaluationConfig"].(map[string]any)
	fmt.Println(cfg["metrics"])
	// Output: [map[metric:bleu_run metricConfig:map[computationBasedMetricSpec:map[type:BLEU]]]]
}

func ExampleSpecOption() {
	opts := []evalsgo.SpecOption{evalsgo.WithJudgeModel("gemini-2.5-pro"), evalsgo.WithRubricGroup("quality")}
	fmt.Println(evalsgo.LLM("m", "Rate {response}", opts...).Name())
	// Output: m
}

func scoreBody(m evalsgo.Metric) map[string]any {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, m))
	check(err)
	return f.last().Body["metrics"].([]any)[0].(map[string]any)
}

func ExampleWithVersion() {
	fmt.Println(scoreBody(evalsgo.Predefined(evalsgo.Safety, evalsgo.WithVersion("v3"))))
	// Output: map[predefined_metric_spec:map[metric_spec_name:safety_v3 metric_spec_parameters:<nil>]]
}

func ExampleWithSpecParameters() {
	fmt.Println(scoreBody(evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithSpecParameters(map[string]any{"guidelines": "Be brief."}))))
	// Output: map[predefined_metric_spec:map[metric_spec_name:general_quality_v3 metric_spec_parameters:map[guidelines:Be brief.]]]
}

func ExampleWithStepJudge() {
	m := evalsgo.Predefined(evalsgo.FinalResponseQuality, evalsgo.WithStepJudge("rubric_validation", evalsgo.AutoraterConfig{Model: "gemini-2.5-pro"}))
	spec := scoreBody(m)["predefined_metric_spec"].(map[string]any)
	fmt.Println(spec["step_autorater_configs"])
	// Output: map[rubric_validation:map[autorater_model:gemini-2.5-pro]]
}

func llmSpec(opts ...evalsgo.SpecOption) map[string]any {
	return scoreBody(evalsgo.LLM("m", "Rate {response}", opts...))["llm_based_metric_spec"].(map[string]any)
}

func ExampleWithJudgeModel() {
	fmt.Println(llmSpec(evalsgo.WithJudgeModel("gemini-2.5-pro"))["judge_autorater_config"])
	// Output: map[autorater_model:gemini-2.5-pro]
}

func ExampleWithJudgeSystemInstruction() {
	fmt.Println(llmSpec(evalsgo.WithJudgeSystemInstruction("You are strict."))["system_instruction"])
	// Output: You are strict.
}

func ExampleWithJudgeGenerationConfig() {
	fmt.Println(llmSpec(evalsgo.WithJudgeGenerationConfig(map[string]any{"temperature": 0}))["judge_autorater_config"])
	// Output: map[generation_config:map[temperature:0]]
}

func ExampleWithJudgeSamplingCount() {
	fmt.Println(llmSpec(evalsgo.WithJudgeSamplingCount(4))["judge_autorater_config"])
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{}, evalsgo.LLM("m", "t", evalsgo.WithJudgeSamplingCount(40))))
	fmt.Println(err)
	// Output:
	// map[sampling_count:4]
	// evalsgo: WithJudgeSamplingCount: judge_model_sampling_count: must be between 1 and 32, got 40
}

func ExampleWithRubricGroup() {
	fmt.Println(llmSpec(evalsgo.WithRubricGroup("quality"))["rubric_group_key"])
	// Output: quality
}

func ExampleWithRawOutput() {
	fmt.Println(llmSpec(evalsgo.WithRawOutput())["custom_output_format_config"])
	// Output: map[return_raw_output:true]
}

func ExampleWithResultParser() {
	cfg := llmSpec(evalsgo.WithResultParser("def parse_results(responses):\n  return {'score': 1.0, 'explanation': ''}"))["result_parser_config"]
	fmt.Println(cfg != nil)
	// Output: true
}

func ExampleAutoraterConfig() {
	cfg := evalsgo.AutoraterConfig{Model: "gemini-2.5-pro", SamplingCount: 3, GenerationConfig: map[string]any{"temperature": 0}}
	fmt.Println(cfg.Model, cfg.SamplingCount)
	// Output: gemini-2.5-pro 3
}

// ---- evaluation runs ------------------------------------------------------------------------

func ExampleRuns() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, "9")
	check(err)
	fmt.Println(run.State, run.Done())
	// Output: SUCCEEDED true
}

func ExampleRuns_Create() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx,
		evalsgo.FromEvaluationSet(res+"evaluationSets/111"),
		"gs://my-bucket/eval_run_output",
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality), evalsgo.LLM("fluency", "Rate the fluency of {response}.")},
		evalsgo.WithDisplayName("nightly"),
		evalsgo.WithInferenceConfig("flash", evalsgo.InferenceConfig{Model: "gemini-2.5-flash"}))
	check(err)
	for _, r := range f.requests() {
		fmt.Println(r.Method, r.Path)
	}
	fmt.Println(run.State, run.InferenceConfigs["flash"].PromptTemplate)
	// Output:
	// GET evaluationSets/111
	// GET evaluationItems/1
	// GET /storage/v1/b/eval-bucket/o/items%2Frequest_1.json
	// POST evaluationExperiments
	// POST evaluationRuns
	// PENDING {{prompt} }
}

func ExampleRuns_Get() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, res+"evaluationRuns/9")
	check(err)
	fmt.Println(run.Results.EvaluationSet)
	// Output: projects/my-project/locations/us-central1/evaluationSets/555
}

func ExampleEvaluationRun() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, "9")
	check(err)
	fmt.Println(run.DisplayName, run.InferenceConfigs["candidate-1"].Model)
	// Output: nightly projects/my-project/locations/us-central1/publishers/google/models/gemini-2.5-flash
}

func ExampleEvaluationRun_Done() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("111"), "gs://b/out", nil, evalsgo.WithExperiment("exp-1"))
	check(err)
	fmt.Println(run.State, run.Done())
	// Output: PENDING false
}

func ExampleEvaluationRun_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, "9")
	check(err)
	fmt.Println(run.Raw()["state"])
	// Output: SUCCEEDED
}

func ExampleRunState() {
	fmt.Println(evalsgo.RunStatePending, evalsgo.RunStateSucceeded)
	// Output: PENDING SUCCEEDED
}

func ExampleRunResults() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Get(ctx, "9")
	check(err)
	fmt.Println(run.Results.SummaryMetrics["metrics"])
	// Output: map[general_quality_v1/mean:0.8]
}

func ExampleDataSource() {
	ds := evalsgo.FromEvaluationSet(res + "evaluationSets/111")
	set, ok := ds.EvaluationSet()
	_, _, isBQ := ds.BigQuery()
	fmt.Println(set, ok, isBQ)
	// Output: projects/my-project/locations/us-central1/evaluationSets/111 true false
}

func ExampleDataSource_EvaluationSet() {
	name, ok := evalsgo.FromEvaluationSet("111").EvaluationSet()
	fmt.Println(name, ok)
	// Output: 111 true
}

func ExampleDataSource_BigQuery() {
	uri, cols, ok := evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}).BigQuery()
	fmt.Println(uri, cols.Prompt, ok)
	// Output: bq://p.d.t request true
}

func ExampleFromEvaluationSet() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet(res+"evaluationSets/111"), "gs://b/out", nil, evalsgo.WithExperiment("exp-1"))
	check(err)
	fmt.Println(f.last().Body["dataSource"])
	// Output: map[evaluation_set:projects/my-project/locations/us-central1/evaluationSets/111]
}

func ExampleFromHarborDataset() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromHarborDataset("gs://bucket/datasets/swe-tasks"), "gs://b/out", nil,
		evalsgo.WithInferenceConfig("coding-agent", evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{
			CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli", Model: "gemini-3.8-flash"}}}),
		evalsgo.WithServiceAccount("eval-runner@my-project.iam.gserviceaccount.com"),
		evalsgo.WithExperiment("exp-1"))
	check(err)
	for _, r := range f.requests() {
		fmt.Println(r.Method, r.Path)
	}
	fmt.Println(f.last().Body["dataSource"])
	_ = run // run.DataSource.EvaluationSet() names the set to reuse
	// Output:
	// POST evaluationSets:import
	// GET evaluationSets/333/operations/imp-1
	// POST evaluationRuns
	// map[evaluation_set:projects/my-project/locations/us-central1/evaluationSets/333]
}

func ExampleDataSource_HarborDataset() {
	uri, ok := evalsgo.FromHarborDataset("gs://bucket/datasets/swe-tasks").HarborDataset()
	fmt.Println(uri, ok)
	// Output: gs://bucket/datasets/swe-tasks true
}

func ExampleFromBigQuery() {
	ctx, f, c := demo()
	defer f.Close()
	ds := evalsgo.FromBigQuery("bq://my-project.evals.requests", evalsgo.BigQueryColumns{
		Prompt:             "request",
		CandidateResponses: map[string]string{"baseline": "baseline_response"},
	})
	_, err := c.Runs.Create(ctx, ds, "gs://b/out", nil, evalsgo.WithExperiment("exp-1"))
	check(err)
	fmt.Println(f.last().Body["dataSource"])
	// Output: map[bigquery_request_set:map[candidate_response_columns:map[baseline:baseline_response] prompt_column:request uri:bq://my-project.evals.requests]]
}

func ExampleBigQueryColumns() {
	cols := evalsgo.BigQueryColumns{Prompt: "request", Rubrics: "rubrics", Sampling: &evalsgo.Sampling{Count: 100, Method: "RANDOM"}}
	_, got, _ := evalsgo.FromBigQuery("bq://p.d.t", cols).BigQuery()
	fmt.Println(got.Rubrics, got.Sampling.Count)
	// Output: rubrics 100
}

func ExampleSampling() {
	s := evalsgo.Sampling{Count: 50, Method: "RANDOM", Duration: "3600s"}
	fmt.Println(s.Method)
	// Output: RANDOM
}

func ExamplePromptTemplate() {
	for _, p := range []evalsgo.PromptTemplate{evalsgo.InlineTemplate("Answer: {prompt}"), evalsgo.TemplateFromGCS("gs://b/t.txt")} {
		inline, isInline := p.Inline()
		uri, isGCS := p.GCSURI()
		fmt.Println(inline, isInline, uri, isGCS)
	}
	// Output:
	// Answer: {prompt} true  false
	//  false gs://b/t.txt true
}

func ExampleInlineTemplate() {
	t, _ := evalsgo.InlineTemplate("Answer briefly: {prompt}").Inline()
	fmt.Println(t)
	// Output: Answer briefly: {prompt}
}

func ExampleTemplateFromGCS() {
	uri, _ := evalsgo.TemplateFromGCS("gs://b/template.txt").GCSURI()
	fmt.Println(uri)
	// Output: gs://b/template.txt
}

func ExamplePromptTemplate_Inline() {
	_, ok := evalsgo.TemplateFromGCS("gs://b/t.txt").Inline()
	fmt.Println(ok)
	// Output: false
}

func ExamplePromptTemplate_GCSURI() {
	uri, ok := evalsgo.TemplateFromGCS("gs://b/t.txt").GCSURI()
	fmt.Println(uri, ok)
	// Output: gs://b/t.txt true
}

func ExampleInferenceConfig() {
	cfg := evalsgo.InferenceConfig{Model: "gemini-2.5-flash", PromptTemplate: evalsgo.InlineTemplate("{prompt}")}
	fmt.Println(cfg.Model)
	// Output: gemini-2.5-flash
}

func ExampleAgentRunConfig() {
	cfg := evalsgo.InferenceConfig{AgentRun: &evalsgo.AgentRunConfig{
		AgentEngine:   "projects/123/locations/us-central1/reasoningEngines/456",
		UserSimulator: &evalsgo.UserSimulatorConfig{MaxTurn: 4},
	}}
	fmt.Println(cfg.AgentRun.UserSimulator.MaxTurn)
	// Output: 4
}

func ExampleSessionInput() {
	cfg := evalsgo.InferenceConfig{AgentRun: &evalsgo.AgentRunConfig{
		AgentEngine:  "projects/123/locations/us-central1/reasoningEngines/456",
		SessionInput: &evalsgo.SessionInput{UserID: "user1", State: map[string]string{"plan": "gold"}},
	}}
	fmt.Println(cfg.AgentRun.SessionInput.UserID, cfg.AgentRun.SessionInput.State["plan"])
	// Output: user1 gold
}

func ExampleHarborRunConfig() {
	cfg := evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{
		CodingAgent:     &evalsgo.HarborCodingAgent{Agent: "antigravity-cli"},
		OutputURIPrefix: "gs://bucket/harbor-output",
	}}
	fmt.Println(cfg.HarborRun.CodingAgent.Agent, cfg.HarborRun.OutputURIPrefix)
	// Output: antigravity-cli gs://bucket/harbor-output
}

func ExampleHarborCodingAgent() {
	a := evalsgo.HarborCodingAgent{
		Agent:       "antigravity-cli",
		Model:       "projects/my-project/locations/global/publishers/google/models/gemini-2.5-pro",
		ModelConfig: &evalsgo.HarborModelConfig{ThinkingLevel: "HIGH"},
	}
	fmt.Println(a.Agent, a.ModelConfig.ThinkingLevel)
	// Output: antigravity-cli HIGH
}

func ExampleHarborModelConfig() {
	// A model that does not accept a thinking level gets an empty config.
	a := evalsgo.HarborCodingAgent{Agent: "antigravity-cli", ModelConfig: &evalsgo.HarborModelConfig{}}
	fmt.Printf("%q\n", a.ModelConfig.ThinkingLevel)
	// Output: ""
}

func ExampleHarborBatchJobConfig() {
	// No internet access: a custom network and subnetwork (with Private
	// Google Access), EnableInternetAccess left false.
	bj := evalsgo.HarborBatchJobConfig{Network: &evalsgo.NetworkSpec{
		Network:    "projects/my-project/global/networks/my-network",
		Subnetwork: "projects/my-project/regions/us-central1/subnetworks/my-subnetwork",
	}}
	fmt.Println(bj.Network.EnableInternetAccess)
	// Output: false
}

func ExampleNetworkSpec() {
	n := evalsgo.NetworkSpec{EnableInternetAccess: true, Network: "projects/my-project/global/networks/my-network"}
	fmt.Println(n.EnableInternetAccess, n.Network)
	// Output: true projects/my-project/global/networks/my-network
}

func ExampleWithServiceAccount() {
	ctx, f, c := demo()
	defer f.Close()
	run, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("harbor-set"), "gs://b/out", nil,
		evalsgo.WithInferenceConfig("coding-agent", evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{
			CodingAgent:     &evalsgo.HarborCodingAgent{Agent: "antigravity-cli"},
			OutputURIPrefix: "gs://b/harbor-output",
		}}),
		evalsgo.WithServiceAccount("eval-runner@my-project.iam.gserviceaccount.com"))
	check(err)
	fmt.Println(run.InferenceConfigs["coding-agent"].HarborRun.CodingAgent.Agent)
	// Output: antigravity-cli
}

func ExampleUserSimulatorConfig() {
	u := evalsgo.UserSimulatorConfig{ModelName: "gemini-2.5-flash", MaxTurn: 6}
	fmt.Println(u.ModelName, u.MaxTurn)
	// Output: gemini-2.5-flash 6
}

func ExampleAgentInfo() {
	info := agentInfo()
	fmt.Println(info.Name, info.RootAgentID, len(info.Agents))
	// Output: agent-1 agent-1 1
}

func ExampleAgentConfig() {
	a := evalsgo.AgentConfig{ID: "router", Type: "RouterAgent", SubAgents: []string{"billing", "support"}}
	fmt.Println(a.ID, a.SubAgents)
	// Output: router [billing support]
}

func ExampleLossAnalysisConfig() {
	l := evalsgo.LossAnalysisConfig{Metric: "multi_turn_tool_use_quality_v1", Candidate: "agent-1", PredefinedTaxonomy: "agent_taxonomy_v1"}
	fmt.Println(l.Metric)
	// Output: multi_turn_tool_use_quality_v1
}

func ExampleRedTeamingConfig() {
	r := evalsgo.RedTeamingConfig{VulnerableTools: []evalsgo.VulnerableTool{{ToolName: "search_flights", JSONPaths: []string{"$.flights[0].description"}}}}
	fmt.Println(r.VulnerableTools[0].ToolName)
	// Output: search_flights
}

func ExampleVulnerableTool() {
	v := evalsgo.VulnerableTool{ToolName: "read_email", JSONPaths: []string{"$.body"}}
	fmt.Println(v.JSONPaths)
	// Output: [$.body]
}

// ---- Score inputs ----------------------------------------------------------------------------

func ExampleScoreInput() {
	inputs := []evalsgo.ScoreInput{
		evalsgo.ExactMatch(evalsgo.Pair{Prediction: "4", Reference: "4"}),
		evalsgo.Pointwise("Rate {response}", `{"response":"ok"}`),
		evalsgo.MetricInstance(evalsgo.Instance{Response: "ok"}, evalsgo.Predefined(evalsgo.Safety)),
	}
	fmt.Println(len(inputs))
	// Output: 3
}

func ExamplePair() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.ExactMatch(evalsgo.Pair{Prediction: "4", Reference: "4"}, evalsgo.Pair{Prediction: "5", Reference: "4"}))
	check(err)
	s, _ := res.Scores()
	fmt.Println(s)
	// Output: [1 0]
}

func lastScoreKeys(f *fake) []string {
	var ks []string
	for k := range f.last().Body {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func ExampleExactMatch() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ExactMatch(evalsgo.Pair{Prediction: "Paris", Reference: "Paris"}))
	check(err)
	fmt.Println(f.last().Body["exactMatchInput"])
	// Output: map[instances:[map[prediction:Paris reference:Paris]] metric_spec:map[]]
}

func ExampleBLEU() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.BLEU(evalsgo.BLEUSpec{UseEffectiveOrder: true}, evalsgo.Pair{Prediction: "A fast brown fox.", Reference: "The quick brown fox."}))
	check(err)
	s, _ := res.Scores()
	fmt.Println(s)
	// Output: [0.42]
}

func ExampleBLEUSpec() {
	spec := evalsgo.BLEUSpec{UseEffectiveOrder: true}
	fmt.Println(spec.UseEffectiveOrder)
	// Output: true
}

func ExampleROUGE() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ROUGE(evalsgo.ROUGESpec{Type: "rougeL", UseStemmer: true}, evalsgo.Pair{Prediction: "p", Reference: "r"}))
	check(err)
	fmt.Println(f.last().Body["rougeInput"].(map[string]any)["metric_spec"])
	// Output: map[rouge_type:rougeL use_stemmer:true]
}

func ExampleROUGESpec() {
	spec := evalsgo.ROUGESpec{Type: "rouge1", SplitSummaries: true}
	fmt.Println(spec.Type)
	// Output: rouge1
}

func ExampleToolCallValid() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ToolCallValid(evalsgo.Pair{Prediction: `{"name":"f"}`, Reference: `{"name":"f"}`}))
	check(err)
	fmt.Println(lastScoreKeys(f))
	// Output: [toolCallValidInput]
}

func ExampleToolNameMatch() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ToolNameMatch(evalsgo.Pair{Prediction: `{"name":"f"}`, Reference: `{"name":"g"}`}))
	check(err)
	fmt.Println(lastScoreKeys(f))
	// Output: [toolNameMatchInput]
}

func ExampleToolParameterKeyMatch() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ToolParameterKeyMatch(evalsgo.Pair{Prediction: `{"args":{"a":1}}`, Reference: `{"args":{"a":2}}`}))
	check(err)
	fmt.Println(lastScoreKeys(f))
	// Output: [toolParameterKeyMatchInput]
}

func ExampleToolParameterKVMatch() {
	ctx, f, c := demo()
	defer f.Close()
	_, err := c.Score(ctx, evalsgo.ToolParameterKVMatch(true, evalsgo.Pair{Prediction: `{"args":{"a":1}}`, Reference: `{"args":{"a":1}}`}))
	check(err)
	fmt.Println(f.last().Body["toolParameterKvMatchInput"].(map[string]any)["metric_spec"])
	// Output: map[use_strict_string_match:true]
}

func ExamplePointwise() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pointwise("Evaluate if '{response}' answers '{prompt}'.", `{"prompt": "What is the capital of France?", "response": "Paris"}`))
	check(err)
	s, _ := res.Score()
	fmt.Println(s)
	// Output: 4
}

func ExamplePairwise() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pairwise("Which summary is better? Baseline: {baseline_response} Candidate: {candidate_response}",
		`{"baseline_response": "Short summary.", "candidate_response": "A longer, more detailed summary."}`))
	check(err)
	choice, _ := res.PairwiseChoice()
	fmt.Println(choice)
	// Output: CANDIDATE
}

func ExampleRubricBased() {
	ctx, f, c := demo()
	defer f.Close()
	spec := evalsgo.RubricSpec{PromptTemplate: "Grade {response} against the rubrics.",
		InlineRubrics: []evalsgo.Rubric{{ID: "r1", Description: "Mentions Paris.", Importance: "HIGH"}}}
	_, err := c.Score(ctx, evalsgo.RubricBased(spec, `{"response":"Paris is the capital."}`))
	check(err)
	ms := f.last().Body["rubricBasedMetricInput"].(map[string]any)["metricSpec"].(map[string]any)
	fmt.Println(ms["inline_rubrics"])
	// Output: map[rubrics:[map[content:map[property:map[description:Mentions Paris.]] importance:HIGH rubric_id:r1]]]
}

func ExampleRubricSpec() {
	spec := evalsgo.RubricSpec{RubricGroupKey: "quality", Judge: &evalsgo.AutoraterConfig{Model: "gemini-2.5-pro"}}
	fmt.Println(spec.RubricGroupKey, spec.Judge.Model)
	// Output: quality gemini-2.5-pro
}

func ExampleMetricInstance() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.MetricInstance(
		evalsgo.Instance{Prompt: "Summarize the memo.", Response: "The memo asks for budget cuts."},
		evalsgo.LLM("faithfulness", "Is {response} faithful to {prompt}? Score 0 or 1.")))
	check(err)
	s, _ := res.Score()
	fmt.Println(s)
	// Output: 1
}

func ExampleInstance() {
	ctx, f, c := demo()
	defer f.Close()
	in := evalsgo.Instance{Prompt: "Q", Response: "A", Reference: "A", Other: map[string]string{"context": "C"}}
	_, err := c.Score(ctx, evalsgo.MetricInstance(in, evalsgo.Predefined(evalsgo.Grounding)))
	check(err)
	fmt.Println(f.last().Body["instance"])
	// Output: map[otherData:map[map_instance:map[context:map[text:C]]] prompt:map[text:Q] reference:map[text:A] response:map[text:A]]
}

func ExampleInteractionSource() {
	ctx, f, c := demo()
	defer f.Close()
	in := evalsgo.Instance{Interaction: &evalsgo.InteractionSource{Interaction: "projects/p/locations/global/interactions/abc"}}
	_, err := c.Score(ctx, evalsgo.MetricInstance(in, evalsgo.Predefined(evalsgo.MultiTurnTaskSuccess)))
	check(err)
	fmt.Println(f.last().Body["instance"])
	// Output: map[interactionsDataSource:map[interaction:projects/p/locations/global/interactions/abc]]
}

// ---- Score results ----------------------------------------------------------------------------

func ExampleScoreResult() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, evalsgo.Predefined(evalsgo.Safety)))
	check(err)
	fmt.Println(*res.MetricResults[0].Score, res.MetricResults[0].Explanation)
	// Output: 1 Meets the rubric.
}

func ExampleMetricResult() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, evalsgo.Predefined(evalsgo.Safety)))
	check(err)
	var mr evalsgo.MetricResult = res.MetricResults[0]
	fmt.Println(mr.Error == nil)
	// Output: true
}

func ExampleScoreResult_Score() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pointwise("Rate {response}", `{"response":"ok"}`))
	check(err)
	fmt.Println(res.Score())
	// Output: 4 true
}

func ExampleScoreResult_Scores() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.ExactMatch(evalsgo.Pair{Prediction: "a", Reference: "a"}, evalsgo.Pair{Prediction: "b", Reference: "a"}))
	check(err)
	fmt.Println(res.Scores())
	// Output: [1 0] true
}

func ExampleScoreResult_Explanation() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pairwise("Better?", `{"baseline_response":"a","candidate_response":"b"}`))
	check(err)
	fmt.Println(res.Explanation())
	// Output: More detailed. true
}

func ExampleScoreResult_PairwiseChoice() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.Pointwise("Rate {response}", `{"response":"ok"}`))
	check(err)
	_, ok := res.PairwiseChoice()
	fmt.Println(ok)
	// Output: false
}

func ExampleScoreResult_Raw() {
	ctx, f, c := demo()
	defer f.Close()
	res, err := c.Score(ctx, evalsgo.BLEU(evalsgo.BLEUSpec{}, evalsgo.Pair{Prediction: "a", Reference: "b"}))
	check(err)
	fmt.Println(res.Raw()["bleuResults"])
	// Output: map[bleuMetricValues:[map[score:0.42]]]
}

func ExampleErrPageDone() {
	ctx, f, c := demo()
	defer f.Close()
	f.override["GET evaluationMetrics"] = `{"evaluationMetrics":[]}`
	page, err := c.Metrics.List(ctx)
	check(err)
	_, err = page.Next(ctx)
	fmt.Println(errors.Is(err, evalsgo.ErrPageDone))
	// Output: true
}
