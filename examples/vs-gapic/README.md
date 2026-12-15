# generated go vs evalsgo: Agent Platform evals

## what the generator gives you in go
- the only generated go client for evals is GAPIC: `cloud.google.com/go/aiplatform/apiv1beta1` `EvaluationClient` (google-cloud-go f88ab3e7, dec 14 2026)
- it has **3 RPCs**: `EvaluateInstances`, `EvaluateDataset`, `GenerateInstanceRubrics`
- eval **sets, items, runs, experiments and metrics** have **no go client at all**. python gets them from the handwritten `agentplatform/_genai/evals.py` layer
- evalsgo covers: Sets, Items, Runs, Experiments, Metrics, Score, Harbor import + run configs, operations

## same task: score one answer with an LLM judge

**generated GAPIC** (written against the generated types; not compiled in my sandbox, since gax-go/grpc deps weren't available offline)
```go
c, err := aiplatform.NewEvaluationClient(ctx,
	option.WithEndpoint("us-central1-aiplatform.googleapis.com:443"))
if err != nil {
	log.Fatal(err)
}
defer c.Close()

tmpl := "Does {response} correctly answer {prompt}? Score 1-5."
inst := `{"prompt": "What is the capital of France?", "response": "Paris"}`
resp, err := c.EvaluateInstances(ctx, &aiplatformpb.EvaluateInstancesRequest{
	Location: "projects/my-project/locations/us-central1",
	MetricInputs: &aiplatformpb.EvaluateInstancesRequest_PointwiseMetricInput{
		PointwiseMetricInput: &aiplatformpb.PointwiseMetricInput{
			MetricSpec: &aiplatformpb.PointwiseMetricSpec{MetricPromptTemplate: &tmpl},
			Instance: &aiplatformpb.PointwiseMetricInstance{
				Instance: &aiplatformpb.PointwiseMetricInstance_JsonInstance{JsonInstance: inst},
			},
		},
	},
})
if err != nil {
	log.Fatal(err)
}
r := resp.GetPointwiseMetricResult()
if r == nil || r.Score == nil {
	log.Fatal("no score")
}
fmt.Println(*r.Score, r.Explanation)
```
- a separate client per service, a regional endpoint you have to know, `projects/.../locations/...` strings by hand
- 4 levels of oneof wrappers for one judge call
- the instance is a JSON string, so a typo in a key fails on the server
- `Score` is a `*float32`, so you nil-check it
- the judge only exists inside this request. to run the same judge offline over a set, there's no go client at all

**evalsgo** (runs: `make quickstart`)
```go
c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{Project: "my-project", Location: "us-central1"})
if err != nil {
	log.Fatal(err)
}
correct := evalsgo.LLM("correctness", "Does {response} correctly answer {prompt}? Score 1-5.")

res, err := c.Score(ctx, evalsgo.MetricInstance(
	evalsgo.Instance{Prompt: "What is the capital of France?", Response: "Paris"}, correct))
if err != nil {
	log.Fatal(err)
}
score, _ := res.Score()
why, _ := res.Explanation()
fmt.Println(score, why)

// same judge, offline, over a whole set. no generated go equivalent exists.
run, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("my-eval-set"),
	"gs://my-bucket/eval-output", []evalsgo.Metric{correct})
```
- same client config as go-genai, same `genai.APIError`
- typed instance fields, not a JSON string
- one `Metric` value shared online + offline (eval case A12)
- bad input caught before sending (e.g. a metric kind `Score` doesn't accept)
