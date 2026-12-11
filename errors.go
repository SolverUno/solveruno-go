package solveruno

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Sentinels for the error classes. An *APIError matches the sentinel of its HTTP status,
// so errors.Is(err, solveruno.ErrInsufficientFunds) works while errors.As still gives the details.
var (
	ErrValidation        = errors.New("solveruno: validation failed")     // 400
	ErrAuthentication    = errors.New("solveruno: authentication failed") // 401
	ErrInsufficientFunds = errors.New("solveruno: insufficient funds")    // 402
	ErrPermissionDenied  = errors.New("solveruno: permission denied")     // 403
	ErrNotFound          = errors.New("solveruno: not found")             // 404
	ErrRateLimited       = errors.New("solveruno: rate limited")          // 429
	ErrServer            = errors.New("solveruno: server error")          // 5xx
	ErrConfiguration     = errors.New("solveruno: configuration error")   // raised before any request
)

// Stable error codes sent by the API. Code fields are plain strings, so new codes never break decoding.
const (
	CodeKeyInvalid          = "KEY_INVALID"
	CodeKeyRevoked          = "KEY_REVOKED"
	CodeKeyExpired          = "KEY_EXPIRED"
	CodeIPNotAllowed        = "IP_NOT_ALLOWED"
	CodeScopeMissing        = "SCOPE_MISSING"
	CodeRateLimited         = "RATE_LIMITED"
	CodeDailyLimitReached   = "DAILY_LIMIT_REACHED"
	CodeBudgetExceeded      = "BUDGET_EXCEEDED"
	CodeBalanceInsufficient = "BALANCE_INSUFFICIENT"
	CodeTypeDisabled        = "TYPE_DISABLED"
	CodeNoProvider          = "NO_PROVIDER"
	CodeValidationFailed    = "VALIDATION_FAILED"
	CodeTaskNotFound        = "TASK_NOT_FOUND"
	CodeTaskTimeout         = "TASK_TIMEOUT"
	CodeMaintenance         = "MAINTENANCE"
	CodeInternalError       = "INTERNAL_ERROR"
)

func configErrorf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrConfiguration, fmt.Sprintf(format, args...))
}

// APIError is any non-2xx answer from the API.
type APIError struct {
	StatusCode int
	// Code is the stable error code, empty when the body carried none (for example a proxy page).
	Code string
	// Message is for humans; do not parse it.
	Message   string
	RequestID string
	Docs      string
	// Fields lists the invalid parameters on VALIDATION_FAILED.
	Fields []FieldError
	// RetryAfter is the Retry-After header (429, 503); zero when absent.
	RetryAfter time.Duration
	// Body is the raw response body.
	Body []byte
	// IdempotencyKey is the key the failed Solve call used; repeat the call with it to reattach.
	IdempotencyKey string

	hasRetryAfter bool
}

func (e *APIError) Error() string {
	var b strings.Builder
	b.WriteString("solveruno: ")
	b.WriteString(strconv.Itoa(e.StatusCode))
	if e.Code != "" {
		b.WriteString(" " + e.Code)
	}
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	if msg != "" {
		b.WriteString(": " + msg)
	}
	if e.RequestID != "" {
		b.WriteString(" (request " + e.RequestID + ")")
	}
	return b.String()
}

// Is matches the class sentinel for the HTTP status.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrValidation:
		return e.StatusCode == http.StatusBadRequest
	case ErrAuthentication:
		return e.StatusCode == http.StatusUnauthorized
	case ErrInsufficientFunds:
		return e.StatusCode == http.StatusPaymentRequired
	case ErrPermissionDenied:
		return e.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return e.StatusCode >= 500 && e.StatusCode <= 599
	}
	return false
}

func newAPIError(res *response, idempotencyKey string) *APIError {
	e := &APIError{StatusCode: res.status, Body: res.body, IdempotencyKey: idempotencyKey}
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(res.body, &envelope) == nil && len(envelope.Error) > 0 {
		var d ErrorDetail
		if json.Unmarshal(envelope.Error, &d) == nil {
			e.Code, e.Message, e.Docs, e.RequestID, e.Fields = d.Code, d.Message, d.Docs, d.RequestID, d.Fields
		}
	}
	if e.RequestID == "" {
		e.RequestID = res.header.Get("X-Request-Id")
	}
	if s, err := strconv.Atoi(strings.TrimSpace(res.header.Get("Retry-After"))); err == nil && s >= 0 {
		e.RetryAfter, e.hasRetryAfter = time.Duration(s)*time.Second, true
	}
	return e
}

// TaskFailedError is returned by Solve when the task finished as failed. Nothing is charged
// and the call is not retried automatically.
type TaskFailedError struct {
	Task           *Task
	Code           string
	Message        string
	IdempotencyKey string
}

func (e *TaskFailedError) Error() string {
	s := "solveruno: task failed"
	if e.Task != nil && e.Task.ID != "" {
		s = "solveruno: task " + e.Task.ID + " failed"
	}
	if e.Code != "" {
		s += ": " + e.Code
	}
	if e.Message != "" {
		s += ": " + e.Message
	}
	return s
}

// NetworkError is a DNS, connect, TLS, reset or timeout failure.
type NetworkError struct {
	Err            error
	Timeout        bool
	IdempotencyKey string
}

func (e *NetworkError) Error() string {
	if e.Timeout {
		return "solveruno: request timed out: " + e.Err.Error()
	}
	return "solveruno: network error: " + e.Err.Error()
}

func (e *NetworkError) Unwrap() error { return e.Err }
