package solveruno

import (
	"encoding/json"
	"math/rand/v2"
	"time"
)

// TaskType is a captcha type slug. Unknown values from the API are kept as they are.
type TaskType string

// The captcha types the API accepts.
const (
	TypeRecaptchaV2         TaskType = "recaptcha-v2"
	TypeRecaptchaV3         TaskType = "recaptcha-v3"
	TypeRecaptchaMobile     TaskType = "recaptcha-mobile"
	TypeHcaptcha            TaskType = "hcaptcha"
	TypeTurnstile           TaskType = "turnstile"
	TypeGeetestV3           TaskType = "geetest-v3"
	TypeGeetestV4           TaskType = "geetest-v4"
	TypeFuncaptcha          TaskType = "funcaptcha"
	TypeDatadome            TaskType = "datadome"
	TypeCloudflareChallenge TaskType = "cloudflare-challenge"
	TypeAwsWaf              TaskType = "aws-waf"
	TypeMtcaptcha           TaskType = "mtcaptcha"
	TypeAkamai              TaskType = "akamai"
	TypeImperva             TaskType = "imperva"
	TypeKasada              TaskType = "kasada"
	TypeImageToText         TaskType = "image-to-text"
)

// TaskTypes lists every captcha type in catalogue order.
var TaskTypes = [...]TaskType{
	TypeRecaptchaV2, TypeRecaptchaV3, TypeRecaptchaMobile, TypeHcaptcha, TypeTurnstile,
	TypeGeetestV3, TypeGeetestV4, TypeFuncaptcha, TypeDatadome, TypeCloudflareChallenge,
	TypeAwsWaf, TypeMtcaptcha, TypeAkamai, TypeImperva, TypeKasada, TypeImageToText,
}

// TaskStatus is the state of a task.
type TaskStatus string

// Task states.
const (
	StatusQueued  TaskStatus = "queued"
	StatusSolving TaskStatus = "solving"
	StatusReady   TaskStatus = "ready"
	StatusFailed  TaskStatus = "failed"
)

// Verdict reports whether the target site accepted a solution.
type Verdict string

// Report verdicts.
const (
	VerdictGood      Verdict = "good"
	VerdictIncorrect Verdict = "incorrect"
)

// UsageGroupBy selects how GetUsage groups its rows.
type UsageGroupBy string

// Usage groupings.
const (
	GroupByDay  UsageGroupBy = "day"
	GroupByType UsageGroupBy = "type"
	GroupByKey  UsageGroupBy = "key"
)

// Task is a captcha task.
type Task struct {
	ID         string       `json:"id"`
	Type       TaskType     `json:"type"`
	Status     TaskStatus   `json:"status"`
	Solution   *Solution    `json:"solution,omitempty"`
	Error      *ErrorDetail `json:"error,omitempty"`
	CreatedAt  time.Time    `json:"createdAt"`
	FinishedAt *time.Time   `json:"finishedAt,omitempty"`
	// CostMilliCents is the charge (1 USD = 100000); nil until ready, for failed tasks and for sandbox keys.
	CostMilliCents *int64 `json:"costMilliCents,omitempty"`
	CostUSD        string `json:"costUsd,omitempty"`
}

// Solution holds the result of a ready task. Its fields depend on the captcha type (and a
// sandbox key returns only a placeholder token), so it keeps the raw object and offers accessors
// that return the zero value when a field is absent. Accessors are safe on a nil *Solution.
type Solution struct {
	Raw map[string]any
}

// UnmarshalJSON keeps the raw object.
func (s *Solution) UnmarshalJSON(b []byte) error { return json.Unmarshal(b, &s.Raw) }

// MarshalJSON writes the raw object back.
func (s Solution) MarshalJSON() ([]byte, error) { return json.Marshal(s.Raw) }

func (s *Solution) str(key string) string {
	if s == nil {
		return ""
	}
	v, _ := s.Raw[key].(string)
	return v
}

func (s *Solution) strMap(key string) map[string]string {
	if s == nil {
		return nil
	}
	m, ok := s.Raw[key].(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if str, ok := v.(string); ok {
			out[k] = str
		}
	}
	return out
}

// Token is the response token (reCAPTCHA, hCaptcha, Turnstile, FunCaptcha, MTCaptcha, sandbox).
func (s *Solution) Token() string { return s.str("token") }

