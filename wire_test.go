package evalsgo_test

// wire_test.go: request shapes derived from the reference's request
// converters (evals.py, upstream 10e9927) and handwritten helpers. Each
// expected body names the converter it comes from, so these tests check
// wire compatibility with the reference, not just this package's own
// assumptions.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jeffdh5/evalsgo"

	"google.golang.org/genai"
)

func canon(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var x any
	if err := json.Unmarshal(b, &x); err != nil {
		t.Fatal(err)
	}
	b, _ = json.Marshal(x)
	return string(b)
}

func wantBody(t *testing.T, got map[string]any, wantJSON string) {
	t.Helper()
	var want any
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatalf("bad want JSON: %v", err)
	}
	if g, w := canon(t, got), canon(t, want); g != w {
		t.Errorf("body mismatch\n got: %s\nwant: %s", g, w)
	}
}

func wantReq(t *testing.T, r recorded, method, path, query string) {
	t.Helper()
	if r.Method != method || r.Path != path || r.Query != query {
		t.Errorf("request = %s %s ?%s, want %s %s ?%s", r.Method, r.Path, r.Query, method, path, query)
	}
}

func setup(t *testing.T) (context.Context, *fake, *evalsgo.Client) {
	t.Helper()
	f := startFake()
	t.Cleanup(f.Close)
	ctx := context.Background()
	return ctx, f, newClient(ctx, f)
}

const kms = "projects/my-project/locations/us-central1/keyRings/kr/cryptoKeys/k"

// --- evaluation sets ------------------------------------------------------------

func TestSetsCreateWire(t *testing.T) {
	ctx, f, c := setup(t)
	items := []string{res + "evaluationItems/1", res + "evaluationItems/2"}
	set, err := c.Sets.Create(ctx, items, evalsgo.WithDisplayName("test_eval_set"), evalsgo.WithEncryptionKey(kms))
	if err != nil {
		t.Fatal(err)
	}
	// _CreateEvaluationSetParameters_to_vertex: encryption_spec is passed
	// through un-converted, so its inner key stays snake_case.
	wantReq(t, f.last(), "POST", "evaluationSets", "")
	wantBody(t, f.last().Body, `{"evaluationItems":["`+items[0]+`","`+items[1]+`"],"displayName":"test_eval_set","encryptionSpec":{"kms_key_name":"`+kms+`"}}`)
	if set.DisplayName != "test_eval_set" || !reflect.DeepEqual(set.Items, items) || set.EncryptionSpec.KMSKeyName != kms {
		t.Errorf("decoded set = %+v", set)
	}
	if set.CreateTime.IsZero() || set.Raw()["name"] != res+"evaluationSets/111" {
		t.Errorf("create time / raw not decoded: %+v", set)
	}
}

func TestSetsGetListDeleteWire(t *testing.T) {
	ctx, f, c := setup(t)
	// get_evaluation_set reduces a full name to its ID: path evaluationSets/{name}.
	if _, err := c.Sets.Get(ctx, res+"evaluationSets/111"); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationSets/111", "")
	if _, err := c.Sets.Get(ctx, ""); err == nil {
		t.Error("empty name: want error")
	}

	// _ListEvaluationSetsConfig_to_vertex: query order pageSize, pageToken,
	// filter, orderBy (urlencode keeps insertion order).
	page, err := c.Sets.List(ctx, evalsgo.WithPageSize(5), evalsgo.WithFilter(`display_name="my_dataset"`), evalsgo.WithOrderBy("create_time desc"))
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationSets", "pageSize=5&filter=display_name%3D%22my_dataset%22&orderBy=create_time+desc")
	if len(page.Items) != 2 || page.NextPageToken != "page2" || page.Items[1].Raw()["displayName"] != "b" {
		t.Fatalf("page = %+v", page)
	}
	if _, err := page.Next(ctx); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationSets", "pageSize=5&pageToken=page2&filter=display_name%3D%22my_dataset%22&orderBy=create_time+desc")

	op, err := c.Sets.Delete(ctx, res+"evaluationSets/111")
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "DELETE", "evaluationSets/111", "")
	if !op.Done || op.Name != res+"operations/del-1" {
		t.Errorf("op = %+v", op)
	}
}

func TestSetsImportWire(t *testing.T) {
	ctx, f, c := setup(t)
	op, err := c.Sets.Import(ctx,
		evalsgo.ImportFromCloudTrace("vertex-sdk-dev", nil, []string{"replay-session-1"}),
		"gs://agent-eval-datasets/eval-import-replay/output/",
		evalsgo.WithDisplayName("replay-test-import-set"))
	if err != nil {
		t.Fatal(err)
	}
	// _ImportEvaluationSetParameters_to_vertex: nested values stay snake_case.
	wantReq(t, f.last(), "POST", "evaluationSets:import", "")
	wantBody(t, f.last().Body, `{"evaluationSet":{"display_name":"replay-test-import-set"},
		"gcsDestination":{"output_uri_prefix":"gs://agent-eval-datasets/eval-import-replay/output/"},
		"cloudTraceSource":{"project_id":"vertex-sdk-dev","session_ids":["replay-session-1"]}}`)
	if op.Done || !strings.Contains(op.Name, "/operations/") {
		t.Fatalf("op = %+v", op)
	}
	if _, err := op.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationSets/333/operations/imp-1", "")
	if set, ok := op.ImportedSet(); !op.Done || !ok || set != res+"evaluationSets/333" {
		t.Errorf("waited op = %+v", op)
	}

	n := len(f.requests())
	// Exactly one source: checked after WithRaw hooks.
	addGCS := evalsgo.WithRaw(func(b map[string]any) { b["gcsSource"] = map[string]any{"gcs_uri": "gs://b/x.jsonl"} })
	if _, err := c.Sets.Import(ctx, evalsgo.ImportInline([]byte("{}"), evalsgo.ImportSchema{}), "gs://b/out/", addGCS); err == nil {
		t.Error("two sources after WithRaw: want error")
	}
	if _, err := c.Sets.Import(ctx, evalsgo.ImportSource{}, "gs://b/out/"); err == nil {
		t.Error("zero source: want error")
	}
	big := make([]byte, 4<<20)
	if _, err := c.Sets.Import(ctx, evalsgo.ImportInline(big, evalsgo.ImportSchema{}), "gs://b/out/"); err == nil {
		t.Error("4MB inline: want error")
	}
	if _, err := c.Sets.Import(ctx, evalsgo.ImportFromGCS("gs://b/in.jsonl", evalsgo.ImportSchema{}), "gs://b/out/", evalsgo.WithLabels(nil)); err == nil {
		t.Error("unsupported option: want error")
	}
	if got := len(f.requests()); got != n {
		t.Errorf("invalid imports sent %d requests", got-n)
	}
	// Explicit opt-out sends the hooked body as is.
	if _, err := c.Sets.Import(ctx, evalsgo.ImportInline([]byte("{}"), evalsgo.ImportSchema{DataFormat: "JSONL"}), "gs://b/out/", addGCS, evalsgo.WithoutValidation()); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"evaluationSet":{},"gcsDestination":{"output_uri_prefix":"gs://b/out/"},
		"inlineSource":{"content":"e30=","import_schema_config":{"data_format":"JSONL"}},"gcsSource":{"gcs_uri":"gs://b/x.jsonl"}}`)
}

// Oracle: test_get_import_evaluation_set_operation_gets_operation_name,
// ..._returns_imported_set, ..._returns_running_operation (reference 5f33314b8).
func TestSetsGetImportOperationWire(t *testing.T) {
	ctx, f, c := setup(t)
	opName := res + "operations/789"
	setName := res + "evaluationSets/456"
	f.mu.Lock()
	f.override["GET operations/789"] = `{"name":"` + opName + `","done":true,"response":{
		"@type":"type.googleapis.com/google.cloud.aiplatform.v1beta1.ImportEvaluationSetResponse",
		"evaluationSet":"` + setName + `"}}`
	f.override["GET operations/790"] = `{"name":"` + res + `operations/790"}`
	f.mu.Unlock()

	op, err := c.Sets.GetImportOperation(ctx, opName)
	if err != nil {
		t.Fatal(err)
	}
	// GET on the operation name as given, no body fields.
	wantReq(t, f.last(), "GET", "operations/789", "")
	if len(f.last().Body) != 0 {
		t.Errorf("body = %v, want empty", f.last().Body)
	}
	if got, ok := op.ImportedSet(); !op.Done || !ok || got != setName {
		t.Errorf("done op: Done=%v ImportedSet=(%q,%v)", op.Done, got, ok)
	}
	if done, err := op.Poll(ctx); !done || err != nil {
		t.Errorf("Poll on done op = %v, %v", done, err)
	}

	running, err := c.Sets.GetImportOperation(ctx, res+"operations/790")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := running.ImportedSet(); running.Done || ok || got != "" || running.Response != nil {
		t.Errorf("running op: Done=%v ImportedSet=(%q,%v) Response=%v", running.Done, got, ok, running.Response)
	}

	n := len(f.requests())
	if _, err := c.Sets.GetImportOperation(ctx, ""); err == nil || !strings.Contains(err.Error(), "operation name cannot be empty") {
		t.Errorf("empty name: err = %v", err)
	}
	if _, err := c.Sets.GetImportOperation(ctx, opName, evalsgo.WithDisplayName("x")); err == nil {
		t.Error("WithDisplayName accepted by GetImportOperation")
	}
	if got := len(f.requests()); got != n {
		t.Errorf("invalid calls sent %d requests", got-n)
	}

	// Delete operations carry no import result.
	del, err := c.Sets.Delete(ctx, "111")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := del.ImportedSet(); ok {
		t.Error("ImportedSet ok on a delete operation")
	}
}

// Oracle: test_import_evaluation_set_sends_harbor_dataset_without_gcs_destination,
// ..._sends_import_mode_and_target_name, ..._rejects_gcs_destination_with_harbor_dataset,
// ..._requires_gcs_destination_without_harbor_dataset,
// ..._rejects_harbor_dataset_with_another_source (reference bbeab40a5).
func TestSetsImportHarborWire(t *testing.T) {
	ctx, f, c := setup(t)
	op, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithDisplayName("harbor_set"))
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "POST", "evaluationSets:import", "")
	wantBody(t, f.last().Body, `{"evaluationSet":{"display_name":"harbor_set"},
		"harborDataset":{"gcs_uri":"gs://bucket/dataset"}}`)
	if !strings.Contains(op.Name, "/operations/") {
		t.Fatalf("op = %+v", op)
	}

	target := res + "evaluationSets/456"
	if _, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithOverwrite(target)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"evaluationSet":{"name":"`+target+`"},
		"harborDataset":{"gcs_uri":"gs://bucket/dataset"},"importMode":"OVERWRITE"}`)

	// ImportMode doc (reference c96a4e6e3): evaluation_set.encryption_spec must
	// match the overwritten set's, so it is sent next to the name.
	if _, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithOverwrite(target), evalsgo.WithEncryptionKey(kms)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"evaluationSet":{"name":"`+target+`","encryption_spec":{"kms_key_name":"`+kms+`"}},
		"harborDataset":{"gcs_uri":"gs://bucket/dataset"},"importMode":"OVERWRITE"}`)
	if _, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithEncryptionKey(kms)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"evaluationSet":{"encryption_spec":{"kms_key_name":"`+kms+`"}},
		"harborDataset":{"gcs_uri":"gs://bucket/dataset"}}`)

	n := len(f.requests())
	addDest := evalsgo.WithRaw(func(b map[string]any) {
		b["gcsDestination"] = map[string]any{"output_uri_prefix": "gs://bucket/output/"}
	})
	addTrace := evalsgo.WithRaw(func(b map[string]any) { b["cloudTraceSource"] = map[string]any{"project_id": "test-project"} })
	dropDest := evalsgo.WithRaw(func(b map[string]any) { delete(b, "gcsDestination") })
	cases := []struct {
		name string
		call func() error
		want string
	}{
		{"dest with harbor", func() error {
			_, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", addDest)
			return err
		}, "gcs_destination must not be set"},
		{"harbor plus another source", func() error {
			_, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", addTrace)
			return err
		}, "exactly one of"},
		{"no dest without harbor", func() error {
			_, err := c.Sets.Import(ctx, evalsgo.ImportFromCloudTrace("test-project", nil, nil), "gs://b/out/", dropDest)
			return err
		}, "gcs_destination is required"},
		{"empty uri", func() error {
			_, err := c.Sets.ImportHarbor(ctx, "")
			return err
		}, "URI cannot be empty"},
		{"empty overwrite name", func() error {
			_, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithOverwrite(""))
			return err
		}, "WithOverwrite needs"},
		{"overwrite with display name", func() error {
			_, err := c.Sets.ImportHarbor(ctx, "gs://bucket/dataset", evalsgo.WithOverwrite(target), evalsgo.WithDisplayName("x"))
			return err
		}, "cannot be combined"},
		{"overwrite on non-Harbor import", func() error {
			_, err := c.Sets.Import(ctx, evalsgo.ImportFromCloudTrace("test-project", nil, nil), "gs://b/out/", evalsgo.WithOverwrite(target))
			return err
		}, "not supported by Sets.Import"},
	}
	for _, tc := range cases {
		err := tc.call()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
	if got := len(f.requests()); got != n {
		t.Errorf("invalid Harbor imports sent %d requests", got-n)
	}
}

