package solveruno

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

const testKey = "uno_test_example"

const (
	fixtureTaskReady = `{"id":"0193a5b2-7c41-7e2a-9f3d-5b8c1e6a4d20","type":"turnstile","status":"ready",` +
		`"solution":{"token":"uno_test_9f2c41d07a8e4b6c93d15e0a7b2c8f64"},"createdAt":"2026-11-04T12:00:00Z",` +
		`"finishedAt":"2026-11-04T12:00:01Z","futureField":true}`
	fixtureTaskFailed = `{"id":"0193a5b2-7c41-7e2a-9f3d-5b8c1e6a4d21","type":"turnstile","status":"failed",` +
		`"error":{"code":"TASK_TIMEOUT","message":"The task could not be solved in time.",` +
		`"docs":"https://solver.uno/en/docs/errors#task_timeout","requestId":"req_test_2"},` +
		`"createdAt":"2026-11-04T12:00:00Z","finishedAt":"2026-11-04T12:02:00Z"}`
	fixtureBalance = `{"balanceMilliCents":1250000,"balanceUsd":"12.50","currency":"USD"}`
	fixtureUsage   = `{"from":"2026-11-01","to":"2026-11-04","days":[{"type":"turnstile","solved":120,"failed":3,` +
		`"costMilliCents":12000,"costUsd":"0.12"}]}`
	fixturePlans = `{"plans":[{"id":"0190f1d2-7a3b-7c4d-8e5f-6a7b8c9d0e1f","name":"1 Day Unlimited","kind":"unlimited",` +
		`"period":"daily","priceMilliCents":15000000,"priceUsd":"150.00","discountPct":0,` +
		`"finalPriceMilliCents":15000000,"finalPriceUsd":"150.00","solvesPerMinute":3500,"threadLimit":1500,` +
		`"rpsLimit":null,"dailySolveLimit":null,"includedSolves":0,"allowedTypes":["turnstile"],"priority":0}],` +
		`"generatedAt":"2026-11-04T12:00:00Z"}`
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

var turnstile = Turnstile{WebsiteURL: "https://example.com/login", WebsiteKey: "0x4AAAAAAAXXXXXXXXXXXXXX"}

type recorded struct {
	Method, Path, RawQuery string
	Header                 http.Header
	Body                   string
}

type mock struct {
	server *httptest.Server
	mu     sync.Mutex
	reqs   []recorded
}

// newMock starts a server on 127.0.0.1; handle gets the zero-based request number.
func newMock(t *testing.T, handle func(n int, w http.ResponseWriter, r *http.Request)) *mock {
	t.Helper()
	m := &mock{}
	m.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		n := len(m.reqs)
		m.reqs = append(m.reqs, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), string(body)})
		m.mu.Unlock()
		handle(n, w, r)
	}))
	t.Cleanup(m.server.Close)
	return m
}

func (m *mock) requests() []recorded {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]recorded(nil), m.reqs...)
}

func reply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func replyError(w http.ResponseWriter, status int, code, message, requestID string) {
	w.Header().Set("X-Request-Id", requestID)
	reply(w, status, fmt.Sprintf(`{"error":{"code":%q,"message":%q,"docs":"https://solver.uno/en/docs/errors#%s","requestId":%q}}`,
		code, message, strings.ToLower(code), requestID))
}

