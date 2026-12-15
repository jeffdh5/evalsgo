package evalsgo_test

// fake_test.go: a local stand-in for the Vertex AI evaluation service (and
// the Cloud Storage JSON API) so every example and test actually runs.
// Canned responses only; every request is recorded for wire assertions.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/jeffdh5/evalsgo"

	"google.golang.org/genai"
)

const (
	prefix = "/v1beta1/projects/my-project/locations/us-central1/"
	res    = "projects/my-project/locations/us-central1/"
)

type recorded struct {
	Method string
	Path   string // escaped path, without the API version / project prefix
	Query  string
	Body   map[string]any
}

type fake struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []recorded
	// override lets a test replace the canned response for "METHOD path".
	override map[string]string
	// queue holds one-shot responses for "METHOD path", used in order
	// before override and the canned response.
	queue map[string][]string
}

func (f *fake) requests() []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recorded(nil), f.reqs...)
}

func (f *fake) last() recorded {
	r := f.requests()
	if len(r) == 0 {
		return recorded{}
	}
	return r[len(r)-1]
}

func startFake() *fake {
	f := &fake{override: map[string]string{}, queue: map[string][]string{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		if len(b) > 0 {
			_ = json.Unmarshal(b, &body)
		}
		p := r.URL.EscapedPath()
		p = strings.TrimPrefix(p, prefix)
		p = strings.TrimPrefix(p, "/v1beta1/")
		f.mu.Lock()
		f.reqs = append(f.reqs, recorded{Method: r.Method, Path: p, Query: r.URL.RawQuery, Body: body})
		key := r.Method + " " + p
		override, hasOverride := f.override[key]
		if q := f.queue[key]; len(q) > 0 {
			override, hasOverride = q[0], true
			f.queue[key] = q[1:]
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if hasOverride {
			if strings.HasPrefix(override, "!") {
				w.WriteHeader(404)
				fmt.Fprint(w, `{"error":{"code":404,"message":"not found","status":"NOT_FOUND"}}`)
				return
			}
			fmt.Fprint(w, override)
			return
		}
		fmt.Fprint(w, canned(r.Method, p, body))
	}))
	return f
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func canned(method, p string, body map[string]any) string {
	j := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	switch {
	// Cloud Storage payloads.
	case strings.HasPrefix(p, "/storage/v1/b/eval-bucket/o/") && strings.Contains(p, "request"):
		return `{"prompt":{"text":"What is the capital of France?","prompt_template_data":{"values":{"prompt":{"parts":[{"text":"What is the capital of France?"}]}}}},"candidate_responses":[{"candidate":"gemini-2.5-flash","text":"Paris."}]}`
	case strings.HasPrefix(p, "/storage/v1/b/eval-bucket/o/") && strings.Contains(p, "result"):
		return `{"evaluationRequest":"` + res + `evaluationItems/1","evaluationRun":"` + res + `evaluationRuns/9","candidateResults":[{"candidate":"gemini-2.5-flash","metric":"general_quality_v1","score":0.75,"rubricVerdicts":[{"evaluatedRubric":{"rubricId":"r1","type":"LANGUAGE","importance":"HIGH","content":{"property":{"description":"The response is in English."}}},"verdict":true,"reasoning":"It is English."}]}]}`

	case method == "GET" && strings.HasSuffix(p, "operations/imp-1"):
		return `{"name":"` + res + `evaluationSets/333/operations/imp-1","done":true,"response":{"@type":"type.googleapis.com/google.cloud.aiplatform.v1beta1.ImportEvaluationSetResponse","evaluationSet":"` + res + `evaluationSets/333"}}`
	case method == "POST" && p == "evaluationSets":
		return j(map[string]any{"name": res + "evaluationSets/111", "displayName": body["displayName"], "evaluationItems": body["evaluationItems"],
			"createTime": "2026-12-14T10:00:00.123456Z", "encryptionSpec": map[string]any{"kmsKeyName": "projects/my-project/locations/us-central1/keyRings/kr/cryptoKeys/k"}})
	case method == "GET" && strings.HasPrefix(p, "evaluationSets/"):
		return j(map[string]any{"name": res + p, "displayName": "golden set", "evaluationItems": []string{res + "evaluationItems/1", res + "evaluationItems/2"}})
	case method == "GET" && p == "evaluationSets":
		return `{"evaluationSets":[{"name":"` + res + `evaluationSets/111","displayName":"a"},{"name":"` + res + `evaluationSets/222","displayName":"b"}],"nextPageToken":"page2"}`
	case method == "DELETE" && strings.HasPrefix(p, "evaluationSets/"):
		return `{"name":"` + res + `operations/del-1","done":true}`
	case method == "POST" && p == "evaluationSets:import":
		return `{"name":"` + res + `evaluationSets/333/operations/imp-1","done":false}`

	case method == "POST" && p == "evaluationItems":
		return j(map[string]any{"name": res + "evaluationItems/1", "displayName": body["displayName"], "evaluationItemType": body["evaluationItemType"], "gcsUri": body["gcsUri"]})
	case method == "GET" && p == "evaluationItems/1":
		return `{"name":"` + res + `evaluationItems/1","displayName":"req 1","evaluationItemType":"REQUEST","gcsUri":"gs://eval-bucket/items/request_1.json","createTime":"2025-09-08T20:55:46.338353Z"}`
	case method == "GET" && p == "evaluationItems/2":
		return `{"name":"` + res + `evaluationItems/2","displayName":"res 2","evaluationItemType":"RESULT","gcsUri":"gs://eval-bucket/items/result_2.json"}`

	case method == "POST" && p == "evaluationExperiments":
		return j(map[string]any{"name": res + "evaluationExperiments/exp-1", "displayName": body["displayName"], "labels": body["labels"], "mergeStrategy": body["mergeStrategy"]})
	case method == "GET" && p == "evaluationExperiments":
		return `{"evaluationExperiments":[{"name":"` + res + `evaluationExperiments/exp-1","displayName":"baseline"}]}`
	case method == "GET" && strings.HasPrefix(p, "evaluationExperiments/"):
		return `{"name":"` + res + p + `","displayName":"baseline","evaluationRuns":["` + res + `evaluationRuns/9"],"mergeStrategy":"SEQUENTIAL_HISTORY"}`
	case method == "PATCH" && strings.HasPrefix(p, "evaluationExperiments/"):
		return j(map[string]any{"name": res + p, "displayName": body["displayName"]})
	case method == "DELETE" && strings.HasPrefix(p, "evaluationExperiments/"):
		return `{"name":"` + res + `operations/del-exp","done":true}`

	case method == "POST" && p == "evaluationMetrics":
		return j(map[string]any{"name": res + "evaluationMetrics/42", "displayName": body["displayName"], "description": body["description"], "metric": map[string]any{"llmBasedMetricSpec": map[string]any{"metricPromptTemplate": "Rate {response}"}}})
	case method == "GET" && p == "evaluationMetrics":
		return `{"evaluationMetrics":[{"name":"` + res + `evaluationMetrics/42","displayName":"tone-check-v1"}]}`
	case method == "GET" && strings.HasPrefix(p, "evaluationMetrics/"):
		return `{"name":"` + res + p + `","displayName":"tone-check-v1","description":"Checks tone"}`
	case method == "DELETE" && strings.HasPrefix(p, "evaluationMetrics/"):
		return `{"name":"` + res + `operations/del-metric","done":true}`

	case method == "POST" && p == "evaluationRuns":
		return j(map[string]any{"name": res + "evaluationRuns/9", "displayName": body["displayName"], "state": "PENDING",
			"dataSource":       map[string]any{"evaluationSet": res + "evaluationSets/111"},
			"inferenceConfigs": body["inferenceConfigs"], "labels": body["labels"]})
	case method == "GET" && strings.HasPrefix(p, "evaluationRuns/"):
		return `{"name":"` + res + p + `","displayName":"nightly","state":"SUCCEEDED","dataSource":{"bigqueryRequestSet":{"uri":"bq://my-project.evals.requests","promptColumn":"request"}},"evaluationResults":{"evaluationSet":"` + res + `evaluationSets/555","summaryMetrics":{"metrics":{"general_quality_v1/mean":0.8}}},"inferenceConfigs":{"candidate-1":{"model":"` + res + `publishers/google/models/gemini-2.5-flash","promptTemplate":{"promptTemplate":"{prompt}"}}}}`

	case method == "POST" && strings.HasSuffix(p, ":evaluateInstances"):
		switch {
		case body["bleuInput"] != nil:
			return `{"bleuResults":{"bleuMetricValues":[{"score":0.42}]}}`
		case body["exactMatchInput"] != nil:
			return `{"exactMatchResults":{"exactMatchMetricValues":[{"score":1},{"score":0}]}}`
		case body["pointwiseMetricInput"] != nil:
			return `{"pointwiseMetricResult":{"score":4,"explanation":"Correct and concise."}}`
		case body["pairwiseMetricInput"] != nil:
			return `{"pairwiseMetricResult":{"pairwiseChoice":"CANDIDATE","explanation":"More detailed."}}`
		}
		return `{"metricResults":[{"score":1,"explanation":"Meets the rubric."}]}`
	}
	log.Printf("fake: unhandled %s %s", method, p)
	return `{}`
}

// newClient points an evalsgo client (and its Cloud Storage reader) at the
// fake. HTTPClient is set so no Application Default Credentials are needed.
func newClient(ctx context.Context, f *fake) *evalsgo.Client {
	c, err := evalsgo.NewClient(ctx, &genai.ClientConfig{
		Backend:     genai.BackendVertexAI,
		Project:     "my-project",
		Location:    "us-central1",
		HTTPClient:  f.Client(),
		HTTPOptions: genai.HTTPOptions{BaseURL: f.URL},
	}, evalsgo.WithStorageBaseURL(f.URL+"/"))
	if err != nil {
		log.Fatal(err)
	}
	return c
}
