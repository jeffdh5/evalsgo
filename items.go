package evalsgo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"google.golang.org/genai"
)

// Items manages evaluation items.
type Items struct{ c *Client }

// Create creates an evaluation item whose payload is stored at gcsURI.
// itemType must be ItemRequest or ItemResult. Accepts WithDisplayName and
// WithRaw.
func (s *Items) Create(ctx context.Context, itemType ItemType, gcsURI string, opts ...Option) (*EvaluationItem, error) {
	cc, err := collect(opItemsCreate, opts)
	if err != nil {
		return nil, err
	}
	if itemType != ItemRequest && itemType != ItemResult {
		return nil, invalid(opItemsCreate, "evaluation_item_type", "must be REQUEST or RESULT, got %q", itemType)
	}
	if gcsURI == "" {
		return nil, invalid(opItemsCreate, "gcs_uri", "cannot be empty")
	}
	body := map[string]any{"evaluationItemType": string(itemType), "gcsUri": gcsURI}
	if cc.displayName != nil {
		body["displayName"] = *cc.displayName
	}
	resp, err := s.c.send(ctx, opItemsCreate, http.MethodPost, "evaluationItems", body, cc, nil)
	if err != nil {
		return nil, err
	}
	return decodeItem(opItemsCreate, resp)
}

func decodeItem(op string, m map[string]any) (*EvaluationItem, error) {
	out := &EvaluationItem{}
	if err := decode(op, m, out); err != nil {
		return nil, err
	}
	out.raw = m
	return out, nil
}

// Get returns an evaluation item by resource name or ID. Like the
// reference, when the item has a GCSURI, its request (ItemRequest) or result
// (ItemResult) payload is read from Cloud Storage; a failed read leaves the
// payload empty and is reported by PayloadErr, not as an error. Accepts
// WithRaw.
func (s *Items) Get(ctx context.Context, name string, opts ...Option) (*EvaluationItem, error) {
	cc, err := collect(opItemsGet, opts)
	if err != nil {
		return nil, err
	}
	id, err := shortID(opItemsGet, name)
	if err != nil {
		return nil, err
	}
	resp, err := s.c.send(ctx, opItemsGet, http.MethodGet, "evaluationItems/"+id, nil, cc, nil)
	if err != nil {
		return nil, err
	}
	it, err := decodeItem(opItemsGet, resp)
	if err != nil {
		return nil, err
	}
	s.c.loadPayload(ctx, it)
	return it, nil
}

func (c *Client) loadPayload(ctx context.Context, it *EvaluationItem) {
	if it.GCSURI == "" || (it.Type != ItemRequest && it.Type != ItemResult) {
		return
	}
	data, err := c.readGCS(ctx, it.GCSURI)
	if err != nil {
		it.payloadErr = err
		return
	}
	switch it.Type {
	case ItemResult:
		var r ItemResultPayload
		if err := json.Unmarshal(data, &r); err != nil {
			it.payloadErr = &Error{Op: opItemsGet, Msg: "parsing result payload", Err: err}
			return
		}
		it.Result = &r
	case ItemRequest:
		var r ItemRequestPayload
		if err := json.Unmarshal(data, &r); err != nil {
			it.payloadErr = &Error{Op: opItemsGet, Msg: "parsing request payload", Err: err}
			return
		}
		it.Request = &r
	}
}

// readGCS reads a JSON object from Cloud Storage through a second core
// client pointed at the Storage JSON API, so auth and retries stay in core.
func (c *Client) readGCS(ctx context.Context, uri string) ([]byte, error) {
	const op = "readGCS"
	rest, ok := strings.CutPrefix(uri, "gs://")
	if !ok {
		return nil, invalid(op, "gcs_uri", "not a gs:// URI: %q", uri)
	}
	bucket, object, ok := strings.Cut(rest, "/")
	if !ok || bucket == "" || object == "" {
		return nil, invalid(op, "gcs_uri", "want gs://bucket/object, got %q", uri)
	}
	c.storageOnce.Do(func() {
		base := c.ac.ClientConfig()
		cfg := genai.ClientConfig{
			Backend:     genai.BackendVertexAI,
			Credentials: base.Credentials,
			HTTPClient:  base.HTTPClient,
			HTTPOptions: genai.HTTPOptions{
				BaseURL:              c.storageURL,
				APIVersion:           "storage/v1",
				BaseURLResourceScope: genai.ResourceScopeCollection,
			},
		}
		c.storage, c.storageErr = genai.NewInternalAPIClient(ctx, &cfg)
	})
	if c.storageErr != nil {
		return nil, &Error{Op: op, Err: c.storageErr}
	}
	path := "b/" + url.PathEscape(bucket) + "/o/" + url.PathEscape(object) + "?alt=media"
	resp, err := genai.SendRequest(ctx, c.storage, path, http.MethodGet, map[string]any{}, &genai.HTTPOptions{})
	if err != nil {
		return nil, &Error{Op: op, Err: err}
	}
	delete(resp, "sdkHttpResponse")
	return json.Marshal(resp)
}