func newTestClient(t *testing.T, m *mock, opts ...Option) *Client {
	t.Helper()
	c, err := NewClient(append([]Option{WithAPIKey(testKey), WithBaseURL(m.server.URL)}, opts...)...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestSolveSuccess(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) { reply(w, 200, fixtureTaskReady) })
	c := newTestClient(t, m)

	task, err := c.Solve(context.Background(), turnstile, nil)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if task.Status != StatusReady || task.Solution.Token() != "uno_test_9f2c41d07a8e4b6c93d15e0a7b2c8f64" {
		t.Fatalf("unexpected task %+v", task)
	}
	if task.CreatedAt.IsZero() || task.FinishedAt == nil || task.CostMilliCents != nil {
		t.Fatalf("timestamps/cost not decoded as expected: %+v", task)
	}
	reqs := m.requests()
	if len(reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(reqs))
	}
	r := reqs[0]
	if r.Method != http.MethodPost || r.Path != "/v1/solve" || r.RawQuery != "" {
		t.Fatalf("unexpected request line %s %s?%s", r.Method, r.Path, r.RawQuery)
	}
	wantHeaders := map[string]string{
		"Authorization": "Bearer " + testKey,
		"User-Agent":    "solveruno-go/0.1.0",
		"Content-Type":  "application/json",
		"Accept":        "application/json",
	}
	for k, v := range wantHeaders {
		if got := r.Header.Get(k); got != v {
			t.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
	if !uuidV4.MatchString(r.Header.Get("Idempotency-Key")) {
		t.Errorf("Idempotency-Key %q is not a UUID v4", r.Header.Get("Idempotency-Key"))
	}
	const wantBody = `{"type":"turnstile","websiteURL":"https://example.com/login","websiteKey":"0x4AAAAAAAXXXXXXXXXXXXXX"}`
	if r.Body != wantBody {
		t.Errorf("body = %s\nwant   %s", r.Body, wantBody)
	}

	if _, err := c.Solve(context.Background(), turnstile, &SolveOptions{Wait: 30}); err != nil {
		t.Fatalf("Solve with wait: %v", err)
	}
	if q := m.requests()[1].RawQuery; q != "wait=30" {
		t.Errorf("query = %q, want wait=30", q)
	}
}

func TestSolveTaskFailed(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) { reply(w, 200, fixtureTaskFailed) })
	c := newTestClient(t, m)

	_, err := c.Solve(context.Background(), turnstile, nil)
	var tf *TaskFailedError
	if !errors.As(err, &tf) {
		t.Fatalf("want *TaskFailedError, got %v", err)
	}
	if tf.Code != CodeTaskTimeout || tf.Task == nil || tf.Task.ID != "0193a5b2-7c41-7e2a-9f3d-5b8c1e6a4d21" || tf.IdempotencyKey == "" {
		t.Fatalf("unexpected error %+v", tf)
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
}

func TestAuthError(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		replyError(w, 401, "KEY_INVALID", "The API key is not valid.", "req_test_1")
	})
	c := newTestClient(t, m)

	_, err := c.Solve(context.Background(), turnstile, nil)
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrAuthentication) {
		t.Fatalf("want authentication *APIError, got %v", err)
	}
	if ae.StatusCode != 401 || ae.Code != CodeKeyInvalid || ae.RequestID != "req_test_1" ||
		ae.Docs != "https://solver.uno/en/docs/errors#key_invalid" || len(ae.Body) == 0 {
		t.Fatalf("unexpected error fields %+v", ae)
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
	for _, s := range []string{err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err), fmt.Sprintf("%v %+v %#v", c, c, c)} {
		if strings.Contains(s, testKey) {
			t.Fatalf("API key leaked: %s", s)
		}
	}
	if want := "solveruno: 401 KEY_INVALID: The API key is not valid. (request req_test_1)"; err.Error() != want {
		t.Errorf("message = %q, want %q", err.Error(), want)
	}
}

func TestValidationError(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		reply(w, 400, `{"error":{"code":"VALIDATION_FAILED","message":"Invalid request.","requestId":"req_test_3",`+
			`"fields":[{"field":"websiteKey","message":"is required"}]}}`)
	})
	c := newTestClient(t, m)

	_, err := c.Solve(context.Background(), Raw("turnstile", map[string]any{"websiteURL": "https://example.com/login"}), nil)
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrValidation) {
		t.Fatalf("want validation *APIError, got %v", err)
	}
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "websiteKey" || ae.Fields[0].Message != "is required" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
}

func TestBalanceError(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		replyError(w, 402, "BALANCE_INSUFFICIENT", "Top up your balance.", "req_test_4")
	})
	c := newTestClient(t, m)

	_, err := c.Solve(context.Background(), turnstile, nil)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("want ErrInsufficientFunds, got %v", err)
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
}

