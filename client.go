// Package solveruno is the Go client for the solver.uno captcha solving API.
//
// One call solves one captcha: POST /v1/solve keeps the connection open until the
// task is finished (up to 120 seconds), so there is no polling.
//
//	client, err := solveruno.NewClient() // reads SOLVER_UNO_KEY
//	if err != nil {
//		return err
//	}
//	task, err := client.Solve(ctx, solveruno.Turnstile{
//		WebsiteURL: "https://example.com/login",
//		WebsiteKey: "0x4AAAAAAAXXXXXXXXXXXXXX",
//	}, nil)
//
// A Client is safe for concurrent use and reuses connections.
package solveruno

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// Version is the version of this SDK.
	Version = "0.1.0"
	// DefaultBaseURL is the production API endpoint.
	DefaultBaseURL = "https://api.solver.uno"
	// DefaultTimeout bounds one HTTP attempt: the longest wait (120 s) plus margin.
	DefaultTimeout = 130 * time.Second
	// DefaultMaxRetries is the number of retries after the first attempt.
	DefaultMaxRetries = 3
	// EnvAPIKey is the environment variable read when no key is passed.
	EnvAPIKey = "SOLVER_UNO_KEY"

	userAgent = "solveruno-go/" + Version
	// Responses are small JSON documents; the cap only guards against a misbehaving peer.
	maxResponseBytes = 32 << 20
)

// Client talks to the solver.uno API. Create it with NewClient.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client
	sleep      func(context.Context, time.Duration) error // replaced in tests
}

type config struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*config)

// WithAPIKey sets the API key. It takes precedence over SOLVER_UNO_KEY.
func WithAPIKey(key string) Option { return func(c *config) { c.apiKey = key } }

// WithBaseURL overrides the API endpoint. It must be https, or http on localhost.
func WithBaseURL(u string) Option { return func(c *config) { c.baseURL = u } }

// WithTimeout sets the limit for one HTTP attempt (connect plus full response).
func WithTimeout(d time.Duration) Option { return func(c *config) { c.timeout = d } }

// WithMaxRetries sets how many times a transient failure is retried. 0 disables retries.
func WithMaxRetries(n int) Option { return func(c *config) { c.maxRetries = n } }

// WithHTTPClient supplies the *http.Client used for requests (for proxies or custom transports).
func WithHTTPClient(hc *http.Client) Option { return func(c *config) { c.httpClient = hc } }

// NewClient builds a Client. Without WithAPIKey the key is read from SOLVER_UNO_KEY;
// a missing key or an invalid setting returns an error matching ErrConfiguration.
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{baseURL: DefaultBaseURL, timeout: DefaultTimeout, maxRetries: DefaultMaxRetries}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	key := strings.TrimSpace(cfg.apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv(EnvAPIKey))
	}
	if key == "" {
		return nil, configErrorf("no API key: pass WithAPIKey or set %s", EnvAPIKey)
	}
	base, err := checkBaseURL(cfg.baseURL)
	if err != nil {
		return nil, err
	}
	if cfg.timeout <= 0 {
		return nil, configErrorf("timeout must be positive")
	}
	if cfg.maxRetries < 0 {
		return nil, configErrorf("max retries must not be negative")
	}
	hc := cfg.httpClient
	if hc == nil {
		hc = &http.Client{}
	}
	return &Client{apiKey: key, baseURL: base, timeout: cfg.timeout, maxRetries: cfg.maxRetries, httpClient: hc, sleep: sleepContext}, nil
}

// checkBaseURL refuses plain http except on loopback, so a key never travels in clear text.
func checkBaseURL(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", configErrorf("invalid base URL")
	}
	switch u.Scheme {
	case "https":
	case "http":
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
		default:
			return "", configErrorf("base URL must use https (http is allowed only for localhost)")
		}
	default:
		return "", configErrorf("base URL must use https")
	}
	return trimmed, nil
}

// String hides the API key.
func (c *Client) String() string {
	return fmt.Sprintf("solveruno.Client{baseURL: %q, apiKey: ***}", c.baseURL)
}

// GoString hides the API key from %#v.
func (c *Client) GoString() string { return c.String() }

// SolveOptions tunes one Solve call. The zero value means "not set".
type SolveOptions struct {
	// Wait is how long the server keeps the request open, 1..120 seconds.
	Wait int
	// IdempotencyKey makes retries safe; 1..128 printable ASCII characters.
	// When empty a random UUID is generated for the call and reused across its retries.
	IdempotencyKey string
}

// Solve creates a task and waits for its result. A ready task is returned; a task that
// ended as failed returns a *TaskFailedError (nothing is charged).
func (c *Client) Solve(ctx context.Context, req TaskRequest, opts *SolveOptions) (*Task, error) {
	var o SolveOptions
	if opts != nil {
		o = *opts
	}
	if o.Wait < 0 || o.Wait > 120 {
		return nil, configErrorf("wait must be between 1 and 120 seconds")
	}
	key := o.IdempotencyKey
	if key == "" {
		key = newUUID()
	} else if !validIdempotencyKey(key) {
		return nil, configErrorf("idempotency key must be 1..128 printable ASCII characters")
	}
	body, err := encodeTask(req)
	if err != nil {
		return nil, err
	}
	query := ""
	if o.Wait != 0 {
		query = "wait=" + strconv.Itoa(o.Wait)
	}
	var task Task
	if err := c.do(ctx, request{method: http.MethodPost, path: "/v1/solve", query: query, body: body, auth: true, idempotencyKey: key}, &task); err != nil {
		return nil, err
	}
	if task.Status == StatusFailed {
		e := &TaskFailedError{Task: &task, IdempotencyKey: key}
		if task.Error != nil {
			e.Code, e.Message = task.Error.Code, task.Error.Message
		}
		return nil, e
	}
	return &task, nil
}

