# Sync notes: b552013dc (from 0baa7b2d3)

## Change summary (language-neutral)
- Behavior: HTTP status 529 (Overloaded) joins the set of status codes the evaluation helpers treat as transient and retry with exponential backoff plus jitter (set is now 408, 409, 429, 499, 500, 502, 503, 504, 529).
- The per-metric retry wrapper now uses the shared backoff helper instead of its own copy; attempt count (5), backoff formula (2^attempt + up to 1 s jitter), fail-fast on non-retryable codes and no wait after the last attempt are unchanged.
- Scope: the retry wrapper and the code set are used only by client-side metric computation (the local evaluate flow), inference and agent runs. Direct API calls (evaluate instances, CRUD on sets/items/runs/experiments/metrics) are not wrapped.
- Wire format, types, defaults: no change.
- Reference tests (oracle): retry on a 503 or 529 server error then success; 529 classified retryable alongside 429/503, while 400/403/404 are not.

## What it means for Go
- No production code change. Every path that uses the reference's retry set is out of slice (D17). In-slice calls keep core's retries (R15): go-genai's default retryable codes already include 529, applied when the caller sets `HTTPOptions.RetryOptions` on the client config.
- A test pins that claim for Score: with retry options, 503 and 529 are retried and succeed; without them the error reaches the caller once and unwraps to `genai.APIError` with that code.
- Judgment recorded in D67; S18 notes the reference's eval set vs core's default set (409/499).

## Files changed
- `wire_test.go`: new test + imports (fmt, net/http, net/http/httptest).
- `DECISIONS.md` (D67, S18, totals), `UPSTREAM.md`, `SYNC_NOTES.md`.

## Tests added
- `TestScoreRetriesOverloaded` (oracle: test_call_with_retry_retries_on_server_error[503, 529], TestInferenceRetry 529 case).

## New ledger entries
- D67 (agent, high confidence, not needs-human). Surprise S18. Totals: 67 decisions, 18 surprises.

## Skipped
- Porting `_call_with_retry` / `_get_retry_backoff` and the eval retryable-code constant: their only callers (client-side evaluate metric handlers, run_inference, agent runs) are out of slice (D17), and R15 forbids a second retry layer over core.
- Reference test refactors that only touch the out-of-slice retry helper (shared backoff function, log messages).
