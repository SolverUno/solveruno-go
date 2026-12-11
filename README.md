# solver.uno Go SDK

Solve reCAPTCHA, hCaptcha, Turnstile, GeeTest and 12 more captcha types with one request.

[![CI](https://github.com/SolverUno/solveruno-go/actions/workflows/ci.yml/badge.svg)](https://github.com/SolverUno/solveruno-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-94DB08.svg)](LICENSE)
[![Go 1.22+](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](go.mod)

## What is solver.uno

[solver.uno](https://solver.uno) is a captcha solving API. One request solves one captcha: `POST /v1/solve` keeps the
connection open until the task is finished (up to 120 seconds), so there is no polling. You pay per solved task from a
prepaid balance; failed and timed-out tasks cost nothing, and `uno_test_` sandbox keys are free.

## Install

```bash
go get github.com/SolverUno/solveruno-go@v0.1.0
```

Requires Go 1.22 or newer. The module uses only the standard library (`net/http`, `context`).
A release on pkg.go.dev is planned; until then install from this repository.

## Quick start (sandbox)

```bash
export SOLVER_UNO_KEY=uno_test_...          # PowerShell: $env:SOLVER_UNO_KEY = "uno_test_..."
```

```go
client, err := solveruno.NewClient() // reads SOLVER_UNO_KEY
if err != nil {
	log.Fatal(err)
}
task, err := client.Solve(ctx, solveruno.Turnstile{
	WebsiteURL: "https://example.com/login",
	WebsiteKey: "0x4AAAAAAAXXXXXXXXXXXXXX",
}, nil)
if err != nil {
	log.Fatal(err)
}
fmt.Println(task.Solution.Token())
```

The same program is in [`examples/quickstart.go`](examples/quickstart.go): `go run examples/quickstart.go`.

A sandbox key is validated like a live key but never reaches a solver: after about a second it returns a `ready` task
whose `token` is a placeholder starting with `uno_test_`, for every captcha type, and it costs nothing. Switch to a
`uno_live_` key to solve for real; nothing else changes.

## Usage

Every method takes a `context.Context` first; cancelling it stops the request and any retry wait at once.
A `*Client` is safe for concurrent use and reuses connections.

```go
client, err := solveruno.NewClient(
	solveruno.WithAPIKey(os.Getenv("SOLVER_UNO_KEY")), // optional, SOLVER_UNO_KEY is the default
	solveruno.WithTimeout(130*time.Second),            // per HTTP attempt (default)
	solveruno.WithMaxRetries(3),                       // default; 0 disables retries
)
```

**Raw form.** Any type can be sent as a slug plus its wire parameters:

```go
task, err := client.Solve(ctx, solveruno.Raw("turnstile", map[string]any{
	"websiteURL": "https://example.com/login",
	"websiteKey": "0x4AAAAAAAXXXXXXXXXXXXXX",
}), nil)
```

**Wait and idempotency key.** `Wait` (1..120 s) is how long the server holds the request open. Every `Solve` call sends
an `Idempotency-Key`; pass your own to tie a solve to an order and reattach to the same task later without a second charge:

```go
task, err := client.Solve(ctx, req, &solveruno.SolveOptions{Wait: 60, IdempotencyKey: "order-42"})
```

**Reading the solution.** Fields depend on the type; accessors return `""` or `nil` when a field is absent, and
`task.Solution.Raw` holds the whole object.

```go
token := task.Solution.Token()         // reCAPTCHA, hCaptcha, Turnstile, FunCaptcha, MTCaptcha
cookies := task.Solution.Cookies()     // Cloudflare challenge, Akamai, Imperva: map[string]string
ua := task.Solution.UserAgent()        // reuse it with the same proxy
```

**Task, report, account.**

```go
task, err := client.GetTask(ctx, id)                                      // any status, failed included
err = client.ReportTask(ctx, task.ID, solveruno.VerdictIncorrect)        // or VerdictGood
balance, err := client.GetBalance(ctx)                                    // balance.BalanceUSD, BalanceMilliCents
usage, err := client.GetUsage(ctx, from, to, solveruno.GroupByType)      // UTC dates, at most 90 days
plans, err := client.GetPublicPlans(ctx)                                  // sent without the API key
```

Money is kept as integer milli-cents (1 USD = 100000) plus the USD string; never a float.

## Captcha types

| Type | Builder | Required parameters | Docs |
|---|---|---|---|
| `recaptcha-v2` | `RecaptchaV2` | `WebsiteURL`, `WebsiteKey` | [recaptcha-v2](https://solver.uno/en/captcha/recaptcha-v2) |
| `recaptcha-v3` | `RecaptchaV3` | `WebsiteURL`, `WebsiteKey`, `PageAction` | [recaptcha-v3](https://solver.uno/en/captcha/recaptcha-v3) |
| `recaptcha-mobile` (soon) | `RecaptchaMobile` | `AppPackageName`, `AppKey`, `AppAction` | [recaptcha-mobile](https://solver.uno/en/captcha/recaptcha-mobile) |
| `hcaptcha` | `Hcaptcha` | `WebsiteURL`, `WebsiteKey` | [hcaptcha](https://solver.uno/en/captcha/hcaptcha) |
| `turnstile` | `Turnstile` | `WebsiteURL`, `WebsiteKey` | [turnstile](https://solver.uno/en/captcha/turnstile) |
| `geetest-v3` | `GeetestV3` | `WebsiteURL`, `GT`, `Challenge` | [geetest-v3](https://solver.uno/en/captcha/geetest-v3) |
| `geetest-v4` | `GeetestV4` | `WebsiteURL`, `CaptchaID` | [geetest-v4](https://solver.uno/en/captcha/geetest-v4) |
| `funcaptcha` | `Funcaptcha` | `WebsiteURL`, `WebsitePublicKey` | [funcaptcha](https://solver.uno/en/captcha/funcaptcha) |
| `datadome` | `Datadome` | `WebsiteURL`, `CaptchaURL`, `Proxy`, `UserAgent` | [datadome](https://solver.uno/en/captcha/datadome) |
| `cloudflare-challenge` | `CloudflareChallenge` | `WebsiteURL`, `Proxy`, `UserAgent` | [cloudflare-challenge](https://solver.uno/en/captcha/cloudflare-challenge) |
| `aws-waf` | `AwsWaf` | `WebsiteURL`, `WebsiteKey`, `IV`, `Context` | [aws-waf](https://solver.uno/en/captcha/aws-waf) |
| `mtcaptcha` | `Mtcaptcha` | `WebsiteURL`, `WebsiteKey` | [mtcaptcha](https://solver.uno/en/captcha/mtcaptcha) |
| `akamai` (soon) | `Akamai` | `WebsiteURL`, `Proxy`, `UserAgent` | [akamai](https://solver.uno/en/captcha/akamai) |
| `imperva` (soon) | `Imperva` | `WebsiteURL`, `ScriptURL`, `Cookies`, `Proxy` | [imperva](https://solver.uno/en/captcha/imperva) |
| `kasada` (soon) | `Kasada` | `WebsiteURL`, `Proxy`, `UserAgent` | [kasada](https://solver.uno/en/captcha/kasada) |
| `image-to-text` | `ImageToText` | `Body` (Base64; or `ImageToTextFromBytes`) | [image-to-text](https://solver.uno/en/captcha/image-to-text) |

Types marked "soon" answer `TYPE_DISABLED` (403) until they are enabled; the builders are ready for that day.
Optional bools and numbers are pointers: `IsInvisible: solveruno.Bool(true)`, `MinScore: solveruno.Float(0.7)`,
`MinLength: solveruno.Int(4)`. Every type accepts `CallbackURL`; one example per type is in [`examples/`](examples).

These catalogue pages are variants of the types above:

| Page | Send as |
|---|---|
| [reCAPTCHA Enterprise](https://solver.uno/en/captcha/recaptcha-enterprise) | `RecaptchaV2` or `RecaptchaV3` with `IsEnterprise: solveruno.Bool(true)` |
| [hCaptcha Enterprise](https://solver.uno/en/captcha/hcaptcha-enterprise) | `Hcaptcha` with `IsEnterprise: solveruno.Bool(true)` |
| [Cloudflare WAF](https://solver.uno/en/captcha/cloudflare-waf) | `CloudflareChallenge` with `Variant: "waf"` |
| [Cloudflare Interstitial](https://solver.uno/en/captcha/cloudflare-interstitial) | `CloudflareChallenge` with `Variant: "interstitial"` |
| [Cloudflare UAM](https://solver.uno/en/captcha/cloudflare-uam) | `CloudflareChallenge` with `Variant: "uam"` |
| [Cloudflare JS challenge](https://solver.uno/en/captcha/cloudflare-js-challenge) | `CloudflareChallenge` with `Variant: "js"` |

## Errors

| Error | When | API codes |
|---|---|---|
| `ErrConfiguration` (wrapped) | missing key, bad base URL, bad `Wait`, bad idempotency key, bad verdict; nothing is sent | |
| `*APIError` | any non-2xx answer: `StatusCode`, `Code`, `Message`, `RequestID`, `Docs`, `Fields`, `RetryAfter`, `Body`, `IdempotencyKey` | |
| `*APIError` + `ErrValidation` | 400 | `VALIDATION_FAILED` |
| `*APIError` + `ErrAuthentication` | 401 | `KEY_INVALID`, `KEY_REVOKED`, `KEY_EXPIRED` |
| `*APIError` + `ErrInsufficientFunds` | 402 | `BALANCE_INSUFFICIENT`, `BUDGET_EXCEEDED` |
| `*APIError` + `ErrPermissionDenied` | 403 | `IP_NOT_ALLOWED`, `SCOPE_MISSING`, `TYPE_DISABLED` |
| `*APIError` + `ErrNotFound` | 404 | `TASK_NOT_FOUND` |
| `*APIError` + `ErrRateLimited` | 429 | `RATE_LIMITED`, `DAILY_LIMIT_REACHED` |
| `*APIError` + `ErrServer` | 5xx | `INTERNAL_ERROR`, `NO_PROVIDER`, `MAINTENANCE` |
| `*TaskFailedError` | `Solve` got a task that ended as `failed` (not charged): `Task`, `Code`, `Message`, `IdempotencyKey` | `TASK_TIMEOUT`, `NO_PROVIDER` |
| `*NetworkError` | DNS, connect, TLS, reset or timeout: `Err`, `Timeout`, `IdempotencyKey` | |

The class follows the HTTP status, so a code added later still lands in the right class. Use `errors.Is` for the
class and `errors.As` for the details. A cancelled context returns the context error, wrapped.

```go
task, err := client.Solve(ctx, req, nil)
var apiErr *solveruno.APIError
var failed *solveruno.TaskFailedError
var netErr *solveruno.NetworkError
switch {
case err == nil:
	fmt.Println(task.Solution.Token())
case errors.Is(err, solveruno.ErrAuthentication):
	fmt.Println("the API key was rejected")
case errors.Is(err, solveruno.ErrValidation) && errors.As(err, &apiErr):
	for _, f := range apiErr.Fields {
		fmt.Printf("%s: %s\n", f.Field, f.Message)
	}
case errors.Is(err, solveruno.ErrInsufficientFunds):
	fmt.Println("top up the balance")
case errors.As(err, &failed):
	fmt.Println("task failed, nothing charged:", failed.Code)
case errors.As(err, &netErr):
	fmt.Println("network problem, timeout:", netErr.Timeout, "retry with key", netErr.IdempotencyKey)
default:
	fmt.Println(err)
}
```

Error messages read `solveruno: <status> <code>: <message> (request <requestId>)` and never contain the API key.

## Retries and timeouts

- Retried: network errors (connect, DNS, TLS, reset, timeout), 429 `RATE_LIMITED`, and 500, 502, 503, 504.
- Not retried: 400, 401, 402, 403, 404, 429 `DAILY_LIMIT_REACHED` (it lasts until midnight UTC), and failed tasks.
- Backoff is 1, 2, 4, 8, 16 seconds plus random jitter of up to the same amount. A `Retry-After` header replaces the
  base delay; if it asks for more than 60 seconds the error is returned at once, with `RetryAfter` set.
- Up to 3 retries by default (4 attempts); `WithMaxRetries(0)` disables them.
- Each HTTP attempt has a 130 second limit (`WithTimeout`), enough for the longest `Wait` of 120 seconds.
- One `Solve` call sends the same `Idempotency-Key` on every attempt, so a retry never creates a second task or charge.
  The key is on every error returned by `Solve`; send it again within 24 hours to reattach to the same task.

## Links

- Website: https://solver.uno
- Documentation: https://solver.uno/en/docs
- API reference: https://solver.uno/en/docs/api
- OpenAPI: https://solver.uno/openapi.json
- Errors: https://solver.uno/en/docs/errors
- llms.txt: https://solver.uno/llms.txt
- llms-full.txt: https://solver.uno/llms-full.txt
- agents.md: https://solver.uno/agents.md
- Telegram: https://t.me/solveruno
- Pricing: https://solver.uno/en/pricing

## License

MIT, see [LICENSE](LICENSE).
