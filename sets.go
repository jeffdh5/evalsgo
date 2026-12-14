package evalsgo

import (
	"context"
	"net/http"
)

// Sets manages evaluation sets (client.evals.*_evaluation_set in the
// reference).
type Sets struct{ c *Client }

// Create creates an evaluation set from existing evaluation items (resource
// names). Accepts WithDisplayName, WithEncryptionKey and WithRaw.
func (s *Sets) Create(ctx context.Context, items []string, opts ...Option) (*EvaluationSet, error) {
	cc, err := collect(opSetsCreate, opts)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if items != nil {
		arr := make([]any, len(items))
		for i, it := range items {
			arr[i] = it
		}
		body["evaluationItems"] = arr
	}
	if cc.displayName != nil {
		body["displayName"] = *cc.displayName
	}
	if cc.encryptionKey != "" {
		body["encryptionSpec"] = map[string]any{"kms_key_name": cc.encryptionKey}
	}
	resp, err := s.c.send(ctx, opSetsCreate, http.MethodPost, "evaluationSets", body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeSet(opSetsCreate, resp)
}

func decodeSet(op string, m map[string]any) (*EvaluationSet, error) {
	out := &EvaluationSet{}
	if err := decode(op, m, out); err != nil {
		return nil, err
	}
	out.raw = m
	return out, nil
}

// Get returns an evaluation set by resource name or ID. Like the reference,
// a full resource name is reduced to its ID and resolved in the client's
// project and location. Accepts WithRaw.
func (s *Sets) Get(ctx context.Context, name string, opts ...Option) (*EvaluationSet, error) {
	cc, err := collect(opSetsGet, opts)
	if err != nil {
		return nil, err
	}
	id, err := shortID(opSetsGet, name)
	if err != nil {
		return nil, err
	}
	resp, err := s.c.send(ctx, opSetsGet, http.MethodGet, "evaluationSets/"+id, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeSet(opSetsGet, resp)
}

// List returns the first page of evaluation sets. Accepts WithPageSize,
// WithPageToken, WithFilter, WithOrderBy and WithRaw.
func (s *Sets) List(ctx context.Context, opts ...Option) (*Page[EvaluationSet], error) {
	cc, err := collect(opSetsList, opts)
	if err != nil {
		return nil, err
	}
	return listPage[EvaluationSet](ctx, s.c, opSetsList, "evaluationSets", "evaluationSets", cc, "")
}

// Delete starts deleting an evaluation set and returns the long-running
// operation; it does not wait. Accepts WithRaw.
func (s *Sets) Delete(ctx context.Context, name string, opts ...Option) (*Operation, error) {
	cc, err := collect(opSetsDelete, opts)
	if err != nil {
		return nil, err
	}
	id, err := shortID(opSetsDelete, name)
	if err != nil {
		return nil, err
	}
	resp, err := s.c.send(ctx, opSetsDelete, http.MethodDelete, "evaluationSets/"+id, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	return newOperation(s.c, opSetsDelete, resp)
}

// ImportSource is the input of Sets.Import: exactly one of a Cloud Storage
// object, inline bytes or Cloud Trace traces. Build it with ImportFromGCS,
// ImportInline or ImportFromCloudTrace.
type ImportSource struct {
	key  string
	body map[string]any
	err  error
}

// ImportSchema describes the format of imported data. The zero value leaves
// it to the server.
type ImportSchema struct {
	// DataFormat is e.g. "JSONL".
	DataFormat string
	// DataFormatVersion is the version of the data format.
	DataFormatVersion string
}

func (s ImportSchema) wire() map[string]any {
	if s.DataFormat == "" && s.DataFormatVersion == "" {
		return nil
	}
	m := map[string]any{}
	if s.DataFormat != "" {
		m["data_format"] = s.DataFormat
	}
	if s.DataFormatVersion != "" {
		m["data_format_version"] = s.DataFormatVersion
	}
	return m
}

// maxInlineImport is the documented inline payload limit ("< 4MB").
const maxInlineImport = 4 << 20

// ImportFromGCS imports data stored in Cloud Storage.
func ImportFromGCS(uri string, schema ImportSchema) ImportSource {
	b := map[string]any{"gcs_uri": uri}
	if w := schema.wire(); w != nil {
		b["import_schema_config"] = w
	}
	src := ImportSource{key: "gcsSource", body: b}
	if uri == "" {
		src.err = invalid(opSetsImport, "gcs_source.gcs_uri", "URI cannot be empty")
	}
	return src
}

// ImportInline imports a small payload sent with the request; it must be
// smaller than 4 MB.
func ImportInline(content []byte, schema ImportSchema) ImportSource {
	b := map[string]any{"content": content}
	if w := schema.wire(); w != nil {
		b["import_schema_config"] = w
	}
	src := ImportSource{key: "inlineSource", body: b}
	if len(content) >= maxInlineImport {
		src.err = invalid(opSetsImport, "inline_source.content", "inline payload must be smaller than 4MB, got %d bytes", len(content))
	}
	return src
}

// ImportFromCloudTrace imports traces from Cloud Trace. When both trace and
// session IDs are given, their union is imported.
func ImportFromCloudTrace(projectID string, traceIDs, sessionIDs []string) ImportSource {
	b := map[string]any{"project_id": projectID}
	if traceIDs != nil {
		b["trace_ids"] = traceIDs
	}
	if sessionIDs != nil {
		b["session_ids"] = sessionIDs
	}
	return ImportSource{key: "cloudTraceSource", body: b}
}

var importKeys = []string{"gcsSource", "inlineSource", "cloudTraceSource"}

// Import starts importing data into a new evaluation set and returns the
// long-running operation; call Wait on it to block. dest is the Cloud
// Storage prefix where the resulting item payloads are written. Accepts
// WithDisplayName and WithMetadata (of the new set), WithRaw and
// WithoutValidation.
func (s *Sets) Import(ctx context.Context, src ImportSource, dest string, opts ...Option) (*Operation, error) {
	cc, err := collect(opSetsImport, opts)
	if err != nil {
		return nil, err
	}
	if src.key == "" {
		return nil, invalid(opSetsImport, "source", "an ImportSource from ImportFromGCS, ImportInline or ImportFromCloudTrace is required")
	}
	if src.err != nil {
		return nil, src.err
	}
	if dest == "" {
		return nil, invalid(opSetsImport, "gcs_destination", "destination prefix cannot be empty")
	}
	set := map[string]any{}
	if cc.displayName != nil {
		set["display_name"] = *cc.displayName
	}
	if cc.metadata != nil {
		set["metadata"] = cc.metadata
	}
	body := map[string]any{
		"evaluationSet":  set,
		"gcsDestination": map[string]any{"output_uri_prefix": dest},
		src.key:          src.body,
	}
	resp, err := s.c.send(ctx, opSetsImport, http.MethodPost, "evaluationSets:import", body, cc, func(b map[string]any) error {
		n := 0
		for _, k := range importKeys {
			if v, ok := b[k]; ok && v != nil {
				n++
			}
		}
		if n != 1 {
			return invalid("", "source", "exactly one of gcsSource, inlineSource or cloudTraceSource must be provided, got %d", n)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return newOperation(s.c, opSetsImport, resp)
}