// --- evaluation items ------------------------------------------------------------

func TestItemsWire(t *testing.T) {
	ctx, f, c := setup(t)
	gcs := "gs://lakeyk-limited-bucket/agora_eval_080525/request_4813679498589372416.json"
	if _, err := c.Items.Create(ctx, evalsgo.ItemRequest, gcs, evalsgo.WithDisplayName("test_eval_item")); err != nil {
		t.Fatal(err)
	}
	// _CreateEvaluationItemParameters_to_vertex.
	wantReq(t, f.last(), "POST", "evaluationItems", "")
	wantBody(t, f.last().Body, `{"evaluationItemType":"REQUEST","gcsUri":"`+gcs+`","displayName":"test_eval_item"}`)
	if _, err := c.Items.Create(ctx, evalsgo.ItemHarborTask, gcs); err == nil {
		t.Error("HARBOR_TASK: want error")
	}

	// get_evaluation_item: path evaluationItems/{id}, then the payload is
	// read from Cloud Storage.
	it, err := c.Items.Get(ctx, res+"evaluationItems/1")
	if err != nil {
		t.Fatal(err)
	}
	reqs := f.requests()
	wantReq(t, reqs[len(reqs)-2], "GET", "evaluationItems/1", "")
	wantReq(t, reqs[len(reqs)-1], "GET", "/storage/v1/b/eval-bucket/o/items%2Frequest_1.json", "alt=media")
	if it.PayloadErr() != nil || it.Request == nil || it.Request.Prompt.Text != "What is the capital of France?" ||
		it.Request.CandidateResponses[0].Candidate != "gemini-2.5-flash" || it.Request.Prompt.TemplateValues["prompt"] == nil {
		t.Fatalf("request payload = %+v (err %v)", it.Request, it.PayloadErr())
	}

	it, err = c.Items.Get(ctx, "2")
	if err != nil {
		t.Fatal(err)
	}
	r := it.Result
	if r == nil || r.CandidateResults[0].Metric != "general_quality_v1" || *r.CandidateResults[0].Score != 0.75 ||
		!r.CandidateResults[0].RubricVerdicts[0].Verdict || r.CandidateResults[0].RubricVerdicts[0].EvaluatedRubric.Description != "The response is in English." {
		t.Fatalf("result payload = %+v", r)
	}

	// A failed payload read does not fail Get (reference behavior).
	f.override["GET /storage/v1/b/eval-bucket/o/items%2Frequest_1.json"] = "!"
	it, err = c.Items.Get(ctx, "1")
	if err != nil || it.Request != nil || it.PayloadErr() == nil {
		t.Errorf("failed payload read: item %+v, err %v, payloadErr %v", it, err, it.PayloadErr())
	}
}

// Oracle: test_get_evaluation_item_reads_harbor_result_from_gcs (4019ef60f).
func TestItemsGetHarborResult(t *testing.T) {
	ctx, f, c := setup(t)
	f.override["GET evaluationItems/789"] = `{"name":"projects/123/locations/us-central1/evaluationItems/789","evaluationItemType":"RESULT","gcsUri":"gs://bucket/results/result_789.json"}`
	for _, tc := range []struct{ name, payload string }{
		{"camelCase", `{"evaluationRun":"projects/123/locations/us-central1/evaluationRuns/456","candidateResults":[{"candidate":"coding-agent","metric":"harbor/reward","score":1.0}],"harborTask":{"dataset":"my-org/my-dataset","task":"task-1","gcsUri":"gs://bucket/dataset/task-1"}}`},
		{"snake_case", `{"evaluation_run":"projects/123/locations/us-central1/evaluationRuns/456","candidate_results":[{"candidate":"coding-agent","metric":"harbor/reward","score":1.0}],"harbor_task":{"dataset":"my-org/my-dataset","task":"task-1","gcs_uri":"gs://bucket/dataset/task-1"}}`},
	} {
		f.override["GET /storage/v1/b/bucket/o/results%2Fresult_789.json"] = tc.payload
		it, err := c.Items.Get(ctx, "projects/123/locations/us-central1/evaluationItems/789")
		if err != nil {
			t.Fatal(err)
		}
		wantReq(t, f.last(), "GET", "/storage/v1/b/bucket/o/results%2Fresult_789.json", "alt=media")
		score := 1.0
		want := &evalsgo.ItemResultPayload{
			EvaluationRun:    "projects/123/locations/us-central1/evaluationRuns/456",
			CandidateResults: []evalsgo.CandidateResult{{Candidate: "coding-agent", Metric: "harbor/reward", Score: &score}},
			HarborTask:       &evalsgo.HarborTask{Dataset: "my-org/my-dataset", Task: "task-1", GCSURI: "gs://bucket/dataset/task-1"},
		}
		if !reflect.DeepEqual(it.Result, want) {
			t.Errorf("%s: result = %+v (payloadErr %v), want %+v", tc.name, it.Result, it.PayloadErr(), want)
		}
	}
}

// Oracle: test_get_evaluation_item_reads_harbor_errors_from_gcs (4019ef60f).
func TestItemsGetHarborErrors(t *testing.T) {
	ctx, f, c := setup(t)
	f.override["GET evaluationItems/789"] = `{"name":"projects/123/locations/us-central1/evaluationItems/789","evaluationItemType":"RESULT","gcsUri":"gs://bucket/results/result_789.json"}`
	agentErr := `{"code":13,"message":"NonZeroAgentExitCodeError: exit 1"}`
	f.override["GET /storage/v1/b/bucket/o/results%2Fresult_789.json"] = `{"candidateResults":[{"candidate":"coding-agent","metric":"harbor","error":` + agentErr + `}],"request":{"candidateResponses":[{"candidate":"coding-agent","error":` + agentErr + `}]}}`
	it, err := c.Items.Get(ctx, "projects/123/locations/us-central1/evaluationItems/789")
	if err != nil {
		t.Fatal(err)
	}
	want := &evalsgo.Status{Code: 13, Message: "NonZeroAgentExitCodeError: exit 1"}
	r := it.Result
	if r == nil || len(r.CandidateResults) != 1 || r.Request == nil || len(r.Request.CandidateResponses) != 1 {
		t.Fatalf("result = %+v (payloadErr %v)", r, it.PayloadErr())
	}
	if got := r.CandidateResults[0].Error; !reflect.DeepEqual(got, want) || r.CandidateResults[0].Score != nil {
		t.Errorf("candidate result error = %+v, score %v; want %+v, no score", got, r.CandidateResults[0].Score, want)
	}
	if got := r.Request.CandidateResponses[0].Error; !reflect.DeepEqual(got, want) {
		t.Errorf("candidate response error = %+v, want %+v", got, want)
	}
}

// --- experiments ------------------------------------------------------------------

func TestExperimentsWire(t *testing.T) {
	ctx, f, c := setup(t)
	if _, err := c.Experiments.Create(ctx, evalsgo.WithDisplayName("sdk-update-delete-test"),
		evalsgo.WithLabels(map[string]string{"team": "evals"}), evalsgo.WithMergeStrategy(evalsgo.MergeSharedResultSet),
		evalsgo.WithMetadata(map[string]any{"commit": "abc"})); err != nil {
		t.Fatal(err)
	}
	// _CreateEvaluationExperimentParameters_to_vertex.
	wantReq(t, f.last(), "POST", "evaluationExperiments", "")
	wantBody(t, f.last().Body, `{"displayName":"sdk-update-delete-test","labels":{"team":"evals"},"mergeStrategy":"SHARED_RESULT_SET","metadata":{"commit":"abc"}}`)

	// Path "{name}": a full name is used as is (the fake strips the
	// /v1beta1/projects/my-project/locations/us-central1/ prefix).
	name, rel := res+"evaluationExperiments/exp-1", "evaluationExperiments/exp-1"
	if _, err := c.Experiments.Get(ctx, name); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", rel, "")
	if _, err := c.Experiments.Get(ctx, "exp-1"); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", rel, "")

	// _UpdateEvaluationExperimentConfig_to_vertex: update_mask goes to the
	// query, the rest to the body.
	up, err := c.Experiments.Update(ctx, name, evalsgo.WithDisplayName("renamed"), evalsgo.WithUpdateMask("display_name"))
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "PATCH", rel, "updateMask=display_name")
	wantBody(t, f.last().Body, `{"displayName":"renamed"}`)
	if up.DisplayName != "renamed" {
		t.Errorf("updated = %+v", up)
	}

	if _, err := c.Experiments.List(ctx, evalsgo.WithFilter(`display_name="my-experiment"`)); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationExperiments", "filter=display_name%3D%22my-experiment%22")

	if _, err := c.Experiments.Delete(ctx, name); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "DELETE", rel, "")
}

// --- registered metrics ------------------------------------------------------------

