package main

// fake.go: a tiny stand-in for the Agent Platform evaluation service so the
// quickstart runs offline. Canned responses only. The run is PENDING on
// create and flips to SUCCEEDED on the second Get.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
)

func startFake() *httptest.Server {
	const res = "projects/my-project/locations/us-central1/"
	var gets atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == "POST" && strings.HasSuffix(p, ":evaluateInstances"):
			fmt.Fprint(w, `{"metricResults":[{"score":5,"explanation":"Paris is the capital of France."}]}`)
		case r.Method == "POST" && strings.HasSuffix(p, "/evaluationExperiments"):
			// Runs.Create files each run under an experiment, same as the Python SDK.
			fmt.Fprint(w, `{"name":"`+res+`evaluationExperiments/exp-1","displayName":"nightly"}`)
		case r.Method == "POST" && strings.HasSuffix(p, "/evaluationRuns"):
			fmt.Fprint(w, `{"name":"`+res+`evaluationRuns/9","displayName":"nightly","state":"PENDING"}`)
		case r.Method == "GET" && strings.Contains(p, "/evaluationRuns/"):
			state := "RUNNING"
			if gets.Add(1) >= 2 {
				state = "SUCCEEDED"
			}
			fmt.Fprintf(w, `{"name":"`+res+`evaluationRuns/9","displayName":"nightly","state":%q,"evaluationResults":{"evaluationSet":"`+res+`evaluationSets/555"}}`, state)
		default:
			w.WriteHeader(404)
			fmt.Fprintf(w, `{"error":{"code":404,"message":"fake: no route for %s %s","status":"NOT_FOUND"}}`, r.Method, p)
		}
	}))
}
