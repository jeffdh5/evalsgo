package evalsgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"google.golang.org/genai"
)

// Client is the entry point of the package. It holds the core genai client
// (transport, auth, retries, project and location) once, so no call has to
// resend that configuration.
type Client struct {
	// Sets manages evaluation sets.
	Sets *Sets
	// Items manages evaluation items.
	Items *Items
	// Runs manages evaluation runs.
	Runs *Runs
	// Experiments manages evaluation experiments.
	Experiments *Experiments
	// Metrics manages registered evaluation metrics.
	Metrics *Metrics

	ac          *genai.InternalAPIClient
	storage     *genai.InternalAPIClient // lazily built reader for gs:// payloads
	storageURL  string
	storageOnce sync.Once
	storageErr  error
}

// ClientOption configures NewClient.
type ClientOption interface{ applyClient(*Client) }

type clientOptionFunc func(*Client)

func (f clientOptionFunc) applyClient(c *Client) { f(c) }

// WithStorageBaseURL sets the base URL of the Cloud Storage JSON API used to
// read evaluation item payloads (gs:// objects). The default is
// https://storage.googleapis.com/. Tests and private endpoints use it.
func WithStorageBaseURL(url string) ClientOption {
	return clientOptionFunc(func(c *Client) { c.storageURL = url })
}

const defaultStorageURL = "https://storage.googleapis.com/"

// NewClient builds a Client on top of a genai Vertex AI client. cfg is the
// same configuration genai.NewClient takes; a nil cfg or an unspecified
// backend means Vertex AI. Only the Vertex AI backend is supported, as in the
// reference ("only supported in Gemini Enterprise Agent Platform mode").
func NewClient(ctx context.Context, cfg *genai.ClientConfig, opts ...ClientOption) (*Client, error) {
	config := genai.ClientConfig{Backend: genai.BackendVertexAI}
	if cfg != nil {
		config = *cfg
	}
	if config.Backend == genai.BackendUnspecified {
		config.Backend = genai.BackendVertexAI
	}
	if config.HTTPOptions.Headers == nil {
		config.HTTPOptions.Headers = http.Header{}
	}
	ac, err := genai.NewInternalAPIClient(ctx, &config)
	if err != nil {
		return nil, &Error{Op: "NewClient", Err: err}
	}
	if ac.ClientConfig().Backend != genai.BackendVertexAI {
		return nil, &Error{Op: "NewClient", Msg: "only the Vertex AI backend is supported"}
	}
	c := &Client{ac: ac, storageURL: defaultStorageURL}
	for _, o := range opts {
		o.applyClient(c)
	}
	c.Sets = &Sets{c: c}
	c.Items = &Items{c: c}
	c.Runs = &Runs{c: c}
	c.Experiments = &Experiments{c: c}
	c.Metrics = &Metrics{c: c}
	return c, nil
}

// Error is the single error type of the package. Validation failures set
// Field and Msg; transport failures set Err, which keeps the core error (for
// example genai.APIError) reachable through errors.As.
type Error struct {
	// Op is the operation that failed, e.g. "Sets.Create".
	Op string
	// Field names the offending input for validation errors.
	Field string
	// Msg describes the problem.
	Msg string
	// Status is set when a long-running operation finished with an error.
	Status *Status
	// Err is the wrapped cause, if any.
	Err error
}

// Error implements the error interface.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("evalsgo: ")
	if e.Op != "" {
		b.WriteString(e.Op)
		b.WriteString(": ")
	}
	if e.Field != "" {
		b.WriteString(e.Field)
		b.WriteString(": ")
	}
	if e.Msg != "" {
		b.WriteString(e.Msg)
	}
	if e.Status != nil {
		fmt.Fprintf(&b, "operation failed: code %d: %s", e.Status.Code, e.Status.Message)
	}
	if e.Err != nil {
		if e.Msg != "" || e.Status != nil {
			b.WriteString(": ")
		}
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

// Unwrap returns the wrapped cause.
func (e *Error) Unwrap() error { return e.Err }

func invalid(op, field, format string, args ...any) error {
	return &Error{Op: op, Field: field, Msg: fmt.Sprintf(format, args...)}
}

// Status is a google.rpc.Status returned by the service.
type Status struct {
	Code    int              `json:"code,omitempty"`
	Message string           `json:"message,omitempty"`
	Details []map[string]any `json:"details,omitempty"`
}

// send runs the WithRaw hooks, the post-hook validation (unless disabled)
// and the request through the core client.
func (c *Client) send(ctx context.Context, op, method, path string, body map[string]any, cc *callConfig, validate func(map[string]any) error) (map[string]any, error) {
	if body == nil {
		body = map[string]any{}
	}
	if cc != nil {
		for _, h := range cc.raw {
			h(body)
		}
		if validate != nil && !cc.noValidate {
			if err := validate(body); err != nil {
				var e *Error
				if errors.As(err, &e) && e.Op == "" {
					e.Op = op
				}
				return nil, err
			}
		}
	}
	resp, err := genai.SendRequest(ctx, c.ac, path, method, body, &genai.HTTPOptions{})
	if err != nil {
		return nil, &Error{Op: op, Err: err}
	}
	delete(resp, "sdkHttpResponse")
	return resp, nil
}

// decode converts a response map into T and remembers the raw map.
func decode[T any](op string, m map[string]any, out *T) error {
	if err := genai.InternalMapToStruct(m, out); err != nil {
		return &Error{Op: op, Msg: "decoding response", Err: err}
	}
	return nil
}
