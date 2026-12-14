// Package evalsgo is an unofficial, EXPERIMENTAL Go port of slice 1 of the
// Python Agent Platform SDK evals module (python-aiplatform, client.evals).
//
// It covers the evaluation management API: evaluation sets, items, runs,
// experiments and registered metrics, plus server-side instance scoring
// (evaluateInstances) and the predefined metric catalog. Client-side
// evaluate(), run_inference(), batch_evaluate(), rubric generation,
// conversation scenarios, loss clusters and all pandas/notebook display
// features are not part of this package.
//
// Transport, auth and retries come from google.golang.org/genai: the client
// is built with genai.NewInternalAPIClient and every call goes through
// genai.SendRequest. Errors are always *Error; transport errors stay in the
// chain, so errors.As(err, &genai.APIError{}) keeps working.
//
// The reference is the Python SDK at the commit recorded in UPSTREAM.md. The
// wire format (paths, HTTP methods, body keys, including the reference's
// mix of camelCase and snake_case keys) follows its request converters. See
// DECISIONS.md for every judgment call made in the port.
//
// Because the underlying API surface is v1beta1 and this is a community
// port, the Go compatibility promise does not apply yet.
package evalsgo