// UserAgent is the browser User-Agent to reuse with the same proxy.
func (s *Solution) UserAgent() string { return s.str("userAgent") }

// Challenge is the GeeTest v3 challenge.
func (s *Solution) Challenge() string { return s.str("challenge") }

// Validate is the GeeTest v3 validate value.
func (s *Solution) Validate() string { return s.str("validate") }

// Seccode is the GeeTest v3 seccode.
func (s *Solution) Seccode() string { return s.str("seccode") }

// CaptchaID is the GeeTest v4 captcha_id.
func (s *Solution) CaptchaID() string { return s.str("captcha_id") }

// LotNumber is the GeeTest v4 lot_number.
func (s *Solution) LotNumber() string { return s.str("lot_number") }

// PassToken is the GeeTest v4 pass_token.
func (s *Solution) PassToken() string { return s.str("pass_token") }

// GenTime is the GeeTest v4 gen_time.
func (s *Solution) GenTime() string { return s.str("gen_time") }

// CaptchaOutput is the GeeTest v4 captcha_output.
func (s *Solution) CaptchaOutput() string { return s.str("captcha_output") }

// Cookie is a single cookie value (DataDome, AWS WAF).
func (s *Solution) Cookie() string { return s.str("cookie") }

// Cookies maps cookie names to values (Cloudflare challenge, Akamai, Imperva, Kasada).
func (s *Solution) Cookies() map[string]string { return s.strMap("cookies") }

// Headers maps header names to values (Kasada).
func (s *Solution) Headers() map[string]string { return s.strMap("headers") }

// Text is the recognised text (image-to-text).
func (s *Solution) Text() string { return s.str("text") }

// ErrorDetail describes an error, inside a failed task or an error response.
type ErrorDetail struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	Docs      string       `json:"docs,omitempty"`
	RequestID string       `json:"requestId,omitempty"`
	Fields    []FieldError `json:"fields,omitempty"`
}

// FieldError names one invalid parameter.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Balance is the available balance after open reservations.
type Balance struct {
	// BalanceMilliCents: 1 cent = 1000, 1 USD = 100000.
	BalanceMilliCents int64  `json:"balanceMilliCents"`
	BalanceUSD        string `json:"balanceUsd"`
	Currency          string `json:"currency"`
}

// Usage is the activity for a date range.
type Usage struct {
	From string     `json:"from"`
	To   string     `json:"to"`
	Days []UsageRow `json:"days"`
}

// UsageRow is one group of activity. Date, Type and KeyID are set depending on the grouping.
type UsageRow struct {
	Date           string   `json:"date,omitempty"`
	Type           TaskType `json:"type,omitempty"`
	KeyID          string   `json:"keyId,omitempty"`
	Solved         int      `json:"solved"`
	Failed         int      `json:"failed"`
	CostMilliCents int64    `json:"costMilliCents"`
	CostUSD        string   `json:"costUsd"`
}

// PublicPlans is the public plan list.
type PublicPlans struct {
	Plans       []Plan    `json:"plans"`
	GeneratedAt time.Time `json:"generatedAt"`
}

// Plan is a public plan. Pointer fields are nil when the API sends null.
type Plan struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	Kind                 string  `json:"kind"`
	Period               *string `json:"period"`
	PriceMilliCents      int64   `json:"priceMilliCents"`
	PriceUSD             string  `json:"priceUsd"`
	DiscountPct          int     `json:"discountPct"`
	FinalPriceMilliCents int64   `json:"finalPriceMilliCents"`
	FinalPriceUSD        string  `json:"finalPriceUsd"`
	SolvesPerMinute      *int    `json:"solvesPerMinute"`
	ThreadLimit          *int    `json:"threadLimit"`
	RPSLimit             *int    `json:"rpsLimit"`
	DailySolveLimit      *int    `json:"dailySolveLimit"`
	IncludedSolves       int     `json:"includedSolves"`
	// AllowedTypes is nil when every type is allowed.
	AllowedTypes []TaskType `json:"allowedTypes"`
	Priority     int        `json:"priority"`
}

// jitter returns a uniform random duration in [0, d].
func jitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	return rand.N(d + 1)
}
