// Quickstart: evaluate a model on GCP from Go with evalsgo.
//
//	go run ./demo/04-quickstart          # offline, against a local fake
//	go run ./demo/04-quickstart -live    # real Agent Platform (needs gcloud auth + a project)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/jeffdh5/evalsgo"

	"google.golang.org/genai"
)

func main() {
	live := flag.Bool("live", false, "call the real service instead of the local fake")
	project := flag.String("project", "my-project", "GCP project (with -live)")
	flag.Parse()
	ctx := context.Background()

	// 1. One client, same config as the Gen AI SDK. Uses your gcloud credentials.
	cfg := &genai.ClientConfig{
		Backend:  genai.BackendVertexAI,
		Project:  *project,
		Location: "us-central1",
	}
	poll := 30 * time.Second
	if !*live {
		f := startFake()
		defer f.Close()
		cfg.HTTPClient, cfg.HTTPOptions = f.Client(), genai.HTTPOptions{BaseURL: f.URL}
		poll = 300 * time.Millisecond
	}
	c, err := evalsgo.NewClient(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Define the judge once. The same value scores live traffic (step 3)
	//    and whole eval sets (step 4), so online and offline scores can't drift.
	correct := evalsgo.LLM("correctness", "Does {response} correctly answer {prompt}? Score 1-5.")

	// 3. Online: score one request/response, e.g. a sampled request in your service.
	res, err := c.Score(ctx, evalsgo.MetricInstance(
		evalsgo.Instance{Prompt: "What is the capital of France?", Response: "Paris"},
		correct,
	))
	if err != nil {
		log.Fatal(err)
	}
	score, _ := res.Score()
	why, _ := res.Explanation()
	fmt.Printf("online score=%v (%s)\n", score, why)

	// 4. Offline: run a model over a whole evaluation set with the same judge.
	run, err := c.Runs.Create(ctx,
		evalsgo.FromEvaluationSet("my-eval-set"),
		"gs://my-bucket/eval-output",
		[]evalsgo.Metric{
			evalsgo.Predefined(evalsgo.GeneralQuality),
			correct,
		},
		evalsgo.WithDisplayName("nightly"),
		evalsgo.WithInferenceConfig("flash", evalsgo.InferenceConfig{Model: "gemini-3.8-flash"}),
	)
	if err != nil {
		var apiErr genai.APIError // same error type as the rest of the Gen AI SDK
		if errors.As(err, &apiErr) {
			log.Fatalf("API error %d: %s", apiErr.Code, apiErr.Message)
		}
		log.Fatal(err) // includes checks caught before sending
	}
	fmt.Println("run created:", run.Name, "state:", run.State)

	// 5. Wait for it, then look at the results.
	//    (no Runs.Wait yet: one of the review findings, see ledger/README.md)
	for !run.Done() {
		time.Sleep(poll)
		if run, err = c.Runs.Get(ctx, run.Name); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("run finished:", run.State, "results in", run.Results.EvaluationSet)
}