func TestRateLimitRetryAfter(t *testing.T) {
	m := newMock(t, func(n int, w http.ResponseWriter, _ *http.Request) {
		if n == 0 {
			w.Header().Set("Retry-After", "1")
			replyError(w, 429, "RATE_LIMITED", "Slow down.", "req_test_5")
			return
		}
		reply(w, 200, fixtureTaskReady)
	})
	c := newTestClient(t, m)

	start := time.Now()
	if _, err := c.Solve(context.Background(), turnstile, nil); err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if elapsed := time.Since(start); elapsed < time.Second {
		t.Fatalf("retried after %v, want >= 1s", elapsed)
	}
	reqs := m.requests()
	if len(reqs) != 2 {
		t.Fatalf("got %d requests, want 2", len(reqs))
	}
	if reqs[0].Header.Get("Idempotency-Key") != reqs[1].Header.Get("Idempotency-Key") {
		t.Fatal("retry used a different Idempotency-Key")
	}
}

func TestDailyLimitNotRetried(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "1")
		replyError(w, 429, "DAILY_LIMIT_REACHED", "Daily limit reached.", "req_test_6")
	})
	c := newTestClient(t, m)

	_, err := c.Solve(context.Background(), turnstile, nil)
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrRateLimited) || ae.Code != CodeDailyLimitReached || ae.RetryAfter != time.Second {
		t.Fatalf("want daily-limit rate limit error, got %v", err)
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
}

func TestServerErrorExhausted(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		replyError(w, 500, "INTERNAL_ERROR", "Something broke.", "req_test_7")
	})
	c := newTestClient(t, m, WithMaxRetries(2))
	var delays []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { delays = append(delays, d); return nil }

	_, err := c.Solve(context.Background(), turnstile, nil)
	if !errors.Is(err, ErrServer) {
		t.Fatalf("want ErrServer, got %v", err)
	}
	if n := len(m.requests()); n != 3 {
		t.Fatalf("got %d requests, want 3", n)
	}
	// Backoff bases are 1 s and 2 s, each plus up to the same again in jitter.
	if len(delays) != 2 || delays[0] < time.Second || delays[0] > 2*time.Second || delays[1] < 2*time.Second || delays[1] > 4*time.Second {
		t.Fatalf("unexpected backoff delays %v", delays)
	}
}

func TestTimeout(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
		reply(w, 200, fixtureTaskReady)
	})
	c := newTestClient(t, m, WithTimeout(500*time.Millisecond), WithMaxRetries(0))

	start := time.Now()
	_, err := c.Solve(context.Background(), turnstile, nil)
	var ne *NetworkError
	if !errors.As(err, &ne) || !ne.Timeout || ne.IdempotencyKey == "" {
		t.Fatalf("want timeout *NetworkError, got %v", err)
	}
	if elapsed := time.Since(start); elapsed >= 2*time.Second {
		t.Fatalf("took %v, want < 2s", elapsed)
	}
}

func TestIdempotencyKeyReuse(t *testing.T) {
	m := newMock(t, func(n int, w http.ResponseWriter, r *http.Request) {
		if n == 0 {
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
			return
		}
		reply(w, 200, fixtureTaskReady)
	})
	c := newTestClient(t, m, WithTimeout(500*time.Millisecond))
	c.sleep = func(context.Context, time.Duration) error { return nil }

	if _, err := c.Solve(context.Background(), turnstile, nil); err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if _, err := c.Solve(context.Background(), turnstile, nil); err != nil {
		t.Fatalf("second Solve: %v", err)
	}
	if _, err := c.Solve(context.Background(), turnstile, &SolveOptions{IdempotencyKey: "order-42"}); err != nil {
		t.Fatalf("Solve with key: %v", err)
	}
	reqs := m.requests()
	if len(reqs) != 4 {
		t.Fatalf("got %d requests, want 4", len(reqs))
	}
	key := func(i int) string { return reqs[i].Header.Get("Idempotency-Key") }
	if key(0) == "" || key(0) != key(1) {
		t.Fatalf("retry keys differ: %q %q", key(0), key(1))
	}
	if key(2) == key(0) {
		t.Fatal("a new Solve call reused the previous key")
	}
	if key(3) != "order-42" {
		t.Fatalf("caller key sent as %q", key(3))
	}
}