func TestMetricsWire(t *testing.T) {
	ctx, f, c := setup(t)
	m, err := c.Metrics.Create(ctx, evalsgo.LLM("custom_llm_metric", "test_prompt_template"),
		evalsgo.WithDisplayName("test_metric"), evalsgo.WithDescription("test_description"), evalsgo.WithEncryptionKey(kms))
	if err != nil {
		t.Fatal(err)
	}
	// _CreateEvaluationMetricParameters_to_vertex + t_metric_for_registry.
	wantReq(t, f.last(), "POST", "evaluationMetrics", "")
	wantBody(t, f.last().Body, `{"displayName":"test_metric","description":"test_description",
		"metric":{"llm_based_metric_spec":{"metric_prompt_template":"test_prompt_template"}},
		"encryptionSpec":{"kms_key_name":"`+kms+`"}}`)
	if m.Name != res+"evaluationMetrics/42" {
		t.Errorf("metric = %+v", m)
	}

	// Display name falls back to the metric name; code metrics map to
	// custom_code_execution_spec.evaluation_function.
	code := "def evaluate(instance):\n  return 1.0"
	if _, err := c.Metrics.Create(ctx, evalsgo.CodeExecution("Exactish", code)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"displayName":"exactish","metric":{"custom_code_execution_spec":{"evaluation_function":"def evaluate(instance):\n  return 1.0"}}}`)

	n := len(f.requests())
	// The reference cannot register predefined metrics (t_metric_for_registry
	// raises "Unsupported metric type").
	if _, err := c.Metrics.Create(ctx, evalsgo.Predefined(evalsgo.GeneralQuality)); err == nil {
		t.Error("predefined registration: want error")
	}
	if len(f.requests()) != n {
		t.Error("invalid create sent a request")
	}

	if _, err := c.Metrics.Get(ctx, m.Name); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationMetrics/42", "") // path "{evaluation_metric}"
	page, err := c.Metrics.List(ctx, evalsgo.WithFilter(`display_name="tone-check-v1"`), evalsgo.WithOrderBy("create_time desc"))
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "GET", "evaluationMetrics", "filter=display_name%3D%22tone-check-v1%22&orderBy=create_time+desc")
	if page.Items[0].DisplayName != "tone-check-v1" {
		t.Errorf("page = %+v", page.Items[0])
	}
	if _, err := c.Metrics.Delete(ctx, m.Name); err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "DELETE", "evaluationMetrics/42", "")
}

// --- evaluation runs ------------------------------------------------------------------

const gcsDest = "gs://lakeyk-limited-bucket/eval_run_output"

func agentInfo() evalsgo.AgentInfo {
	return evalsgo.AgentInfo{
		Name: "agent-1",
		Agents: map[string]evalsgo.AgentConfig{"agent-1": {
			ID: "agent-1", Instruction: "agent-1 instruction",
			Tools: []map[string]any{{"function_declarations": []any{map[string]any{"name": "get_weather", "description": "Get weather in a location"}}}},
		}},
		RootAgentID: "agent-1",
	}
}

// Mirrors test_create_eval_run_data_source_evaluation_set.
func TestRunsCreateAgentWire(t *testing.T) {
	ctx, f, c := setup(t)
	evalSet := res + "evaluationSets/111"
	agent := "projects/123/locations/us-central1/reasoningEngines/456"
	metrics := []evalsgo.Metric{
		evalsgo.RunMetric("general_quality_v1", map[string]any{"predefined_metric_spec": map[string]any{"metric_spec_name": "general_quality_v1"}}),
		evalsgo.Predefined(evalsgo.FinalResponseQuality, evalsgo.WithVersion("v1")), // pinned as in the reference test since 0baa7b2d3
		evalsgo.RunMetric("llm_metric", map[string]any{"llm_based_metric_spec": map[string]any{"metric_prompt_template": "Evaluate the fluency."}}),
		evalsgo.RunMetric("exact_match", map[string]any{"computation_based_metric_spec": map[string]any{"type": "EXACT_MATCH"}}),
		evalsgo.RunMetric("exact_match_2", map[string]any{"computation_based_metric_spec": map[string]any{"type": "BLEU", "parameters": map[string]any{"use_effective_order": true}}}),
	}
	run, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet(evalSet), gcsDest, metrics,
		evalsgo.WithDisplayName("test4"), evalsgo.WithAgentInfo(agentInfo()), evalsgo.WithAgent(agent),
		evalsgo.WithLabels(map[string]string{"label1": "value1"}))
	if err != nil {
		t.Fatal(err)
	}
	reqs := f.requests()
	// _get_default_prompt_template: GET the set, GET its first item (and its
	// payload), then create the experiment, then the run.
	if len(reqs) != 5 {
		t.Fatalf("got %d requests: %+v", len(reqs), reqs)
	}
	wantReq(t, reqs[0], "GET", "evaluationSets/111", "")
	wantReq(t, reqs[1], "GET", "evaluationItems/1", "")
	wantReq(t, reqs[2], "GET", "/storage/v1/b/eval-bucket/o/items%2Frequest_1.json", "alt=media")
	wantReq(t, reqs[3], "POST", "evaluationExperiments", "")
	wantBody(t, reqs[3].Body, `{"displayName":"test4"}`)
	wantReq(t, reqs[4], "POST", "evaluationRuns", "")
	wantBody(t, reqs[4].Body, `{
		"displayName":"test4",
		"dataSource":{"evaluation_set":"`+evalSet+`"},
		"evaluationConfig":{
			"metrics":[
				{"metric":"general_quality_v1","metricConfig":{"predefinedMetricSpec":{"metric_spec_name":"general_quality_v1"}}},
				{"metric":"final_response_quality_v1","metricConfig":{"predefinedMetricSpec":{"metric_spec_name":"final_response_quality_v1"}}},
				{"metric":"llm_metric","metricConfig":{"llmBasedMetricSpec":{"metric_prompt_template":"Evaluate the fluency."}}},
				{"metric":"exact_match","metricConfig":{"computationBasedMetricSpec":{"type":"EXACT_MATCH"}}},
				{"metric":"exact_match_2","metricConfig":{"computationBasedMetricSpec":{"type":"BLEU","parameters":{"use_effective_order":true}}}}],
			"outputConfig":{"gcs_destination":{"output_uri_prefix":"`+gcsDest+`"}}},
		"labels":{"label1":"value1","vertex-ai-evaluation-agent-engine-id":"456"},
		"inferenceConfigs":{"agent-1":{
			"agentRunConfig":{"agentEngine":"`+agent+`","userSimulatorConfig":{"max_turn":5}},
			"agents":{"agent-1":{"agent_id":"agent-1","instruction":"agent-1 instruction","tools":[{"function_declarations":[{"name":"get_weather","description":"Get weather in a location"}]}]}},
			"promptTemplate":{"prompt_template":"{prompt}"}}},
		"evaluationExperiment":"`+res+`evaluationExperiments/exp-1"}`)
	if run.State != evalsgo.RunStatePending || run.Labels["vertex-ai-evaluation-agent-engine-id"] != "456" {
		t.Errorf("run = %+v", run)
	}
	if ic := run.InferenceConfigs["agent-1"]; ic.AgentRun == nil || ic.AgentRun.AgentEngine != agent || ic.AgentRun.UserSimulator.MaxTurn != 5 {
		t.Errorf("decoded inference config = %+v", ic)
	}
	if s, ok := run.DataSource.EvaluationSet(); !ok || s != evalSet {
		t.Errorf("data source = %v %v", s, ok)
	}
}

// Mirrors test_create_eval_run_with_gemini_agent and the managed-agent
// metric check.
func TestRunsCreateGeminiAgentWire(t *testing.T) {
	ctx, f, c := setup(t)
	agent := "projects/model-evaluation-dev/locations/global/agents/test-agent-eval"
	frq := evalsgo.RunMetric("final_response_quality_v1", map[string]any{"predefined_metric_spec": map[string]any{"metric_spec_name": "final_response_quality_v1"}})
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), gcsDest, []evalsgo.Metric{frq},
		evalsgo.WithDisplayName("test_gemini_agent"), evalsgo.WithAgentInfo(evalsgo.AgentInfo{Name: "gemini-agent"}),
		evalsgo.WithAgent(agent), evalsgo.WithUserSimulator(evalsgo.UserSimulatorConfig{MaxTurn: 3}),
		evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.requests()); n != 1 { // no lookups for BigQuery, no experiment creation
		t.Fatalf("got %d requests", n)
	}
	wantBody(t, f.last().Body, `{"displayName":"test_gemini_agent",
		"dataSource":{"bigquery_request_set":{"uri":"bq://p.d.t","prompt_column":"request"}},
		"evaluationConfig":{"metrics":[{"metric":"final_response_quality_v1","metricConfig":{"predefinedMetricSpec":{"metric_spec_name":"final_response_quality_v1"}}}],
			"outputConfig":{"gcs_destination":{"output_uri_prefix":"`+gcsDest+`"}}},
		"inferenceConfigs":{"gemini-agent":{"agentRunConfig":{"geminiAgentConfig":{"gemini_agent":"`+agent+`"},"userSimulatorConfig":{"max_turn":3}}}},
		"evaluationExperiment":"`+res+`evaluationExperiments/exp-1"}`)

	if _, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet("s"), gcsDest, []evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality)}, evalsgo.WithAgent(agent)); err == nil ||
		!strings.Contains(err.Error(), "Managed Agent") {
		t.Errorf("unsupported managed-agent metric: err = %v", err)
	}
	if n := len(f.requests()); n != 1 {
		t.Errorf("invalid run sent requests")
	}
}

// Mirrors test_agent_run_config_session_input_to_vertex / _from_vertex:
// the session state is sent as sessionState, and decoded back into State.
func TestAgentRunConfigSessionInputWire(t *testing.T) {
	ctx, f, c := setup(t)
	engine := "projects/p/locations/l/reasoningEngines/1"
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest,
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.FinalResponseQuality)},
		evalsgo.WithInferenceConfig("c", evalsgo.InferenceConfig{AgentRun: &evalsgo.AgentRunConfig{
			AgentEngine:  engine,
			SessionInput: &evalsgo.SessionInput{UserID: "user1", State: map[string]string{"key": "value"}},
		}}),
		evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	if err != nil {
		t.Fatal(err)
	}
	ic := f.last().Body["inferenceConfigs"].(map[string]any)["c"].(map[string]any)
	wantBody(t, ic["agentRunConfig"].(map[string]any), `{"agentEngine":"`+engine+`",
		"sessionInput":{"userId":"user1","sessionState":{"key":"value"}}}`)
	si := run.InferenceConfigs["c"].AgentRun.SessionInput
	if si == nil || si.UserID != "user1" || si.State["key"] != "value" || len(si.State) != 1 {
		t.Errorf("decoded session input = %+v", si)
	}

	// Server form decodes, snake_case too; state keys are never rewritten.
	for _, raw := range []string{
		`{"agentRunConfig":{"agentEngine":"` + engine + `","sessionInput":{"userId":"user1","sessionState":{"my_key":"value"}}}}`,
		`{"agent_run_config":{"agent_engine":"` + engine + `","session_input":{"user_id":"user1","session_state":{"my_key":"value"}}}}`,
	} {
		var got evalsgo.InferenceConfig
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			t.Fatal(err)
		}
		if got.AgentRun == nil || got.AgentRun.AgentEngine != engine || got.AgentRun.SessionInput == nil ||
			got.AgentRun.SessionInput.UserID != "user1" || got.AgentRun.SessionInput.State["my_key"] != "value" {
			t.Errorf("%s: decoded = %+v", raw, got.AgentRun)
		}
	}
}

func TestRunsCreateModelWire(t *testing.T) {
	ctx, f, c := setup(t)
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest,
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithVersion("v2")), evalsgo.Registered("my_custom_metric", res+"evaluationMetrics/6048")},
		evalsgo.WithInferenceConfig("model_1", evalsgo.InferenceConfig{Model: "gemini-2.5-flash", PromptTemplate: evalsgo.InlineTemplate("Test the {prompt}")}),
		evalsgo.WithLossAnalysisMetrics(evalsgo.Predefined(evalsgo.MultiTurnTaskSuccess)),
		evalsgo.WithRedTeaming(evalsgo.RedTeamingConfig{AttackCategories: []string{"FINANCIAL_OR_CREDENTIAL_PHISHING"},
			VulnerableTools: []evalsgo.VulnerableTool{{ToolName: "search_flights", JSONPaths: []string{"$.flights[0].description"}}}}),
		evalsgo.WithCrossRegionModel(), evalsgo.WithEncryptionKey(kms), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	if err != nil {
		t.Fatal(err)
	}
	b := f.last().Body
	if !strings.HasPrefix(b["displayName"].(string), "evaluation_run_") {
		t.Errorf("display name = %v", b["displayName"])
	}
	delete(b, "displayName")
	wantBody(t, b, `{
		"dataSource":{"bigquery_request_set":{"uri":"bq://p.d.t"}},
		"evaluationConfig":{
			"metrics":[
				{"metric":"general_quality_v2","metricConfig":{"predefinedMetricSpec":{"metric_spec_name":"general_quality_v2"}}},
				{"metric":"my_custom_metric","metricResourceName":"`+res+`evaluationMetrics/6048"}],
			"outputConfig":{"gcs_destination":{"output_uri_prefix":"`+gcsDest+`"}},
			"lossAnalysisConfig":[{"metric":"multi_turn_task_success_v2","candidate":"model_1"}],
			"allowCrossRegionModel":true},
		"inferenceConfigs":{"model_1":{"model":"projects/my-project/locations/us-central1/publishers/google/models/gemini-2.5-flash","promptTemplate":{"prompt_template":"Test the {prompt}"}}},
		"analysisConfigs":[{"red_teaming_analysis_config":{"attack_categories":["FINANCIAL_OR_CREDENTIAL_PHISHING"],"vulnerable_tools":[{"tool_name":"search_flights","json_paths":["$.flights[0].description"]}]}}],
		"encryptionSpec":{"kms_key_name":"`+kms+`"},
		"evaluationExperiment":"`+res+`evaluationExperiments/exp-1"}`)
}

func TestRunsCreateRejectsBeforeSending(t *testing.T) {
	ctx, f, c := setup(t)
	ds := evalsgo.FromEvaluationSet(res + "evaluationSets/111")
	cases := map[string][]evalsgo.Option{
		"agent info + inference": {evalsgo.WithAgentInfo(agentInfo()), evalsgo.WithInferenceConfig("c", evalsgo.InferenceConfig{Model: "gemini-2.5-flash"})},
		"loss metrics + configs": {evalsgo.WithLossAnalysisMetrics(evalsgo.Predefined(evalsgo.Safety)), evalsgo.WithLossAnalysisConfigs(evalsgo.LossAnalysisConfig{Metric: "safety_v1"})},
		"bad model":              {evalsgo.WithInferenceConfig("c", evalsgo.InferenceConfig{Model: "gpt-4o"})},
		"loss multi-candidate": {evalsgo.WithInferenceConfig("a", evalsgo.InferenceConfig{Model: "gemini-2.5-flash"}),
			evalsgo.WithInferenceConfig("b", evalsgo.InferenceConfig{Model: "gemini-2.5-pro"}), evalsgo.WithLossAnalysisMetrics(evalsgo.Predefined(evalsgo.Safety))},
		"option for another call": {evalsgo.WithPageSize(3)},
	}
	for name, opts := range cases {
		if _, err := c.Runs.Create(ctx, ds, gcsDest, nil, opts...); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if _, err := c.Runs.Create(ctx, evalsgo.DataSource{}, gcsDest, nil); err == nil {
		t.Error("zero data source: want error")
	}
	if _, err := c.Runs.Create(ctx, ds, gcsDest, []evalsgo.Metric{evalsgo.Predefined("coherence")}); err == nil {
		t.Error("GCS-backed prebuilt metric: want error")
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("invalid runs sent %d requests", n)
	}
}

func TestRunsGetWire(t *testing.T) {
	ctx, f, c := setup(t)
	run, err := c.Runs.Get(ctx, res+"evaluationRuns/9", evalsgo.WithResultItems())
	if err != nil {
		t.Fatal(err)
	}
	reqs := f.requests()
	wantReq(t, reqs[0], "GET", "evaluationRuns/9", "")
	wantReq(t, reqs[1], "GET", "evaluationSets/555", "")
	if len(run.ResultItems) != 2 || run.ResultItems[1].Result == nil {
		t.Fatalf("result items = %+v", run.ResultItems)
	}
	if !run.Done() || run.Results.SummaryMetrics == nil {
		t.Errorf("run = %+v", run)
	}
	uri, cols, ok := run.DataSource.BigQuery()
	if !ok || uri != "bq://my-project.evals.requests" || cols.Prompt != "request" {
		t.Errorf("data source = %q %+v %v", uri, cols, ok)
	}
	if tpl, _ := run.InferenceConfigs["candidate-1"].PromptTemplate.Inline(); tpl != "{prompt}" {
		t.Errorf("template = %q", tpl)
	}
}

// Harbor run config + service account (sync b9fe3278f). Oracle:
// TestGetEvaluationRun in test_evals.py.
const (
	harborSA      = "eval-runner@my-project.iam.gserviceaccount.com"
	harborModel   = "projects/my-project/locations/global/publishers/google/models/gemini-model"
	harborNet     = "projects/my-project/global/networks/my-network"
	harborSubnet  = "projects/my-project/regions/us-central1/subnetworks/my-subnetwork"
	harborRunPath = "evaluationRuns/456"
)

func getHarborRun(t *testing.T, resp string) *evalsgo.EvaluationRun {
	t.Helper()
	ctx, f, c := setup(t)
	f.override["GET "+harborRunPath] = resp
	run, err := c.Runs.Get(ctx, "projects/123/locations/us-central1/evaluationRuns/456")
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestRunsGetHarborFields(t *testing.T) {
	run := getHarborRun(t, `{"name":"projects/123/locations/us-central1/evaluationRuns/456",
		"serviceAccount":"`+harborSA+`",
		"inferenceConfigs":{"coding-agent":{"harborRunConfig":{
			"codingAgent":{"agent":"antigravity-cli","agentModel":"`+harborModel+`",
				"agentModelConfig":{"thinkingConfig":{"thinkingLevel":"HIGH"}}},
			"batchJobConfig":{"networkSpec":{"network":"`+harborNet+`","subnetwork":"`+harborSubnet+`"}},
			"harborOutputConfig":{"gcsDestination":{"outputUriPrefix":"gs://bucket/harbor-output"}}}}}}`)
	if run.ServiceAccount != harborSA {
		t.Errorf("service account = %q", run.ServiceAccount)
	}
	want := map[string]evalsgo.InferenceConfig{"coding-agent": {HarborRun: &evalsgo.HarborRunConfig{
		CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli", Model: harborModel,
			ModelConfig: &evalsgo.HarborModelConfig{ThinkingLevel: "HIGH"}},
		BatchJob:        &evalsgo.HarborBatchJobConfig{Network: &evalsgo.NetworkSpec{Network: harborNet, Subnetwork: harborSubnet}},
		OutputURIPrefix: "gs://bucket/harbor-output",
	}}}
	if !reflect.DeepEqual(run.InferenceConfigs, want) {
		t.Errorf("inference configs = %s\nwant %s", canon(t, run.InferenceConfigs), canon(t, want))
	}
}

// Sync 981e63eb7: the reference now derives "harbor_result" aggregates in its
// client-side EvaluationResult, which Go does not build (D16, D36, D80). Pin
// that the inputs stay reachable unchanged: the Harbor dataset metric object
// and failed-item count in SummaryMetrics. Oracle inputs:
// test_get_evaluation_run_shows_harbor_mean_as_harbor_result_metric,
// test_get_evaluation_run_shows_each_harbor_reward_name.
func TestRunsGetHarborSummaryMetricsStayWireForm(t *testing.T) {
	run := getHarborRun(t, `{"name":"projects/123/locations/us-central1/evaluationRuns/456",
		"evaluationResults":{"evaluationSet":"projects/123/locations/us-central1/evaluationSets/789",
			"summaryMetrics":{"metrics":{"coding-agent/harbor":{"reward":0.5,"correctness":0.25},
				"coding-agent/harbor_failed_items":1,"coding-agent/general_quality_v1/AVERAGE":0.75}}}}`)
	if run.Results == nil {
		t.Fatal("no results")
	}
	want := map[string]any{"metrics": map[string]any{
		"coding-agent/harbor":                     map[string]any{"reward": 0.5, "correctness": 0.25},
		"coding-agent/harbor_failed_items":        1.0,
		"coding-agent/general_quality_v1/AVERAGE": 0.75,
	}}
	if !reflect.DeepEqual(run.Results.SummaryMetrics, want) {
		t.Errorf("summary metrics = %v, want %v", run.Results.SummaryMetrics, want)
	}
}

// Sync bcefa4f2d: the reference's Harbor stdev now counts a result item with
// no result as a task with no reward. Go does not compute the stdev (D80), so
// pin that callers can: such items stay in ResultItems, told apart by
// PayloadErr and an empty Result. Oracle inputs:
// test_get_evaluation_run_uses_zero_reward_of_unread_harbor_result.
func TestRunsGetHarborKeepsUnreadResultItems(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		wantErr       bool
	}{
		{"empty result", `{}`, false},
		{"result file not found", "!", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, f, c := setup(t)
			f.override["GET "+harborRunPath] = `{"name":"` + res + harborRunPath + `","evaluationResults":{"evaluationSet":"` + res + `evaluationSets/789",
				"summaryMetrics":{"metrics":{"coding-agent/harbor":{"mean":0.5},"coding-agent/harbor_failed_items":1}}}}`
			f.override["GET evaluationSets/789"] = `{"name":"` + res + `evaluationSets/789","evaluationItems":["` + res + `evaluationItems/10","` + res + `evaluationItems/11"]}`
			for _, id := range []string{"10", "11"} {
				f.override["GET evaluationItems/"+id] = `{"name":"` + res + `evaluationItems/` + id + `","evaluationItemType":"RESULT","gcsUri":"gs://bucket/` + id + `.json"}`
			}
			f.override["GET /storage/v1/b/bucket/o/10.json"] = `{"candidateResults":[{"candidate":"coding-agent","metric":"harbor/reward","score":1.0}],"harborTask":{"dataset":"d","task":"t"}}`
			f.override["GET /storage/v1/b/bucket/o/11.json"] = tc.payload

			run, err := c.Runs.Get(ctx, "456", evalsgo.WithResultItems())
			if err != nil {
				t.Fatal(err)
			}
			if len(run.ResultItems) != 2 {
				t.Fatalf("got %d result items, want 2", len(run.ResultItems))
			}
			if r := run.ResultItems[0].Result; r == nil || len(r.CandidateResults) != 1 {
				t.Errorf("read item: result = %+v, want one candidate result", r)
			}
			unread := run.ResultItems[1]
			if r := unread.Result; r != nil && (len(r.CandidateResults) != 0 || r.Request != nil) {
				t.Errorf("unread item: result = %+v, want none", r)
			}
			if got := unread.PayloadErr() != nil; got != tc.wantErr {
				t.Errorf("unread item: PayloadErr = %v, want error: %v", unread.PayloadErr(), tc.wantErr)
			}
		})
	}
}

// Sync 1c7263ac9: the reference now shows the item error when a candidate's own
// error has no message. Go does not merge the two (D80), so pin that callers
// can: both stay reachable, and an empty candidate error is not dropped. Oracle
// inputs:
// test_get_evaluation_run_shows_item_error_message_without_candidate_message.
func TestRunsGetHarborKeepsItemAndCandidateErrors(t *testing.T) {
	for _, tc := range []struct {
		name, candidateErr string
		want               *evalsgo.Status
	}{
		{"empty", `{}`, &evalsgo.Status{}},
		{"code only", `{"code":4}`, &evalsgo.Status{Code: 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, f, c := setup(t)
			f.override["GET "+harborRunPath] = `{"name":"` + res + harborRunPath + `","evaluationResults":{"evaluationSet":"` + res + `evaluationSets/789"}}`
			f.override["GET evaluationSets/789"] = `{"name":"` + res + `evaluationSets/789","evaluationItems":["` + res + `evaluationItems/10"]}`
			f.override["GET evaluationItems/10"] = `{"name":"` + res + `evaluationItems/10","evaluationItemType":"RESULT","gcsUri":"gs://bucket/10.json","error":{"code":9,"message":"All candidates have errors."}}`
			f.override["GET /storage/v1/b/bucket/o/10.json"] = `{"candidateResults":[{"candidate":"coding-agent","metric":"harbor","error":` + tc.candidateErr + `}],"request":{"candidateResponses":[{"candidate":"coding-agent"}]},"harborTask":{"dataset":"d","task":"t"}}`

			run, err := c.Runs.Get(ctx, "456", evalsgo.WithResultItems())
			if err != nil {
				t.Fatal(err)
			}
			if len(run.ResultItems) != 1 {
				t.Fatalf("got %d result items, want 1", len(run.ResultItems))
			}
			it := run.ResultItems[0]
			if want := (&evalsgo.Status{Code: 9, Message: "All candidates have errors."}); !reflect.DeepEqual(it.Error, want) {
				t.Errorf("item error = %+v, want %+v", it.Error, want)
			}
			if it.Result == nil || len(it.Result.CandidateResults) != 1 {
				t.Fatalf("result = %+v (payloadErr %v), want one candidate result", it.Result, it.PayloadErr())
			}
			if got := it.Result.CandidateResults[0].Error; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("candidate error = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRunsGetHarborDropsUnknownFields(t *testing.T) {
	want := map[string]evalsgo.InferenceConfig{"coding-agent": {HarborRun: &evalsgo.HarborRunConfig{
		CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli"}}}}
	for name, resp := range map[string]string{
		// test_get_evaluation_run_drops_raw_agent_trajectory_destination
		"rawAgentTrajectoryDestination": `{"name":"n","inferenceConfigs":{"coding-agent":{
			"harborRunConfig":{"codingAgent":{"agent":"antigravity-cli"}},
			"rawAgentTrajectoryDestination":{"gcsDestination":{"outputUriPrefix":"gs://bucket/raw"}}}}}`,
		// test_get_evaluation_run_drops_unknown_harbor_run_config_fields
		"unknown harbor fields": `{"name":"n","inferenceConfigs":{"coding-agent":{"harborRunConfig":{
			"codingAgent":{"agent":"antigravity-cli","unknownField":"value"},
			"unknownMessage":{"name":"value"},"unknownList":[{"name":"value"}]}}}}`,
	} {
		run := getHarborRun(t, resp)
		if !reflect.DeepEqual(run.InferenceConfigs, want) {
			t.Errorf("%s: inference configs = %s", name, canon(t, run.InferenceConfigs))
		}
		// Raw keeps what the typed view drops.
		ic := run.Raw()["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any)
		if len(ic) < 2 && len(ic["harborRunConfig"].(map[string]any)) < 2 {
			t.Errorf("%s: raw lost fields: %v", name, ic)
		}
	}
}

func TestRunsCreateHarborWire(t *testing.T) {
	ctx, f, c := setup(t)
	harbor := &evalsgo.HarborRunConfig{
		CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli", Model: harborModel,
			ModelConfig: &evalsgo.HarborModelConfig{ThinkingLevel: "HIGH"}},
		BatchJob:        &evalsgo.HarborBatchJobConfig{Network: &evalsgo.NetworkSpec{Network: harborNet, Subnetwork: harborSubnet}},
		OutputURIPrefix: "gs://bucket/harbor-output",
	}
	run, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest, nil,
		evalsgo.WithInferenceConfig("coding-agent", evalsgo.InferenceConfig{HarborRun: harbor}),
		evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	if err != nil {
		t.Fatal(err)
	}
	b := f.last().Body
	if b["serviceAccount"] != harborSA {
		t.Errorf("serviceAccount = %v", b["serviceAccount"])
	}
	// _EvaluationRunInferenceConfig_to_vertex copies harbor_run_config as
	// is, so nested keys stay snake_case (D15).
	wantBody(t, b["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any), `{"harborRunConfig":{
		"coding_agent":{"agent":"antigravity-cli","agent_model":"`+harborModel+`",
			"agent_model_config":{"thinking_config":{"thinking_level":"HIGH"}}},
		"batch_job_config":{"network_spec":{"network":"`+harborNet+`","subnetwork":"`+harborSubnet+`"}},
		"harbor_output_config":{"gcs_destination":{"output_uri_prefix":"gs://bucket/harbor-output"}}}}`)
	if got := run.InferenceConfigs["coding-agent"].HarborRun; !reflect.DeepEqual(got, harbor) {
		t.Errorf("echoed harbor = %s", canon(t, got))
	}

	// An empty model config is sent as {} (docs: for a model without a
	// thinking level, set an empty config).
	_, err = c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest, nil,
		evalsgo.WithInferenceConfig("c", evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{
			CodingAgent:     &evalsgo.HarborCodingAgent{Agent: "antigravity-cli", ModelConfig: &evalsgo.HarborModelConfig{}},
			OutputURIPrefix: "gs://bucket/o"}}),
		evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"))
	if err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body["inferenceConfigs"].(map[string]any)["c"].(map[string]any), `{"harborRunConfig":{
		"coding_agent":{"agent":"antigravity-cli","agent_model_config":{}},
		"harbor_output_config":{"gcs_destination":{"output_uri_prefix":"gs://bucket/o"}}}}`)
}

func TestRunsCreateHarborRequirements(t *testing.T) {
	ctx, f, c := setup(t)
	ds := evalsgo.FromEvaluationSet(res + "evaluationSets/111")
	withOut := evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{OutputURIPrefix: "gs://bucket/o"}}
	noOut := evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli"}}}
	// The output folder is no longer checked: it defaults to dest (bcdfd1c46).
	cases := map[string]struct {
		opts  []evalsgo.Option
		field string
	}{
		"no service account":                   {[]evalsgo.Option{evalsgo.WithInferenceConfig("c", withOut)}, "WithServiceAccount"},
		"no service account, no output folder": {[]evalsgo.Option{evalsgo.WithInferenceConfig("c", noOut)}, "WithServiceAccount"},
	}
	for name, tc := range cases {
		_, err := c.Runs.Create(ctx, ds, gcsDest, nil, tc.opts...)
		var e *evalsgo.Error
		if !errors.As(err, &e) || e.Field != tc.field {
			t.Errorf("%s: err = %v, want field %s", name, err, tc.field)
		}
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("invalid Harbor runs sent %d requests (experiment auto-creation must come after the check)", n)
	}
	// WithoutValidation lets WithRaw supply the fields instead.
	_, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest, nil,
		evalsgo.WithInferenceConfig("c", noOut), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1"),
		evalsgo.WithRaw(func(b map[string]any) { b["serviceAccount"] = harborSA }), evalsgo.WithoutValidation())
	if err != nil {
		t.Fatal(err)
	}
	if f.last().Body["serviceAccount"] != harborSA {
		t.Errorf("raw service account not sent: %v", f.last().Body)
	}
	// A service account without Harbor is fine and is sent.
	if _, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{}), gcsDest, nil,
		evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1")); err != nil {
		t.Fatal(err)
	}
}

// Harbor defaults in create_evaluation_run (sync bcdfd1c46). Oracle:
// TestCreateEvaluationRunHarbor in test_evals.py.

const harborExp = res + "evaluationExperiments/e1"

func harborConfig(model string) evalsgo.InferenceConfig {
	return evalsgo.InferenceConfig{HarborRun: &evalsgo.HarborRunConfig{
		CodingAgent: &evalsgo.HarborCodingAgent{Agent: "antigravity-cli", Model: model}}}
}

func createHarbor(t *testing.T, ctx context.Context, f *fake, c *evalsgo.Client, cfg evalsgo.InferenceConfig, dest string) map[string]any {
	t.Helper()
	_, err := c.Runs.Create(ctx, evalsgo.FromEvaluationSet(res+"evaluationSets/789"), dest, nil,
		evalsgo.WithInferenceConfig("coding-agent", cfg), evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(harborExp))
	if err != nil {
		t.Fatal(err)
	}
	return f.last().Body
}

func codingAgentWire(b map[string]any) map[string]any {
	return b["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any)["harborRunConfig"].(map[string]any)["coding_agent"].(map[string]any)
}

func TestRunsCreateHarborDefaults(t *testing.T) {
	ctx, f, c := setup(t)
	// test_create_evaluation_run_uses_dest_for_harbor_output_if_not_set +
	// ..._sends_empty_agent_model_config_if_not_set
	b := createHarbor(t, ctx, f, c, harborConfig(harborModel), "gs://bucket/output")
	wantBody(t, b["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any), `{"harborRunConfig":{
		"coding_agent":{"agent":"antigravity-cli","agent_model":"`+harborModel+`","agent_model_config":{}},
		"harbor_output_config":{"gcs_destination":{"output_uri_prefix":"gs://bucket/output"}}}}`)
	if b["serviceAccount"] != harborSA {
		t.Errorf("serviceAccount = %v", b["serviceAccount"])
	}
	// test_create_evaluation_run_without_metrics_sends_no_metrics
	if m, _ := b["evaluationConfig"].(map[string]any)["metrics"].([]any); len(m) != 0 {
		t.Errorf("metrics = %v", m)
	}
	// test_create_evaluation_run_harbor_does_not_fetch_evaluation_set
	reqs := f.requests()
	if len(reqs) != 1 || reqs[0].Method != "POST" || reqs[0].Path != "evaluationRuns" {
		t.Errorf("requests = %v, want only POST evaluationRuns", reqs)
	}
	// A set output folder and thinking level are kept.
	cfg := harborConfig("gemini-model")
	cfg.HarborRun.CodingAgent.ModelConfig = &evalsgo.HarborModelConfig{ThinkingLevel: "HIGH"}
	cfg.HarborRun.OutputURIPrefix = "gs://bucket/harbor-output"
	b = createHarbor(t, ctx, f, c, cfg, "gs://bucket/output")
	wantBody(t, b["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any), `{"harborRunConfig":{
		"coding_agent":{"agent":"antigravity-cli","agent_model":"`+harborModel+`","agent_model_config":{"thinking_config":{"thinking_level":"HIGH"}}},
		"harbor_output_config":{"gcs_destination":{"output_uri_prefix":"gs://bucket/harbor-output"}}}}`)
}

func TestRunsCreateHarborReusedConfigUsesNewDest(t *testing.T) {
	// test_create_evaluation_run_reused_inference_configs_use_new_dest
	ctx, f, c := setup(t)
	cfg := harborConfig("gemini-model")
	createHarbor(t, ctx, f, c, cfg, "gs://bucket/first")
	b := createHarbor(t, ctx, f, c, cfg, "gs://bucket/second")
	got := b["inferenceConfigs"].(map[string]any)["coding-agent"].(map[string]any)["harborRunConfig"].(map[string]any)["harbor_output_config"]
	wantBody(t, got.(map[string]any), `{"gcs_destination":{"output_uri_prefix":"gs://bucket/second"}}`)
	// The caller's config is not changed.
	if !reflect.DeepEqual(cfg, harborConfig("gemini-model")) {
		t.Errorf("caller config changed: %s", canon(t, cfg))
	}
}

func TestRunsCreateHarborAgentModel(t *testing.T) {
	ctx, f, c := setup(t)
	for in, want := range map[string]string{
		// test_create_evaluation_run_expands_short_agent_model
		"gemini-model":                          "projects/my-project/locations/global/publishers/google/models/gemini-model",
		"claude-model":                          "projects/my-project/locations/global/publishers/anthropic/models/claude-model",
		"google/gemini-model":                   "projects/my-project/locations/global/publishers/google/models/gemini-model",
		"anthropic/claude-model":                "projects/my-project/locations/global/publishers/anthropic/models/claude-model",
		"publishers/google/models/gemini-model": "projects/my-project/locations/global/publishers/google/models/gemini-model",
		// test_create_evaluation_run_keeps_full_or_unknown_agent_model
		"projects/other-project/locations/us/publishers/anthropic/models/claude-model": "projects/other-project/locations/us/publishers/anthropic/models/claude-model",
		"other-model":         "other-model",
		"models/gemini-model": "models/gemini-model",
	} {
		b := createHarbor(t, ctx, f, c, harborConfig(in), gcsDest)
		if got := codingAgentWire(b)["agent_model"]; got != want {
			t.Errorf("%s: agent_model = %v, want %s", in, got, want)
		}
	}
}

func TestRunsCreateHarborAgentModelNoProject(t *testing.T) {
	// test_create_evaluation_run_short_agent_model_without_project_raises
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	f := startFake()
	defer f.Close()
	ctx := context.Background()
	c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
		Backend: genai.BackendVertexAI, Location: "us-central1",
		HTTPClient: f.Client(), HTTPOptions: genai.HTTPOptions{BaseURL: f.URL},
	})
	if err != nil {
		t.Skipf("core needs a project: %v", err)
	}
	_, err = c.Runs.Create(ctx, evalsgo.FromEvaluationSet(res+"evaluationSets/789"), gcsDest, nil,
		evalsgo.WithInferenceConfig("coding-agent", harborConfig("gemini-model")),
		evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(harborExp))
	var e *evalsgo.Error
	if !errors.As(err, &e) || e.Field != `inferenceConfigs["coding-agent"].HarborRun.CodingAgent.Model` || !strings.Contains(err.Error(), "the client has no project") {
		t.Errorf("err = %v", err)
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("sent %d requests", n)
	}
}

// --- Harbor dataset data source (sync 39cecd9c2) ---------------------------------

const (
	harborDataset = "gs://bucket/datasets/swe-tasks"
	importOpPath  = "evaluationSets/333/operations/imp-1"
	importedSet   = res + "evaluationSets/333"
)

func createFromHarbor(ctx context.Context, c *evalsgo.Client, uri string, opts ...evalsgo.Option) (*evalsgo.EvaluationRun, error) {
	opts = append([]evalsgo.Option{
		evalsgo.WithInferenceConfig("coding-agent", harborConfig("gemini-model")),
		evalsgo.WithServiceAccount(harborSA), evalsgo.WithExperiment(harborExp),
	}, opts...)
	return c.Runs.Create(ctx, evalsgo.FromHarborDataset(uri), "gs://bucket/output", nil, opts...)
}

func requestBody(t *testing.T, f *fake, method, path string) map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range f.requests() {
		if r.Method == method && r.Path == path {
			out = append(out, r.Body)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d requests to %s %s, want 1", len(out), method, path)
	}
	return out[0]
}

func requestPaths(f *fake) []string {
	var out []string
	for _, r := range f.requests() {
		out = append(out, r.Method+" "+r.Path)
	}
	return out
}

func TestRunsCreateHarborDatasetImportsIntoSetNamedAfterFolder(t *testing.T) {
	// test_create_evaluation_run_imports_harbor_dataset_into_set_named_after_folder
	for _, uri := range []string{harborDataset, harborDataset + "/"} {
		ctx, f, c := setup(t)
		if _, err := createFromHarbor(ctx, c, uri); err != nil {
			t.Fatal(err)
		}
		wantBody(t, requestBody(t, f, "POST", "evaluationSets:import"), `{
			"evaluationSet":{"display_name":"swe-tasks"},
			"harborDataset":{"gcs_uri":"`+uri+`"}}`)
	}
}

func TestRunsCreateHarborDatasetEncryption(t *testing.T) {
	// test_create_evaluation_run_imports_harbor_dataset_with_encryption_spec
	ctx, f, c := setup(t)
	if _, err := createFromHarbor(ctx, c, harborDataset, evalsgo.WithEncryptionKey(kms)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, requestBody(t, f, "POST", "evaluationSets:import")["evaluationSet"].(map[string]any),
		`{"display_name":"swe-tasks","encryption_spec":{"kms_key_name":"`+kms+`"}}`)
	wantBody(t, requestBody(t, f, "POST", "evaluationRuns")["encryptionSpec"].(map[string]any),
		`{"kms_key_name":"`+kms+`"}`)
}

func TestRunsCreateHarborDatasetWaitsAndRunsOnImportedSet(t *testing.T) {
	// test_create_evaluation_run_waits_for_import_before_creating_run +
	// ..._runs_on_imported_evaluation_set
	ctx, f, c := setup(t)
	if _, err := createFromHarbor(ctx, c, harborDataset); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST evaluationSets:import", "GET " + importOpPath, "POST evaluationRuns"}
	if got := requestPaths(f); !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
	wantBody(t, requestBody(t, f, "POST", "evaluationRuns")["dataSource"].(map[string]any),
		`{"evaluation_set":"`+importedSet+`"}`)
}

func TestRunsCreateHarborDatasetPollsUntilDone(t *testing.T) {
	// test_create_evaluation_run_polls_import_until_done
	defer evalsgo.SetPollInterval(time.Millisecond)()
	ctx, f, c := setup(t)
	f.queue["GET "+importOpPath] = []string{`{"name":"` + res + importOpPath + `"}`}
	if _, err := createFromHarbor(ctx, c, harborDataset); err != nil {
		t.Fatal(err)
	}
	want := []string{"POST evaluationSets:import", "GET " + importOpPath, "GET " + importOpPath, "POST evaluationRuns"}
	if got := requestPaths(f); !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
}

func TestRunsCreateHarborDatasetImportFails(t *testing.T) {
	for name, tc := range map[string]struct{ op, want string }{
		// test_create_evaluation_run_does_not_create_run_if_import_fails
		"failed": {`{"name":"` + res + importOpPath + `","done":true,"error":{"code":3,"message":"dataset.toml was not found"}}`, "dataset.toml was not found"},
		// test_create_evaluation_run_raises_if_import_has_no_evaluation_set
		"no set": {`{"name":"` + res + importOpPath + `","done":true}`, "returned no evaluation set"},
	} {
		ctx, f, c := setup(t)
		f.override["GET "+importOpPath] = tc.op
		_, err := createFromHarbor(ctx, c, harborDataset)
		var e *evalsgo.Error
		if !errors.As(err, &e) || e.Field != "data" || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v", name, err)
		}
		for _, p := range requestPaths(f) {
			if p == "POST evaluationRuns" || p == "POST evaluationExperiments" {
				t.Errorf("%s: sent %s after a failed import", name, p)
			}
		}
	}
}

func TestRunsCreateHarborDatasetLogsFailedItems(t *testing.T) {
	// test_create_evaluation_run_logs_items_that_failed_to_import
	var buf strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	defer slog.SetDefault(old)
	ctx, f, c := setup(t)
	f.override["GET "+importOpPath] = `{"name":"` + res + importOpPath + `","done":true,
		"metadata":{"importedItemCount":"1","failedItemCount":"1","partialFailures":[{"code":3,"message":"task-2 has no task.toml"}]},
		"response":{"evaluationSet":"` + importedSet + `"}}`
	if _, err := createFromHarbor(ctx, c, harborDataset); err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); !strings.Contains(out, "level=WARN") || !strings.Contains(out, "failedItemCount=1") || !strings.Contains(out, "task-2 has no task.toml") {
		t.Errorf("log = %q", out)
	}
	wantBody(t, requestBody(t, f, "POST", "evaluationRuns")["dataSource"].(map[string]any),
		`{"evaluation_set":"`+importedSet+`"}`)
}

func TestRunsCreateHarborDatasetRejectsBeforeImport(t *testing.T) {
	ctx, f, c := setup(t)
	// test_create_evaluation_run_harbor_dataset_without_gcs_uri_raises
	if _, err := createFromHarbor(ctx, c, ""); err == nil || !strings.Contains(err.Error(), "gcs_uri must be set") {
		t.Errorf("empty uri: err = %v", err)
	}
	// test_create_evaluation_run_invalid_harbor_config_raises_before_import
	// (the no-project case is in TestRunsCreateHarborDatasetNoProject); the
	// Go-only service-account check also runs first (D72).
	if _, err := c.Runs.Create(ctx, evalsgo.FromHarborDataset(harborDataset), "gs://bucket/output", nil,
		evalsgo.WithInferenceConfig("coding-agent", harborConfig("gemini-model")), evalsgo.WithExperiment(harborExp)); err == nil {
		t.Error("missing service account: no error")
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("sent %d requests", n)
	}
	// test_create_evaluation_run_rejects_harbor_dataset_with_another_source
	// cannot be written: a DataSource holds one variant (D19).
}

func TestRunsCreateHarborDatasetNoProject(t *testing.T) {
	// test_create_evaluation_run_invalid_harbor_config_raises_before_import
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	f := startFake()
	defer f.Close()
	ctx := context.Background()
	c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
		Backend: genai.BackendVertexAI, Location: "us-central1",
		HTTPClient: f.Client(), HTTPOptions: genai.HTTPOptions{BaseURL: f.URL},
	})
	if err != nil {
		t.Skipf("core needs a project: %v", err)
	}
	_, err = createFromHarbor(ctx, c, harborDataset)
	if err == nil || !strings.Contains(err.Error(), "the client has no project") {
		t.Errorf("err = %v", err)
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("sent %d requests", n)
	}
}

func TestRunsCreateHarborDatasetDoesNotSendRawToImport(t *testing.T) {
	// test_create_evaluation_run_does_not_send_extra_body_to_import: the
	// run's WithRaw hooks (Go's per-call body extras, D44/D46) reach only
	// the run request.
	ctx, f, c := setup(t)
	if _, err := createFromHarbor(ctx, c, harborDataset, evalsgo.WithRaw(func(b map[string]any) {
		b["labels"] = map[string]any{"team": "evals"}
	})); err != nil {
		t.Fatal(err)
	}
	for _, r := range f.requests() {
		if _, ok := r.Body["labels"]; ok != (r.Path == "evaluationRuns") {
			t.Errorf("%s %s: labels sent = %v", r.Method, r.Path, ok)
		}
	}
}

func TestRunsCreateHarborDatasetImportTimeout(t *testing.T) {
	// _IMPORT_EVALUATION_SET_TIMEOUT_SECONDS: the wait is bounded.
	defer evalsgo.SetPollInterval(time.Millisecond)()
	defer evalsgo.SetHarborImportTimeout(20 * time.Millisecond)()
	ctx, f, c := setup(t)
	f.override["GET "+importOpPath] = `{"name":"` + res + importOpPath + `"}`
	_, err := createFromHarbor(ctx, c, harborDataset)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v", err)
	}
	for _, p := range requestPaths(f) {
		if p == "POST evaluationRuns" {
			t.Error("run created after timeout")
		}
	}
}

func TestRunsCreateHarborDatasetCreatesExperimentAfterImport(t *testing.T) {
	ctx, f, c := setup(t)
	_, err := c.Runs.Create(ctx, evalsgo.FromHarborDataset(harborDataset), "gs://bucket/output", nil,
		evalsgo.WithInferenceConfig("coding-agent", harborConfig("gemini-model")), evalsgo.WithServiceAccount(harborSA))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"POST evaluationSets:import", "GET " + importOpPath, "POST evaluationExperiments", "POST evaluationRuns"}
	if got := requestPaths(f); !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
}

// --- evaluate_instances -------------------------------------------------------------------

func TestScoreWire(t *testing.T) {
	ctx, f, c := setup(t)
	// The reference sends ":evaluateInstances" relative to the location, so
	// the core builds ".../locations/us-central1/:evaluateInstances".
	res1, err := c.Score(ctx, evalsgo.BLEU(evalsgo.BLEUSpec{}, evalsgo.Pair{Prediction: "A fast brown fox.", Reference: "The quick brown fox."}))
	if err != nil {
		t.Fatal(err)
	}
	wantReq(t, f.last(), "POST", ":evaluateInstances", "")
	wantBody(t, f.last().Body, `{"bleuInput":{"instances":[{"prediction":"A fast brown fox.","reference":"The quick brown fox."}],"metric_spec":{}}}`)
	if s, ok := res1.Scores(); !ok || len(s) != 1 || s[0] != 0.42 {
		t.Errorf("scores = %v %v", s, ok)
	}

	if _, err := c.Score(ctx, evalsgo.ROUGE(evalsgo.ROUGESpec{Type: "rougeL"}, evalsgo.Pair{Prediction: "p", Reference: "r"})); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"rougeInput":{"instances":[{"prediction":"p","reference":"r"}],"metric_spec":{"rouge_type":"rougeL"}}}`)

	inst := `{"baseline_response": "Short summary.", "candidate_response": "A longer summary."}`
	pr, err := c.Score(ctx, evalsgo.Pairwise("Which is better? {baseline_response} or {candidate_response}", inst), evalsgo.WithAutorater(evalsgo.AutoraterConfig{SamplingCount: 2}))
	if err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"pairwiseMetricInput":{"instance":{"json_instance":`+string(mustJSON(inst))+`},
		"metric_spec":{"metric_prompt_template":"Which is better? {baseline_response} or {candidate_response}"}},
		"autoraterConfig":{"sampling_count":2}}`)
	if ch, ok := pr.PairwiseChoice(); !ok || ch != "CANDIDATE" {
		t.Errorf("choice = %q", ch)
	}

	// Mirrors test_predefined_handler_sends_step_configs_and_cross_region_flag:
	// t_metrics output is sent raw, so metric_spec_parameters is null.
	m := evalsgo.Predefined("final_response_quality_v1", evalsgo.WithStepJudge("rubric_validation", evalsgo.AutoraterConfig{Model: "claude-sonnet-4-5"}))
	sr, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Prompt: "Hi", Response: "Hello!"}, m), evalsgo.WithCrossRegionModel())
	if err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metrics":[{"predefined_metric_spec":{"metric_spec_name":"final_response_quality_v1","metric_spec_parameters":null,
		"step_autorater_configs":{"rubric_validation":{"autorater_model":"claude-sonnet-4-5"}}}}],
		"instance":{"prompt":{"text":"Hi"},"response":{"text":"Hello!"}},"allowCrossRegionModel":true}`)
	if s, ok := sr.Score(); !ok || s != 1 {
		t.Errorf("score = %v %v", s, ok)
	}

	// Mirrors test_evaluation_with_interaction.
	ia := evalsgo.Instance{Interaction: &evalsgo.InteractionSource{
		Interaction: "projects/977012026409/locations/global/interactions/ChAz",
		GeminiAgent: "projects/977012026409/locations/global/agents/test-agent-eval"}}
	if _, err := c.Score(ctx, evalsgo.MetricInstance(ia, evalsgo.Predefined("multi_turn_task_success_v1"))); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metrics":[{"predefined_metric_spec":{"metric_spec_name":"multi_turn_task_success_v1","metric_spec_parameters":null}}],
		"instance":{"interactionsDataSource":{"interaction":"projects/977012026409/locations/global/interactions/ChAz",
		"gemini_agent_config":{"gemini_agent":"projects/977012026409/locations/global/agents/test-agent-eval"}}}}`)

	// LLM metric: t_metrics llm_based_metric_spec; Other -> otherData.map_instance.
	llm := evalsgo.LLM("Tone", "Rate the tone of {response}", evalsgo.WithJudgeModel("gemini-2.5-pro"), evalsgo.WithJudgeSamplingCount(4), evalsgo.WithRawOutput())
	if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "Hey!", Other: map[string]string{"audience": "kids"}}, llm)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metrics":[{"llm_based_metric_spec":{"metric_prompt_template":"Rate the tone of {response}",
		"custom_output_format_config":{"return_raw_output":true},"judge_autorater_config":{"autorater_model":"gemini-2.5-pro","sampling_count":4}}}],
		"instance":{"response":{"text":"Hey!"},"otherData":{"map_instance":{"audience":{"text":"kids"}}}}}`)

	// Registered metrics go through metricSources (metric source handler).
	if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, evalsgo.Registered("tone", res+"evaluationMetrics/42"))); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metricSources":[{"metric_resource_name":"`+res+`evaluationMetrics/42"}],"instance":{"response":{"text":"x"}}}`)

	n := len(f.requests())
	both := evalsgo.Instance{AgentData: map[string]any{"turns": []any{}}, Interaction: ia.Interaction}
	if _, err := c.Score(ctx, evalsgo.MetricInstance(both, evalsgo.Predefined(evalsgo.Safety))); err == nil {
		t.Error("agent data + interaction: want error")
	}
	second := evalsgo.WithRaw(func(b map[string]any) { b["metrics"] = append(b["metrics"].([]any), map[string]any{}) })
	if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, evalsgo.Predefined(evalsgo.Safety)), second); err == nil {
		t.Error("two metrics: want error")
	}
	if _, err := c.Score(ctx, evalsgo.ExactMatch()); err == nil {
		t.Error("no instances: want error")
	}
	if _, err := c.Score(ctx, evalsgo.Pointwise("t", "{not json")); err == nil {
		t.Error("invalid json instance: want error")
	}
	if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{}, evalsgo.RunMetric("x", nil))); err == nil {
		t.Error("RunMetric in Score: want error")
	}
	if len(f.requests()) != n {
		t.Error("invalid Score calls sent requests")
	}
}

