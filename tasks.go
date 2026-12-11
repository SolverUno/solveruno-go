package solveruno

import (
	"bytes"
	"encoding/base64"
)

// TaskRequest is a captcha task to solve: a type slug plus its parameters.
// The builders below implement it, and Raw builds one from a parameter map.
// A TaskRequest is encoded as a JSON object; its type is written first.
type TaskRequest interface {
	TaskType() TaskType
}

// RawTask is a task built from a type slug and a parameter map. Create it with Raw.
type RawTask struct {
	Type   string
	Params map[string]any
}

// Raw builds a task from a type slug and its wire parameters, for example
// solveruno.Raw("turnstile", map[string]any{"websiteURL": "...", "websiteKey": "..."}).
func Raw(taskType string, params map[string]any) RawTask {
	return RawTask{Type: taskType, Params: params}
}

// TaskType returns the slug.
func (r RawTask) TaskType() TaskType { return TaskType(r.Type) }

// Bool returns a pointer to v, for optional boolean parameters.
func Bool(v bool) *bool { return &v }

// Float returns a pointer to v, for optional number parameters.
func Float(v float64) *float64 { return &v }

// Int returns a pointer to v, for optional integer parameters.
func Int(v int) *int { return &v }

// encodeTask writes {"type": ..., <parameters>} with unset optionals omitted.
func encodeTask(req TaskRequest) ([]byte, error) {
	if req == nil {
		return nil, configErrorf("task is nil")
	}
	typ := req.TaskType()
	if typ == "" {
		return nil, configErrorf("task type is empty")
	}
	var params any = req
	if raw, ok := req.(RawTask); ok {
		m := make(map[string]any, len(raw.Params))
		for k, v := range raw.Params {
			if k != "type" && v != nil {
				m[k] = v
			}
		}
		params = m
	}
	fields, err := marshal(params)
	if err != nil {
		return nil, err
	}
	if len(fields) < 2 || fields[0] != '{' {
		return nil, configErrorf("task parameters must encode to a JSON object")
	}
	typeJSON, err := marshal(string(typ))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString(`{"type":`)
	buf.Write(typeJSON)
	if inner := fields[1 : len(fields)-1]; len(bytes.TrimSpace(inner)) > 0 {
		buf.WriteByte(',')
		buf.Write(inner)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// RecaptchaV2 solves reCAPTCHA v2 (checkbox or invisible). https://solver.uno/en/captcha/recaptcha-v2
type RecaptchaV2 struct {
	WebsiteURL        string         `json:"websiteURL"`
	WebsiteKey        string         `json:"websiteKey"`
	IsInvisible       *bool          `json:"isInvisible,omitempty"`
	IsEnterprise      *bool          `json:"isEnterprise,omitempty"`
	EnterprisePayload map[string]any `json:"enterprisePayload,omitempty"`
	DataS             string         `json:"dataS,omitempty"`
	APIDomain         string         `json:"apiDomain,omitempty"` // "google.com" or "recaptcha.net"
	Cookies           string         `json:"cookies,omitempty"`   // "a=1; b=2"
	Proxy             string         `json:"proxy,omitempty"`
	UserAgent         string         `json:"userAgent,omitempty"`
	CallbackURL       string         `json:"callbackUrl,omitempty"`
}

// TaskType returns "recaptcha-v2".
func (RecaptchaV2) TaskType() TaskType { return TypeRecaptchaV2 }

// RecaptchaV3 solves reCAPTCHA v3. https://solver.uno/en/captcha/recaptcha-v3
type RecaptchaV3 struct {
	WebsiteURL   string   `json:"websiteURL"`
	WebsiteKey   string   `json:"websiteKey"`
	PageAction   string   `json:"pageAction"`
	MinScore     *float64 `json:"minScore,omitempty"` // 0.1..0.9
	IsEnterprise *bool    `json:"isEnterprise,omitempty"`
	APIDomain    string   `json:"apiDomain,omitempty"`
	Cookies      string   `json:"cookies,omitempty"`
	Proxy        string   `json:"proxy,omitempty"`
	UserAgent    string   `json:"userAgent,omitempty"`
	CallbackURL  string   `json:"callbackUrl,omitempty"`
}

// TaskType returns "recaptcha-v3".
func (RecaptchaV3) TaskType() TaskType { return TypeRecaptchaV3 }

// RecaptchaMobile solves reCAPTCHA in Android and iOS apps. https://solver.uno/en/captcha/recaptcha-mobile
type RecaptchaMobile struct {
	AppPackageName string `json:"appPackageName"`
	AppKey         string `json:"appKey"`
	AppAction      string `json:"appAction"`
	AppDevice      string `json:"appDevice,omitempty"` // "android" or "ios"
	Proxy          string `json:"proxy,omitempty"`
	CallbackURL    string `json:"callbackUrl,omitempty"`
}

// TaskType returns "recaptcha-mobile".
func (RecaptchaMobile) TaskType() TaskType { return TypeRecaptchaMobile }

// Hcaptcha solves hCaptcha. https://solver.uno/en/captcha/hcaptcha
type Hcaptcha struct {
	WebsiteURL        string         `json:"websiteURL"`
	WebsiteKey        string         `json:"websiteKey"`
	IsInvisible       *bool          `json:"isInvisible,omitempty"`
	IsEnterprise      *bool          `json:"isEnterprise,omitempty"`
	EnterprisePayload map[string]any `json:"enterprisePayload,omitempty"`
	Proxy             string         `json:"proxy,omitempty"`
	UserAgent         string         `json:"userAgent,omitempty"`
	CallbackURL       string         `json:"callbackUrl,omitempty"`
}

// TaskType returns "hcaptcha".
func (Hcaptcha) TaskType() TaskType { return TypeHcaptcha }

// Turnstile solves Cloudflare Turnstile. https://solver.uno/en/captcha/turnstile
type Turnstile struct {
	WebsiteURL  string `json:"websiteURL"`
	WebsiteKey  string `json:"websiteKey"`
	Action      string `json:"action,omitempty"`
	Data        string `json:"data,omitempty"`
	PageData    string `json:"pageData,omitempty"`
	Proxy       string `json:"proxy,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "turnstile".
func (Turnstile) TaskType() TaskType { return TypeTurnstile }

// GeetestV3 solves GeeTest v3. https://solver.uno/en/captcha/geetest-v3
type GeetestV3 struct {
	WebsiteURL                string `json:"websiteURL"`
	GT                        string `json:"gt"`
	Challenge                 string `json:"challenge"`
	GeetestAPIServerSubdomain string `json:"geetestApiServerSubdomain,omitempty"`
	Proxy                     string `json:"proxy,omitempty"`
	UserAgent                 string `json:"userAgent,omitempty"`
	CallbackURL               string `json:"callbackUrl,omitempty"`
}

// TaskType returns "geetest-v3".
func (GeetestV3) TaskType() TaskType { return TypeGeetestV3 }

// GeetestV4 solves GeeTest v4. https://solver.uno/en/captcha/geetest-v4
type GeetestV4 struct {
	WebsiteURL  string `json:"websiteURL"`
	CaptchaID   string `json:"captchaId"`
	Proxy       string `json:"proxy,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "geetest-v4".
func (GeetestV4) TaskType() TaskType { return TypeGeetestV4 }

// Funcaptcha solves Arkose Labs FunCaptcha. https://solver.uno/en/captcha/funcaptcha
type Funcaptcha struct {
	WebsiteURL               string `json:"websiteURL"`
	WebsitePublicKey         string `json:"websitePublicKey"`
	FuncaptchaAPIJSSubdomain string `json:"funcaptchaApiJSSubdomain,omitempty"`
	Data                     string `json:"data,omitempty"` // a JSON string
	Proxy                    string `json:"proxy,omitempty"`
	UserAgent                string `json:"userAgent,omitempty"`
	CallbackURL              string `json:"callbackUrl,omitempty"`
}

// TaskType returns "funcaptcha".
func (Funcaptcha) TaskType() TaskType { return TypeFuncaptcha }

// Datadome solves a DataDome challenge. https://solver.uno/en/captcha/datadome
type Datadome struct {
	WebsiteURL  string `json:"websiteURL"`
	CaptchaURL  string `json:"captchaUrl"`
	Proxy       string `json:"proxy"`
	UserAgent   string `json:"userAgent"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "datadome".
func (Datadome) TaskType() TaskType { return TypeDatadome }

// CloudflareChallenge solves a Cloudflare challenge page. https://solver.uno/en/captcha/cloudflare-challenge
type CloudflareChallenge struct {
	WebsiteURL  string `json:"websiteURL"`
	Proxy       string `json:"proxy"`
	UserAgent   string `json:"userAgent"`
	Variant     string `json:"variant,omitempty"` // "waf", "interstitial", "uam" or "js"
	HTML        string `json:"html,omitempty"`
	Mode        string `json:"mode,omitempty"`       // "cookie" or "token"
	WebsiteKey  string `json:"websiteKey,omitempty"` // required when Mode is "token"
	PageAction  string `json:"pageAction,omitempty"`
	Data        string `json:"data,omitempty"`
	PageData    string `json:"pageData,omitempty"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "cloudflare-challenge".
func (CloudflareChallenge) TaskType() TaskType { return TypeCloudflareChallenge }

// AwsWaf solves an AWS WAF captcha. https://solver.uno/en/captcha/aws-waf
type AwsWaf struct {
	WebsiteURL      string `json:"websiteURL"`
	WebsiteKey      string `json:"websiteKey"`
	IV              string `json:"iv"`
	Context         string `json:"context"`
	ChallengeScript string `json:"challengeScript,omitempty"`
	CaptchaScript   string `json:"captchaScript,omitempty"`
	Proxy           string `json:"proxy,omitempty"`
	CallbackURL     string `json:"callbackUrl,omitempty"`
}

// TaskType returns "aws-waf".
func (AwsWaf) TaskType() TaskType { return TypeAwsWaf }

// Mtcaptcha solves MTCaptcha. https://solver.uno/en/captcha/mtcaptcha
type Mtcaptcha struct {
	WebsiteURL  string `json:"websiteURL"`
	WebsiteKey  string `json:"websiteKey"`
	Proxy       string `json:"proxy,omitempty"`
	UserAgent   string `json:"userAgent,omitempty"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "mtcaptcha".
func (Mtcaptcha) TaskType() TaskType { return TypeMtcaptcha }

// Akamai solves Akamai Bot Manager. https://solver.uno/en/captcha/akamai
type Akamai struct {
	WebsiteURL     string `json:"websiteURL"`
	Proxy          string `json:"proxy"`
	UserAgent      string `json:"userAgent"`
	ScriptURL      string `json:"scriptUrl,omitempty"`
	Cookies        string `json:"cookies,omitempty"`
	Version        string `json:"version,omitempty"` // "2" or "3"
	AcceptLanguage string `json:"acceptLanguage,omitempty"`
	CallbackURL    string `json:"callbackUrl,omitempty"`
}

// TaskType returns "akamai".
func (Akamai) TaskType() TaskType { return TypeAkamai }

// Imperva solves Imperva (Incapsula). https://solver.uno/en/captcha/imperva
type Imperva struct {
	WebsiteURL      string `json:"websiteURL"`
	ScriptURL       string `json:"scriptUrl"`
	Cookies         string `json:"cookies"`
	Proxy           string `json:"proxy"`
	Reese84Endpoint string `json:"reese84Endpoint,omitempty"`
	UserAgent       string `json:"userAgent,omitempty"`
	CallbackURL     string `json:"callbackUrl,omitempty"`
}

// TaskType returns "imperva".
func (Imperva) TaskType() TaskType { return TypeImperva }

// Kasada solves Kasada. https://solver.uno/en/captcha/kasada
type Kasada struct {
	WebsiteURL  string `json:"websiteURL"`
	Proxy       string `json:"proxy"`
	UserAgent   string `json:"userAgent"`
	ScriptURL   string `json:"scriptUrl,omitempty"`
	CallbackURL string `json:"callbackUrl,omitempty"`
}

// TaskType returns "kasada".
func (Kasada) TaskType() TaskType { return TypeKasada }

// ImageToText reads the text in an image captcha. https://solver.uno/en/captcha/image-to-text
type ImageToText struct {
	// Body is the Base64 PNG, JPEG or GIF without a data: prefix.
	Body          string `json:"body"`
	CaseSensitive *bool  `json:"case,omitempty"`
	MinLength     *int   `json:"minLength,omitempty"`
	MaxLength     *int   `json:"maxLength,omitempty"`
	Comment       string `json:"comment,omitempty"`
	CallbackURL   string `json:"callbackUrl,omitempty"`
}

// TaskType returns "image-to-text".
func (ImageToText) TaskType() TaskType { return TypeImageToText }

// ImageToTextFromBytes Base64-encodes raw image bytes into an ImageToText task.
func ImageToTextFromBytes(image []byte) ImageToText {
	return ImageToText{Body: base64.StdEncoding.EncodeToString(image)}
}