func TestConnectionRefused(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	c, err := NewClient(WithAPIKey(testKey), WithBaseURL("http://"+addr), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Solve(context.Background(), turnstile, nil)
	var ne *NetworkError
	if !errors.As(err, &ne) || ne.Timeout {
		t.Fatalf("want non-timeout *NetworkError, got %v", err)
	}
}

func TestGetTask(t *testing.T) {
	const failedID = "0193a5b2-7c41-7e2a-9f3d-5b8c1e6a4d21"
	m := newMock(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/tasks/"+failedID {
			reply(w, 200, fixtureTaskFailed)
			return
		}
		replyError(w, 404, "TASK_NOT_FOUND", "No such task.", "req_test_8")
	})
	c := newTestClient(t, m)

	task, err := c.GetTask(context.Background(), failedID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if task.Status != StatusFailed || task.Error == nil || task.Error.Code != CodeTaskTimeout {
		t.Fatalf("unexpected task %+v", task)
	}
	_, err = c.GetTask(context.Background(), "00000000-0000-4000-8000-000000000000")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if r := m.requests()[0]; r.Method != http.MethodGet || r.Header.Get("Content-Type") != "" {
		t.Fatalf("unexpected GET request %+v", r)
	}
}

func TestReportTask(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	c := newTestClient(t, m)

	const id = "0193a5b2-7c41-7e2a-9f3d-5b8c1e6a4d20"
	if err := c.ReportTask(context.Background(), id, VerdictGood); err != nil {
		t.Fatalf("ReportTask: %v", err)
	}
	r := m.requests()[0]
	if r.Method != http.MethodPost || r.Path != "/v1/tasks/"+id+"/report" || r.Body != `{"verdict":"good"}` {
		t.Fatalf("unexpected request %s %s %s", r.Method, r.Path, r.Body)
	}
	if err := c.ReportTask(context.Background(), id, Verdict("bad")); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("want ErrConfiguration for an unknown verdict, got %v", err)
	}
}

func TestAccountAndPlans(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/balance":
			reply(w, 200, fixtureBalance)
		case "/v1/usage":
			reply(w, 200, fixtureUsage)
		case "/v1/public/plans":
			reply(w, 200, fixturePlans)
		default:
			reply(w, 404, `{}`)
		}
	})
	c := newTestClient(t, m)
	ctx := context.Background()

	b, err := c.GetBalance(ctx)
	if err != nil || b.BalanceMilliCents != 1250000 || b.BalanceUSD != "12.50" || b.Currency != "USD" {
		t.Fatalf("balance = %+v, %v", b, err)
	}

	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	u, err := c.GetUsage(ctx, from, to, GroupByType)
	if err != nil || len(u.Days) != 1 || u.Days[0].Type != TypeTurnstile || u.Days[0].Solved != 120 ||
		u.Days[0].Failed != 3 || u.Days[0].CostMilliCents != 12000 || u.Days[0].CostUSD != "0.12" || u.Days[0].Date != "" {
		t.Fatalf("usage = %+v, %v", u, err)
	}
	if q := m.requests()[1].RawQuery; q != "from=2026-11-01&to=2026-11-04&groupBy=type" {
		t.Fatalf("usage query = %q", q)
	}

	p, err := c.GetPublicPlans(ctx)
	if err != nil || len(p.Plans) != 1 {
		t.Fatalf("plans = %+v, %v", p, err)
	}
	plan := p.Plans[0]
	if plan.Kind != "unlimited" || plan.Period == nil || *plan.Period != "daily" || plan.RPSLimit != nil ||
		plan.DailySolveLimit != nil || plan.SolvesPerMinute == nil || *plan.SolvesPerMinute != 3500 ||
		len(plan.AllowedTypes) != 1 || plan.FinalPriceMilliCents != 15000000 || p.GeneratedAt.IsZero() {
		t.Fatalf("plan = %+v", plan)
	}
	if h := m.requests()[2].Header.Get("Authorization"); h != "" {
		t.Fatalf("plans request sent Authorization %q", h)
	}
}