// Mirrors test_custom_code_execution_metric_sends_custom_fields,
// test_registered_metric_sends_custom_fields and
// test_build_evaluation_instance_sends_custom_fields_without_template
// (0e4099733): custom instance fields reach every metric kind, even when
// no prompt template references them.
func TestScoreSendsOtherForEveryMetricKind(t *testing.T) {
	ctx, f, c := setup(t)
	metrics := map[string]evalsgo.Metric{
		"code":       evalsgo.CodeExecution("code_metric", "def evaluate(instance):\n  return 1.0"),
		"registered": evalsgo.Registered("registered_metric", "projects/p/locations/l/evaluationMetrics/m"),
		"llm":        evalsgo.LLM("fluency", "Rate fluency: {response}"),
		"predefined": evalsgo.Predefined(evalsgo.Safety),
	}
	for name, m := range metrics {
		in := evalsgo.Instance{Prompt: "p", Response: "r", Other: map[string]string{"golden_schema": "CREATE TABLE t"}}
		if _, err := c.Score(ctx, evalsgo.MetricInstance(in, m)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		inst, _ := f.last().Body["instance"].(map[string]any)
		wantBody(t, inst, `{"prompt":{"text":"p"},"response":{"text":"r"},
			"otherData":{"map_instance":{"golden_schema":{"text":"CREATE TABLE t"}}}}`)
	}
}

// Mirrors test_registered_metric_sends_interactions_data_source (8f44f6d65):
// a registered metric scores an instance that carries only an interaction
// link (no response), sent as interactionsDataSource without agent data.
func TestScoreRegisteredMetricSendsInteraction(t *testing.T) {
	ctx, f, c := setup(t)
	m := evalsgo.Registered("registered_metric", "projects/p/locations/l/evaluationMetrics/m")
	in := evalsgo.Instance{Prompt: "p", Interaction: &evalsgo.InteractionSource{Interaction: "projects/p/locations/l/interactions/i"}}
	if _, err := c.Score(ctx, evalsgo.MetricInstance(in, m)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metricSources":[{"metric_resource_name":"projects/p/locations/l/evaluationMetrics/m"}],
		"instance":{"prompt":{"text":"p"},"interactionsDataSource":{"interaction":"projects/p/locations/l/interactions/i"}}}`)
}

// Mirrors test_llm_metric_accepts_interaction_only_case and
// test_handler_accepts_interaction_only_case (fabbfb2b9): an LLM metric
// scores an instance with only an interaction (no response, no agent data).
func TestScoreLLMMetricInteractionOnly(t *testing.T) {
	ctx, f, c := setup(t)
	m := evalsgo.LLM("trace_check", "Grade: {agent_data}")
	in := evalsgo.Instance{Interaction: &evalsgo.InteractionSource{Interaction: "projects/p/locations/global/interactions/i"}}
	if _, err := c.Score(ctx, evalsgo.MetricInstance(in, m)); err != nil {
		t.Fatal(err)
	}
	wantBody(t, f.last().Body, `{"metrics":[{"llm_based_metric_spec":{"metric_prompt_template":"Grade: {agent_data}"}}],
		"instance":{"interactionsDataSource":{"interaction":"projects/p/locations/global/interactions/i"}}}`)
}

// Mirrors test_llm_metric_rejects_empty_interactions_data_source
// (fabbfb2b9): an interaction source without an interaction name does not
// count, and nothing is sent.
func TestScoreLLMMetricEmptyInteractionRejected(t *testing.T) {
	ctx, f, c := setup(t)
	m := evalsgo.LLM("trace_check", "Grade: {agent_data}")
	in := evalsgo.Instance{Interaction: &evalsgo.InteractionSource{}}
	n := len(f.requests())
	_, err := c.Score(ctx, evalsgo.MetricInstance(in, m))
	var e *evalsgo.Error
	if !errors.As(err, &e) || e.Field != "instance.interactions_data_source.interaction" {
		t.Fatalf("err = %v, want validation error on the interaction field", err)
	}
	if got := len(f.requests()); got != n {
		t.Errorf("requests sent = %d, want %d", got, n)
	}
}

// Mirrors test_compute_metrics_runs_interaction_only_case and
// test_resolves_interaction_without_agent_skips_agent_fetch (95787e62a): an
// interaction with no agent is scored in a single request that names no
// agent; neither the interaction nor a placeholder agent is fetched.
func TestScoreInteractionWithoutAgentSendsOneRequest(t *testing.T) {
	ctx, f, c := setup(t)
	m := evalsgo.Registered("registered_metric", "projects/p/locations/l/evaluationMetrics/m")
	in := evalsgo.Instance{Interaction: &evalsgo.InteractionSource{Interaction: "projects/p/locations/l/interactions/i"}}
	n := len(f.requests())
	if _, err := c.Score(ctx, evalsgo.MetricInstance(in, m)); err != nil {
		t.Fatal(err)
	}
	if got := len(f.requests()) - n; got != 1 {
		t.Errorf("requests sent = %d, want 1", got)
	}
	wantBody(t, f.last().Body, `{"metricSources":[{"metric_resource_name":"projects/p/locations/l/evaluationMetrics/m"}],
		"instance":{"interactionsDataSource":{"interaction":"projects/p/locations/l/interactions/i"}}}`)
}

func mustJSON(s string) []byte { b, _ := json.Marshal(s); return b }

// --- catalog, metric validation, errors ---------------------------------------------------

// Mirrors TestPrebuiltMetricLoaderVersionPinning,
// TestPrebuiltMetricLatestVersion and _get_api_metric_spec_name (dc2ec5ef8:
// every unversioned name resolves to its latest spec).
func TestPredefinedResolution(t *testing.T) {
	cases := []struct {
		m    evalsgo.Metric
		want string
	}{
		// test_predefined_property_accepts_explicit_version
		{evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithVersion("v1")), "general_quality_v1"},
		{evalsgo.Predefined(evalsgo.Safety, evalsgo.WithVersion("v1")), "safety_v1"},
		{evalsgo.Predefined(evalsgo.ToolUseQuality, evalsgo.WithVersion("v1")), "tool_use_quality_v1"},
		{evalsgo.Predefined(evalsgo.FinalResponseMatch, evalsgo.WithVersion("v2")), "final_response_match_v2"},
		{evalsgo.Predefined(evalsgo.GeckoText2Image, evalsgo.WithVersion("v2")), "gecko_text2image_v2"},
		// test_earlier_version_can_be_pinned
		{evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithVersion("v2")), "general_quality_v2"},
		{evalsgo.Predefined(evalsgo.Safety, evalsgo.WithVersion("v3")), "safety_v3"},
		{evalsgo.Predefined(evalsgo.FinalResponseMatch, evalsgo.WithVersion("v3")), "final_response_match_v3"},
		{evalsgo.Predefined(evalsgo.MultiTurnTaskSuccess, evalsgo.WithVersion("v1")), "multi_turn_task_success_v1"},
		// test_final_response_quality_explicit_v1
		{evalsgo.Predefined(evalsgo.FinalResponseQuality, evalsgo.WithVersion("v1")), "final_response_quality_v1"},
		// case-insensitive names and versions, full spec names
		{evalsgo.Predefined("GENERAL_QUALITY", evalsgo.WithVersion("V2")), "general_quality_v2"},
		{evalsgo.Predefined("general_quality_v2"), "general_quality_v2"},
		{evalsgo.Predefined("multi_turn_task_success_v1"), "multi_turn_task_success_v1"},
		// test_string_metric_name_resolves_to_latest
		{evalsgo.Predefined("general_quality"), "general_quality_v3"},
		{evalsgo.Predefined("GENERAL_QUALITY"), "general_quality_v3"},
	}
	for _, tc := range cases {
		if got, ok := tc.m.SpecName(); !ok || got != tc.want {
			t.Errorf("%s: SpecName() = %q, %v; want %q", tc.m.Name(), got, ok, tc.want)
		}
	}
	for _, bad := range []evalsgo.Metric{
		evalsgo.Predefined("coherence"), evalsgo.Predefined("fluency"),
		evalsgo.Predefined(evalsgo.Safety, evalsgo.WithVersion("v2")),
		evalsgo.Predefined(evalsgo.GeneralQuality, evalsgo.WithVersion("v4")),
	} {
		if s, ok := bad.SpecName(); ok {
			t.Errorf("%s: SpecName() = %q, want not ok", bad.Name(), s)
		}
	}
	if _, ok := evalsgo.LLM("x", "y").SpecName(); ok {
		t.Error("LLM metric has no spec name")
	}
}

// Mirrors TestPrebuiltMetricLatestVersion.test_unversioned_metric_resolves_to_latest
// and test_rubric_metric_property_resolves_to_latest: every catalog constant
// without a version resolves to its latest spec, and that spec is itself a
// supported predefined metric (accepted as a full spec name).
func TestPredefinedLatestVersion(t *testing.T) {
	want := map[string]string{
		evalsgo.GeneralQuality:             "general_quality_v3",
		evalsgo.InstructionFollowing:       "instruction_following_v3",
		evalsgo.TextQuality:                "text_quality_v3",
		evalsgo.Grounding:                  "grounding_v3",
		evalsgo.Hallucination:              "hallucination_v3",
		evalsgo.Safety:                     "safety_v4",
		evalsgo.MultiTurnGeneralQuality:    "multi_turn_general_quality_v3",
		evalsgo.MultiTurnTextQuality:       "multi_turn_text_quality_v3",
		evalsgo.MultiTurnTaskSuccess:       "multi_turn_task_success_v2",
		evalsgo.MultiTurnToolUseQuality:    "multi_turn_tool_use_quality_v2",
		evalsgo.MultiTurnTrajectoryQuality: "multi_turn_trajectory_quality_v3",
		evalsgo.ToolUseQuality:             "tool_use_quality_v3",
		evalsgo.FinalResponseQuality:       "final_response_quality_v3",
		evalsgo.FinalResponseMatch:         "final_response_match_v4",
		evalsgo.FinalResponseReferenceFree: "final_response_reference_free_v3",
		evalsgo.GeckoText2Image:            "gecko_text2image_v3",
		evalsgo.GeckoText2Video:            "gecko_text2video_v3",
	}
	for name, spec := range want {
		if got, ok := evalsgo.Predefined(name).SpecName(); !ok || got != spec {
			t.Errorf("%s: SpecName() = %q, %v; want %q", name, got, ok, spec)
		}
		if got, ok := evalsgo.Predefined(spec).SpecName(); !ok || got != spec {
			t.Errorf("%s is not a supported spec name: got %q, %v", spec, got, ok)
		}
	}
}

// Mirrors test_final_response_quality_defaults_to_latest / _explicit_v1 /
// _cache_isolation and the TestJudgeModelStepConfigs assertion: the default
// and the pinned metric resolve independently, in either order, and the
// default is what goes on the wire.
func TestFinalResponseQualityDefault(t *testing.T) {
	for i := 0; i < 2; i++ {
		latest, _ := evalsgo.Predefined(evalsgo.FinalResponseQuality).SpecName()
		v1, _ := evalsgo.Predefined(evalsgo.FinalResponseQuality, evalsgo.WithVersion("v1")).SpecName()
		if latest != "final_response_quality_v3" || v1 != "final_response_quality_v1" {
			t.Errorf("round %d: default = %q, v1 = %q", i, latest, v1)
		}
	}
	ctx, f, c := setup(t)
	m := evalsgo.Predefined(evalsgo.FinalResponseQuality, evalsgo.WithSpecParameters(map[string]any{"guidelines": "Be concise."}))
	if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Prompt: "Hi", Response: "Hello!"}, m)); err != nil {
		t.Fatal(err)
	}
	spec := f.last().Body["metrics"].([]any)[0].(map[string]any)["predefined_metric_spec"].(map[string]any)
	if spec["metric_spec_name"] != "final_response_quality_v3" {
		t.Errorf("metric_spec_name = %v", spec["metric_spec_name"])
	}
}

// Mirrors TestValidateManagedAgentMetrics.test_final_response_quality_v2_passes
// and test_resolved_default_metric_passes (dc2ec5ef8: the latest Safety,
// FinalResponseQuality and MultiTurnTaskSuccess specs are supported for
// Gemini Agents, as are the earlier pinned ones).
func TestManagedAgentDefaultMetrics(t *testing.T) {
	ctx, f, c := setup(t)
	agent := "projects/p/locations/global/agents/a"
	for _, tc := range []struct {
		m    evalsgo.Metric
		want string
	}{
		{evalsgo.Predefined(evalsgo.Safety), "safety_v4"},
		{evalsgo.Predefined(evalsgo.FinalResponseQuality), "final_response_quality_v3"},
		{evalsgo.Predefined(evalsgo.MultiTurnTaskSuccess), "multi_turn_task_success_v2"},
		{evalsgo.Predefined(evalsgo.Safety, evalsgo.WithVersion("v1")), "safety_v1"},
		{evalsgo.Predefined("final_response_quality_v2"), "final_response_quality_v2"},
		{evalsgo.RunMetric("final_response_quality_v2", map[string]any{"predefined_metric_spec": map[string]any{"metric_spec_name": "final_response_quality_v2"}}), "final_response_quality_v2"},
	} {
		if _, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), gcsDest, []evalsgo.Metric{tc.m},
			evalsgo.WithAgent(agent), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1")); err != nil {
			t.Errorf("%s: %v", tc.m.Name(), err)
			continue
		}
		got := f.last().Body["evaluationConfig"].(map[string]any)["metrics"].([]any)[0].(map[string]any)["metric"]
		if got != tc.want {
			t.Errorf("%s: metric = %v, want %s", tc.m.Name(), got, tc.want)
		}
	}
	// Specs outside the managed-agent set are still rejected before sending.
	n := len(f.requests())
	if _, err := c.Runs.Create(ctx, evalsgo.FromBigQuery("bq://p.d.t", evalsgo.BigQueryColumns{Prompt: "request"}), gcsDest,
		[]evalsgo.Metric{evalsgo.Predefined(evalsgo.GeneralQuality)},
		evalsgo.WithAgent(agent), evalsgo.WithExperiment(res+"evaluationExperiments/exp-1")); err == nil {
		t.Error("general_quality_v3 accepted for a Gemini Agent")
	}
	if len(f.requests()) != n {
		t.Error("rejected managed-agent metric sent requests")
	}
}

// Sync a023d7343: the reference rewired its metric name validator without
// changing the rule: a name is lower-cased and cannot be empty. Mirrors
// test_metric_name_validation_lowercase and
// test_metric_subclass_name_validation for each constructor that lower-cases.
func TestMetricNameValidation(t *testing.T) {
	ctx, f, c := setup(t)
	for kind, build := range map[string]func(name string) evalsgo.Metric{
		"LLM": func(n string) evalsgo.Metric { return evalsgo.LLM(n, "Evaluate {response}") },
		"CodeExecution": func(n string) evalsgo.Metric {
			return evalsgo.CodeExecution(n, "def evaluate(instance):\n  return 1.0")
		},
		"Registered": func(n string) evalsgo.Metric { return evalsgo.Registered(n, res+"evaluationMetrics/42") },
	} {
		for in, want := range map[string]string{"MixedCaseMetric": "mixedcasemetric", "already_lower": "already_lower"} {
			if got := build(in).Name(); got != want {
				t.Errorf("%s(%q).Name() = %q, want %q", kind, in, got, want)
			}
		}
		_, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, build("")))
		if err == nil || !strings.Contains(err.Error(), "metric name cannot be empty") {
			t.Errorf("%s with an empty name: err = %v, want metric name cannot be empty", kind, err)
		}
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("empty metric names sent %d requests", n)
	}
}

func TestMetricValidation(t *testing.T) {
	ctx, f, c := setup(t)
	bad := map[string]evalsgo.Metric{
		"zero":           {},
		"blank template": evalsgo.LLM("x", "  "),
		"sampling 0":     evalsgo.LLM("x", "t", evalsgo.WithJudgeSamplingCount(0)),
		"sampling 33":    evalsgo.LLM("x", "t", evalsgo.WithJudgeSamplingCount(33)),
		"no def":         evalsgo.CodeExecution("x", "return 1"),
		"bad resource":   evalsgo.Registered("x", "evaluationMetrics/1"),
		"wrong option":   evalsgo.LLM("x", "t", evalsgo.WithVersion("v2")),
		"bad step":       evalsgo.Predefined(evalsgo.Safety, evalsgo.WithStepJudge("judge", evalsgo.AutoraterConfig{})),
	}
	for name, m := range bad {
		if _, err := c.Score(ctx, evalsgo.MetricInstance(evalsgo.Instance{Response: "x"}, m)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if n := len(f.requests()); n != 0 {
		t.Errorf("invalid metrics sent %d requests", n)
	}
}

func TestErrorsWrapTransport(t *testing.T) {
	ctx, f, c := setup(t)
	f.override["GET evaluationMetrics/404"] = "!"
	_, err := c.Metrics.Get(ctx, res+"evaluationMetrics/404")
	var apiErr genai.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 404 {
		t.Fatalf("errors.As(genai.APIError) failed: %v", err)
	}
	var e *evalsgo.Error
	if !errors.As(err, &e) || e.Op != "Metrics.Get" {
		t.Fatalf("errors.As(*evalsgo.Error) failed: %v", err)
	}
	_, err = c.Sets.Get(ctx, "")
	if !errors.As(err, &e) || e.Field != "name" {
		t.Fatalf("validation error = %#v", err)
	}
}

func TestPageAll(t *testing.T) {
	ctx, f, c := setup(t)
	f.override["GET evaluationSets"] = `{"evaluationSets":[{"name":"a"}],"nextPageToken":"t2"}`
	page, err := c.Sets.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.override["GET evaluationSets"] = `{"evaluationSets":[{"name":"b"},{"name":"c"}]}`
	var names []string
	for s, err := range page.All(ctx) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, s.Name)
	}
	if strings.Join(names, ",") != "a,b,c" {
		t.Errorf("names = %v", names)
	}
	if _, err := (&evalsgo.Page[evalsgo.EvaluationSet]{}).Next(ctx); err != evalsgo.ErrPageDone {
		t.Errorf("Next on last page = %v", err)
	}
}

// TestScoreRetriesOverloaded pins that HTTP 529 (Overloaded) is retried, as
// upstream b552013dc added it to the reference's retryable codes (oracle:
// test_call_with_retry_retries_on_server_error[503|529]). Retries are core's
// job (R15): with client-level RetryOptions the core retries 503 and 529 and
// the call succeeds; without them the error reaches the caller unretried and
// still unwraps to genai.APIError.
func TestScoreRetriesOverloaded(t *testing.T) {
	for _, code := range []int{503, 529} {
		for _, retry := range []bool{true, false} {
			var calls int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				if calls == 1 {
					w.WriteHeader(code)
					fmt.Fprintf(w, `{"error":{"code":%d,"message":"unavailable"}}`, code)
					return
				}
				fmt.Fprint(w, `{"bleuResults":{"bleuMetricValues":[{"score":0.42}]}}`)
			}))
			opts := genai.HTTPOptions{BaseURL: srv.URL}
			if retry {
				zero := 0.0
				opts.RetryOptions = &genai.HTTPRetryOptions{InitialDelay: &zero, Jitter: &zero}
			}
			ctx := context.Background()
			c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
				Project: "my-project", Location: "us-central1",
				HTTPClient: srv.Client(), HTTPOptions: opts,
			})
			if err != nil {
				t.Fatal(err)
			}
			res, err := c.Score(ctx, evalsgo.BLEU(evalsgo.BLEUSpec{}, evalsgo.Pair{Prediction: "p", Reference: "r"}))
			srv.Close()
			if retry {
				if err != nil || calls != 2 {
					t.Errorf("code %d with retries: err=%v calls=%d, want success after 2 calls", code, err, calls)
				} else if s, ok := res.Scores(); !ok || len(s) != 1 || s[0] != 0.42 {
					t.Errorf("code %d: scores = %v %v", code, s, ok)
				}
				continue
			}
			var apiErr genai.APIError
			if !errors.As(err, &apiErr) || apiErr.Code != code || calls != 1 {
				t.Errorf("code %d without retries: err=%v calls=%d, want APIError %d after 1 call", code, err, calls, code)
			}
		}
	}
}
