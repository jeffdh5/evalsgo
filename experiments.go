package evalsgo

import (
	"context"
	"net/http"
	"strings"
)

// Experiments manages evaluation experiments, which group evaluation runs.
type Experiments struct{ c *Client }

func experimentBody(cc *callConfig, body map[string]any) {
	if cc.displayName != nil {
		body["displayName"] = *cc.displayName
	}
	if cc.labels != nil {
		body["labels"] = strMap(cc.labels)
	}
	if cc.mergeStrategy != "" {
		body["mergeStrategy"] = string(cc.mergeStrategy)
	}
	if cc.metadata != nil {
		body["metadata"] = cc.metadata
	}
}

// Create creates an evaluation experiment. Accepts WithDisplayName,
// WithLabels, WithMergeStrategy, WithMetadata and WithRaw.
func (e *Experiments) Create(ctx context.Context, opts ...Option) (*EvaluationExperiment, error) {
	cc, err := collect(opExpCreate, opts)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	experimentBody(cc, body)
	resp, err := e.c.send(ctx, opExpCreate, http.MethodPost, "evaluationExperiments", body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeExperiment(opExpCreate, resp)
}

func decodeExperiment(op string, m map[string]any) (*EvaluationExperiment, error) {
	out := &EvaluationExperiment{}
	if err := decode(op, m, out); err != nil {
		return nil, err
	}
	out.raw = m
	return out, nil
}

// Get returns an experiment by resource name (or bare ID). Accepts WithRaw.
func (e *Experiments) Get(ctx context.Context, name string, opts ...Option) (*EvaluationExperiment, error) {
	cc, err := collect(opExpGet, opts)
	if err != nil {
		return nil, err
	}
	path, err := fullName(opExpGet, "evaluationExperiments", name)
	if err != nil {
		return nil, err
	}
	resp, err := e.c.send(ctx, opExpGet, http.MethodGet, path, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeExperiment(opExpGet, resp)
}

// List returns the first page of experiments. Accepts WithPageSize,
// WithPageToken, WithFilter, WithOrderBy and WithRaw.
func (e *Experiments) List(ctx context.Context, opts ...Option) (*Page[EvaluationExperiment], error) {
	cc, err := collect(opExpList, opts)
	if err != nil {
		return nil, err
	}
	return listPage[EvaluationExperiment](ctx, e.c, opExpList, "evaluationExperiments", "evaluationExperiments", cc, "")
}

// Update changes an experiment. Use WithUpdateMask to say which fields
// change (e.g. "display_name"). Accepts WithDisplayName, WithLabels,
// WithMergeStrategy, WithMetadata, WithUpdateMask and WithRaw.
func (e *Experiments) Update(ctx context.Context, name string, opts ...Option) (*EvaluationExperiment, error) {
	cc, err := collect(opExpUpdate, opts)
	if err != nil {
		return nil, err
	}
	path, err := fullName(opExpUpdate, "evaluationExperiments", name)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	experimentBody(cc, body)
	if len(cc.updateMask) > 0 {
		path += "?" + encodeQuery([]kv{{"updateMask", strings.Join(cc.updateMask, ",")}})
	}
	resp, err := e.c.send(ctx, opExpUpdate, http.MethodPatch, path, body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeExperiment(opExpUpdate, resp)
}

// Delete starts deleting an experiment and returns the long-running
// operation. Accepts WithRaw.
func (e *Experiments) Delete(ctx context.Context, name string, opts ...Option) (*Operation, error) {
	cc, err := collect(opExpDelete, opts)
	if err != nil {
		return nil, err
	}
	path, err := fullName(opExpDelete, "evaluationExperiments", name)
	if err != nil {
		return nil, err
	}
	resp, err := e.c.send(ctx, opExpDelete, http.MethodDelete, path, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return newOperation(e.c, opExpDelete, resp)
}
