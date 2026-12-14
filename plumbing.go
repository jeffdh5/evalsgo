package evalsgo

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// --- resource names ---------------------------------------------------------

// shortID mirrors the reference for sets, items and runs: a full resource
// name ("projects/...") is reduced to its last segment and the path is built
// relative to the client's project and location.
func shortID(op, name string) (string, error) {
	if name == "" {
		return "", invalid(op, "name", "name cannot be empty")
	}
	if strings.HasPrefix(name, "projects/") {
		parts := strings.Split(name, "/")
		name = parts[len(parts)-1]
	}
	return name, nil
}

// fullName is used for experiments and metrics, whose reference path is the
// full resource name. A bare ID is expanded to "<collection>/<id>" so the
// core prefixes the client's project and location.
func fullName(op, collection, name string) (string, error) {
	if name == "" {
		return "", invalid(op, "name", "name cannot be empty")
	}
	if !strings.Contains(name, "/") {
		return collection + "/" + name, nil
	}
	return name, nil
}

var metricResourceRE = regexp.MustCompile(`^projects/[^/]+/locations/[^/]+/evaluationMetrics/[^/]+$`)

func isGeminiAgentResource(agent string) bool {
	p := strings.Split(agent, "/")
	return len(p) == 6 && p[0] == "projects" && p[2] == "locations" && p[4] == "agents" &&
		p[1] != "" && p[3] != "" && p[5] != ""
}

// --- query strings ------------------------------------------------------------

type kv struct{ k, v string }

// encodeQuery keeps insertion order, like Python's urlencode, so request
// URLs match the reference byte for byte.
func encodeQuery(pairs []kv) string {
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(p.k))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(p.v))
	}
	return b.String()
}

func listQuery(cc *callConfig) string {
	var q []kv
	if cc.pageSize != 0 {
		q = append(q, kv{"pageSize", fmt.Sprint(cc.pageSize)})
	}
	if cc.pageToken != "" {
		q = append(q, kv{"pageToken", cc.pageToken})
	}
	if cc.filter != nil {
		q = append(q, kv{"filter", *cc.filter})
	}
	if cc.orderBy != nil {
		q = append(q, kv{"orderBy", *cc.orderBy})
	}
	return encodeQuery(q)
}

// --- pages ------------------------------------------------------------------

// ErrPageDone is returned by Page.Next when there are no more pages.
var ErrPageDone = &Error{Op: "Page.Next", Msg: "no more pages"}

// Page is one page of a list call.
type Page[T any] struct {
	// Items holds the resources of this page.
	Items []*T
	// NextPageToken is empty on the last page.
	NextPageToken string

	fetch func(ctx context.Context, token string) (*Page[T], error)
}

// Next fetches the following page with the same options. It returns
// ErrPageDone after the last page.
func (p *Page[T]) Next(ctx context.Context) (*Page[T], error) {
	if p.NextPageToken == "" {
		return nil, ErrPageDone
	}
	return p.fetch(ctx, p.NextPageToken)
}