// GetTask returns a task in any status, including failed, without an error for the status.
func (c *Client) GetTask(ctx context.Context, id string) (*Task, error) {
	if id == "" {
		return nil, configErrorf("task id is empty")
	}
	var task Task
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/tasks/" + url.PathEscape(id), auth: true}, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// ReportTask tells the API whether the target site accepted a solution. Repeats are safe.
func (c *Client) ReportTask(ctx context.Context, id string, verdict Verdict) error {
	if id == "" {
		return configErrorf("task id is empty")
	}
	if verdict != VerdictGood && verdict != VerdictIncorrect {
		return configErrorf("verdict must be %q or %q", VerdictGood, VerdictIncorrect)
	}
	body, err := marshal(map[string]string{"verdict": string(verdict)})
	if err != nil {
		return err
	}
	return c.do(ctx, request{method: http.MethodPost, path: "/v1/tasks/" + url.PathEscape(id) + "/report", body: body, auth: true}, nil)
}

// GetBalance returns the available balance.
func (c *Client) GetBalance(ctx context.Context) (*Balance, error) {
	var b Balance
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/balance", auth: true}, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// GetUsage returns solved and failed counts and cost for an inclusive UTC date range
// of at most 90 days. groupBy may be empty, GroupByDay, GroupByType or GroupByKey.
func (c *Client) GetUsage(ctx context.Context, from, to time.Time, groupBy UsageGroupBy) (*Usage, error) {
	query := "from=" + from.UTC().Format("2006-01-02") + "&to=" + to.UTC().Format("2006-01-02")
	if groupBy != "" {
		query += "&groupBy=" + url.QueryEscape(string(groupBy))
	}
	var u Usage
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/usage", query: query, auth: true}, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// GetPublicPlans lists the public plans. This endpoint is unauthenticated, so no key is sent.
func (c *Client) GetPublicPlans(ctx context.Context) (*PublicPlans, error) {
	var p PublicPlans
	if err := c.do(ctx, request{method: http.MethodGet, path: "/v1/public/plans"}, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

type request struct {
	method         string
	path           string
	query          string
	body           []byte
	auth           bool
	idempotencyKey string
}

type response struct {
	status int
	header http.Header
	body   []byte
}

// do runs a request with retries and decodes a 2xx JSON body into out (nil: ignore the body).
func (c *Client) do(ctx context.Context, r request, out any) error {
	for attempt := 0; ; attempt++ {
		res, err := c.attempt(ctx, r)
		if err == nil && res.status >= 200 && res.status < 300 {
			if out == nil {
				return nil
			}
			if err := json.Unmarshal(res.body, out); err != nil {
				return fmt.Errorf("solveruno: unexpected response body (status %d): %w", res.status, err)
			}
			return nil
		}
		if err == nil {
			err = newAPIError(res, r.idempotencyKey)
		}
		if ctx.Err() != nil {
			return err
		}
		delay, retry := retryDelay(err, attempt)
		if !retry || attempt >= c.maxRetries {
			return err
		}
		if serr := c.sleep(ctx, delay); serr != nil {
			return fmt.Errorf("solveruno: %w", serr)
		}
	}
}

// attempt sends one HTTP request. Errors are a *NetworkError or the caller's context error.
func (c *Client) attempt(ctx context.Context, r request) (*response, error) {
	actx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	target := c.baseURL + r.path
	if r.query != "" {
		target += "?" + r.query
	}
	var body io.Reader
	if r.body != nil {
		body = bytes.NewReader(r.body)
	}
	req, err := http.NewRequestWithContext(actx, r.method, target, body)
	if err != nil {
		return nil, fmt.Errorf("solveruno: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if r.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.auth {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if r.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", r.idempotencyKey)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, c.transportError(ctx, actx, err, r.idempotencyKey)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return nil, c.transportError(ctx, actx, err, r.idempotencyKey)
	}
	return &response{status: res.StatusCode, header: res.Header, body: data}, nil
}

func (c *Client) transportError(ctx, actx context.Context, err error, key string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("solveruno: %w", ctx.Err())
	}
	var ne net.Error
	timeout := errors.Is(actx.Err(), context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
	return &NetworkError{Err: err, Timeout: timeout, IdempotencyKey: key}
}

// retryDelay applies the retry policy: transport errors, 429 (except DAILY_LIMIT_REACHED)
// and 500/502/503/504 are retried with exponential backoff plus jitter, honouring Retry-After.
func retryDelay(err error, attempt int) (time.Duration, bool) {
	var base time.Duration
	var ne *NetworkError
	var ae *APIError
	switch {
	case errors.As(err, &ne):
		base = backoff(attempt)
	case errors.As(err, &ae):
		switch ae.StatusCode {
		case http.StatusTooManyRequests:
			if ae.Code == CodeDailyLimitReached {
				return 0, false
			}
		case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		default:
			return 0, false
		}
		base = backoff(attempt)
		if ae.hasRetryAfter {
			if ae.RetryAfter > 60*time.Second {
				return 0, false
			}
			base = ae.RetryAfter
		}
	default:
		return 0, false
	}
	return base + jitter(base), true
}

func backoff(attempt int) time.Duration {
	if attempt >= 4 {
		return 16 * time.Second
	}
	return time.Duration(1<<attempt) * time.Second
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func validIdempotencyKey(k string) bool {
	if len(k) < 1 || len(k) > 128 {
		return false
	}
	for i := 0; i < len(k); i++ {
		if k[i] < 0x20 || k[i] > 0x7e {
			return false
		}
	}
	return true
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("solveruno: crypto/rand failed: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// marshal encodes JSON without HTML escaping, so URLs keep their & characters.
func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("solveruno: encode request: %w", err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
