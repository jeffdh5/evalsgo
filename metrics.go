package evalsgo

import (
	"context"
	"net/http"
)

// Metrics manages metric definitions registered on the server.
type Metrics struct{ c *Client }

// Create registers a metric definition and returns it (the reference
// returns only its resource name; use .Name). Only LLM and CodeExecution
// metrics can be registered. The display name defaults to the metric name.
// Accepts WithDisplayName, WithDescription, WithEncryptionKey and WithRaw.
func (s *Metrics) Create(ctx context.Context, m Metric, opts ...Option) (*EvaluationMetric, error) {
	cc, err := collect(opMetricCreate, opts)
	if err != nil {
		return nil, err
	}
	if err := m.check(opMetricCreate); err != nil {
		return nil, err
	}
	payload, err := m.registryPayload(opMetricCreate)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if cc.displayName != nil {
		body["displayName"] = *cc.displayName
	} else if n := m.pyName(); n != "" {
		body["displayName"] = n
	}
	if cc.description != nil {
		body["description"] = *cc.description
	}
	body["metric"] = payload
	if cc.encryptionKey != "" {
		body["encryptionSpec"] = map[string]any{"kms_key_name": cc.encryptionKey}
	}
	resp, err := s.c.send(ctx, opMetricCreate, http.MethodPost, "evaluationMetrics", body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeMetric(opMetricCreate, resp)
}

func decodeMetric(op string, m map[string]any) (*EvaluationMetric, error) {
	out := &EvaluationMetric{}
	if err := decode(op, m, out); err != nil {
		return nil, err
	}
	out.raw = m
	return out, nil
}

// Get returns a registered metric by resource name (or bare ID). Accepts
// WithRaw.
func (s *Metrics) Get(ctx context.Context, name string, opts ...Option) (*EvaluationMetric, error) {
	cc, err := collect(opMetricGet, opts)
	if err != nil {
		return nil, err
	}
	path, err := fullName(opMetricGet, "evaluationMetrics", name)
	if err != nil {
		return nil, err
	}
	resp, err := s.c.send(ctx, opMetricGet, http.MethodGet, path, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeMetric(opMetricGet, resp)
}

// List returns the first page of registered metrics. Accepts WithPageSize,
// WithPageToken, WithFilter, WithOrderBy and WithRaw.
func (s *Metrics) List(ctx context.Context, opts ...Option) (*Page[EvaluationMetric], error) {
	cc, err := collect(opMetricList, opts)
	if err != nil {
		return nil, err
	}
	return listPage[EvaluationMetric](ctx, s.c, opMetricList, "evaluationMetrics", "evaluationMetrics", cc, "")
}

// Delete starts deleting a registered metric and returns the long-running
// operation. Accepts WithRaw.
func (s *Metrics) Delete(ctx context.Context, name string, opts ...Option) (*Operation, error) {
	cc, err := collect(opMetricDelete, opts)
	if err != nil {
		return nil, err
	}
	path, err := fullName(opMetricDelete, "evaluationMetrics", name)
	if err != nil {
		return nil, err
	}
	resp, err := s.c.send(ctx, opMetricDelete, http.MethodDelete, path, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return newOperation(s.c, opMetricDelete, resp)
}