// All iterates over the items of this page and every following page,
// fetching pages lazily. Stop the loop to stop fetching.
func (p *Page[T]) All(ctx context.Context) iter.Seq2[*T, error] {
	return func(yield func(*T, error) bool) {
		page := p
		for {
			for _, it := range page.Items {
				if !yield(it, nil) {
					return
				}
			}
			next, err := page.Next(ctx)
			if err == ErrPageDone {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
			page = next
		}
	}
}

func listPage[T any](ctx context.Context, c *Client, op, collection, itemsKey string, cc *callConfig, token string) (*Page[T], error) {
	cc2 := *cc
	if token != "" {
		cc2.pageToken = token
	}
	path := collection
	if q := listQuery(&cc2); q != "" {
		path += "?" + q
	}
	resp, err := c.send(ctx, op, http.MethodGet, path, nil, &cc2, nil)
	if err != nil {
		return nil, err
	}
	page := &Page[T]{}
	if tok, ok := resp["nextPageToken"].(string); ok {
		page.NextPageToken = tok
	}
	if arr, ok := resp[itemsKey].([]any); ok {
		for _, e := range arr {
			m, _ := e.(map[string]any)
			v := new(T)
			if err := decode(op, m, v); err != nil {
				return nil, err
			}
			if r, ok := any(v).(rawSetter); ok {
				r.setRaw(m)
			}
			page.Items = append(page.Items, v)
		}
	}
	page.fetch = func(ctx context.Context, tok string) (*Page[T], error) {
		return listPage[T](ctx, c, op, collection, itemsKey, cc, tok)
	}
	return page, nil
}

type rawSetter interface{ setRaw(map[string]any) }

// --- long-running operations ---------------------------------------------------

// Operation is a handle to a server-side long-running operation (import,
// delete). Use Wait to block until it is done or Poll to check once.
type Operation struct {
	// Name is the operation resource name (".../operations/<id>").
	Name string `json:"name"`
	// Done reports whether the operation finished.
	Done bool `json:"done"`
	// Metadata is service-specific progress information.
	Metadata map[string]any `json:"metadata,omitempty"`
	// Error is set when the operation finished with an error.
	Error *Status `json:"error,omitempty"`
	// Response is the operation result when present, as returned by the
	// server. For imports, ImportedSet reads the typed result.
	Response map[string]any `json:"response,omitempty"`

	c   *Client
	op  string
	raw map[string]any
}

// pollInterval is the delay between two polls in Operation.Wait. The
// reference polls every 5 seconds.
var pollInterval = 5 * time.Second

func newOperation(c *Client, op string, m map[string]any) (*Operation, error) {
	o := &Operation{}
	if err := decode(op, m, o); err != nil {
		return nil, err
	}
	o.c, o.op, o.raw = c, op, m
	return o, nil
}

// Raw returns the operation as returned by the server.
func (o *Operation) Raw() map[string]any { return o.raw }

// Poll fetches the operation state once and reports whether it is done.
func (o *Operation) Poll(ctx context.Context) (bool, error) {
	if o.Done {
		return true, o.err()
	}
	if o.Name == "" {
		return false, invalid(o.op+".Poll", "name", "operation has no name")
	}
	resp, err := o.c.send(ctx, o.op+".Poll", http.MethodGet, o.Name, nil, nil, nil)
	if err != nil {
		return false, err
	}
	n, err := newOperation(o.c, o.op, resp)
	if err != nil {
		return false, err
	}
	*o = *n
	return o.Done, o.err()
}

// Wait polls until the operation is done, the context ends, or polling
// fails. It returns the finished operation; an operation that finished with
// an error yields an *Error whose Status is set.
func (o *Operation) Wait(ctx context.Context) (*Operation, error) {
	for {
		done, err := o.Poll(ctx)
		if err != nil || done {
			return o, err
		}
		t := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			t.Stop()
			return o, &Error{Op: o.op + ".Wait", Err: ctx.Err()}
		case <-t.C:
		}
	}
}

// ImportedSet returns the resource name of the evaluation set an import
// operation created or overwrote. ok is false until the import has
// succeeded, and for operations that are not imports.
func (o *Operation) ImportedSet() (name string, ok bool) {
	if o.Response == nil {
		return "", false
	}
	name, ok = o.Response["evaluationSet"].(string)
	return name, ok && name != ""
}

func (o *Operation) err() error {
	if o.Error != nil && (o.Error.Code != 0 || o.Error.Message != "") {
		return &Error{Op: o.op, Status: o.Error}
	}
	return nil
}

// --- misc helpers -------------------------------------------------------------

func uuid4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// localTimestamp matches the console's default experiment name format,
// e.g. "6/1/2026, 1:12:29 PM".
var now = time.Now

func localTimestamp() string {
	t := now()
	h := t.Hour() % 12
	if h == 0 {
		h = 12
	}
	mer := "AM"
	if t.Hour() >= 12 {
		mer = "PM"
	}
	return fmt.Sprintf("%d/%d/%d, %d:%02d:%02d %s", int(t.Month()), t.Day(), t.Year(), h, t.Minute(), t.Second(), mer)
}

func copyMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func strMap(m map[string]string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// lenientUnmarshal decodes data into v after renaming snake_case keys of the
// top-level object to camelCase. It lets payload types read both the
// server's camelCase JSON and snake_case JSON written by other SDKs, without
// touching map keys deeper down (nested types do their own renaming).
func lenientUnmarshal(data []byte, v any) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return json.Unmarshal(data, v)
	}
	out := make(map[string]json.RawMessage, len(m))
	for k, val := range m {
		ck := snakeToCamel(k)
		if _, exists := m[ck]; exists && ck != k {
			continue // camelCase wins when both are present
		}
		out[ck] = val
	}
	b, err := json.Marshal(out)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func snakeToCamel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	parts := strings.Split(s, "_")
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	return b.String()
}