func TestConfiguration(t *testing.T) {
	t.Setenv(EnvAPIKey, "  uno_test_from_env  ")
	c, err := NewClient()
	if err != nil || c.apiKey != "uno_test_from_env" || c.baseURL != DefaultBaseURL || c.timeout != DefaultTimeout || c.maxRetries != DefaultMaxRetries {
		t.Fatalf("env key: %v %v", c, err)
	}
	c, err = NewClient(WithAPIKey(testKey))
	if err != nil || c.apiKey != testKey {
		t.Fatalf("argument should win over env: %v", err)
	}

	t.Setenv(EnvAPIKey, "")
	if _, err := NewClient(WithAPIKey("   ")); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("want ErrConfiguration without a key, got %v", err)
	}

	for _, bad := range []string{"http://example.com", "ftp://127.0.0.1", "not a url", ""} {
		if _, err := NewClient(WithAPIKey(testKey), WithBaseURL(bad)); !errors.Is(err, ErrConfiguration) {
			t.Errorf("base URL %q accepted", bad)
		}
	}
	for _, good := range []string{"http://127.0.0.1:8080/", "http://localhost:9000", "http://[::1]:9000", "https://api.example.com/"} {
		c, err := NewClient(WithAPIKey(testKey), WithBaseURL(good))
		if err != nil || strings.HasSuffix(c.baseURL, "/") {
			t.Errorf("base URL %q: %v", good, err)
		}
	}
	if c, _ := NewClient(WithAPIKey(testKey), WithBaseURL("http://127.0.0.1:8080/")); c.baseURL != "http://127.0.0.1:8080" {
		t.Errorf("trailing slash kept: %q", c.baseURL)
	}

	// No request may be sent for invalid arguments: the client points at a closed port with no retries.
	c, err = NewClient(WithAPIKey(testKey), WithBaseURL("http://127.0.0.1:1"), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, o := range []SolveOptions{{Wait: -1}, {Wait: 121}, {IdempotencyKey: strings.Repeat("k", 129)}, {IdempotencyKey: "bad\nkey"}} {
		if _, err := c.Solve(ctx, turnstile, &o); !errors.Is(err, ErrConfiguration) {
			t.Errorf("options %+v: want ErrConfiguration, got %v", o, err)
		}
	}
	if _, err := c.Solve(ctx, Raw("", nil), nil); !errors.Is(err, ErrConfiguration) {
		t.Errorf("empty raw type: want ErrConfiguration, got %v", err)
	}
	if _, err := NewClient(WithAPIKey(testKey), WithMaxRetries(-1)); !errors.Is(err, ErrConfiguration) {
		t.Errorf("negative retries accepted")
	}
}

func TestNonJSONError(t *testing.T) {
	const page = "<html><body>502 Bad Gateway</body></html>"
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(502)
		_, _ = io.WriteString(w, page)
	})
	c := newTestClient(t, m, WithMaxRetries(0))

	_, err := c.GetBalance(context.Background())
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrServer) || ae.Code != "" || string(ae.Body) != page {
		t.Fatalf("want ServerError with raw body, got %v", err)
	}
}

func TestPlansUnavailable(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) { reply(w, 503, `{"error":"unavailable"}`) })
	c := newTestClient(t, m, WithMaxRetries(0))

	_, err := c.GetPublicPlans(context.Background())
	var ae *APIError
	if !errors.As(err, &ae) || !errors.Is(err, ErrServer) || ae.Code != "" || string(ae.Body) != `{"error":"unavailable"}` {
		t.Fatalf("want ServerError without code, got %v", err)
	}
}

func TestContextCancelDuringBackoff(t *testing.T) {
	m := newMock(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "5")
		replyError(w, 503, "MAINTENANCE", "Back soon.", "req_test_9")
	})
	c := newTestClient(t, m)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := c.Solve(ctx, turnstile, nil)
	var ne *NetworkError
	if !errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) {
		t.Fatalf("want wrapped context error, got %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("backoff sleep ignored the context")
	}
	if n := len(m.requests()); n != 1 {
		t.Fatalf("got %d requests, want 1", n)
	}
}
