package solveruno

import (
	"errors"
	"testing"
)

func TestBuilders(t *testing.T) {
	const (
		u  = "https://example.com/login"
		ua = "Mozilla/5.0"
		px = "http://user:pass@203.0.113.10:8080"
	)
	cases := []struct {
		req  TaskRequest
		typ  TaskType
		want string
	}{
		{RecaptchaV2{WebsiteURL: u, WebsiteKey: "k"}, TypeRecaptchaV2,
			`{"type":"recaptcha-v2","websiteURL":"https://example.com/login","websiteKey":"k"}`},
		{RecaptchaV2{WebsiteURL: u, WebsiteKey: "k", IsInvisible: Bool(true), DataS: "s", APIDomain: "recaptcha.net",
			EnterprisePayload: map[string]any{"s": "x"}}, TypeRecaptchaV2,
			`{"type":"recaptcha-v2","websiteURL":"https://example.com/login","websiteKey":"k","isInvisible":true,"enterprisePayload":{"s":"x"},"dataS":"s","apiDomain":"recaptcha.net"}`},
		{RecaptchaV3{WebsiteURL: u, WebsiteKey: "k", PageAction: "login", MinScore: Float(0.7)}, TypeRecaptchaV3,
			`{"type":"recaptcha-v3","websiteURL":"https://example.com/login","websiteKey":"k","pageAction":"login","minScore":0.7}`},
		{RecaptchaMobile{AppPackageName: "com.example.app", AppKey: "k", AppAction: "login"}, TypeRecaptchaMobile,
			`{"type":"recaptcha-mobile","appPackageName":"com.example.app","appKey":"k","appAction":"login"}`},
		{Hcaptcha{WebsiteURL: u, WebsiteKey: "k", IsEnterprise: Bool(false)}, TypeHcaptcha,
			`{"type":"hcaptcha","websiteURL":"https://example.com/login","websiteKey":"k","isEnterprise":false}`},
		{Turnstile{WebsiteURL: u, WebsiteKey: "k", Action: "login", CallbackURL: "https://example.com/hook?a=1&b=2"}, TypeTurnstile,
			`{"type":"turnstile","websiteURL":"https://example.com/login","websiteKey":"k","action":"login","callbackUrl":"https://example.com/hook?a=1&b=2"}`},
		{GeetestV3{WebsiteURL: u, GT: "g", Challenge: "c", GeetestAPIServerSubdomain: "api.example.com"}, TypeGeetestV3,
			`{"type":"geetest-v3","websiteURL":"https://example.com/login","gt":"g","challenge":"c","geetestApiServerSubdomain":"api.example.com"}`},
		{GeetestV4{WebsiteURL: u, CaptchaID: "id"}, TypeGeetestV4,
			`{"type":"geetest-v4","websiteURL":"https://example.com/login","captchaId":"id"}`},
		{Funcaptcha{WebsiteURL: u, WebsitePublicKey: "pk", FuncaptchaAPIJSSubdomain: "client-api.example.com"}, TypeFuncaptcha,
			`{"type":"funcaptcha","websiteURL":"https://example.com/login","websitePublicKey":"pk","funcaptchaApiJSSubdomain":"client-api.example.com"}`},
		{Datadome{WebsiteURL: u, CaptchaURL: "https://example.com/c", Proxy: px, UserAgent: ua}, TypeDatadome,
			`{"type":"datadome","websiteURL":"https://example.com/login","captchaUrl":"https://example.com/c","proxy":"http://user:pass@203.0.113.10:8080","userAgent":"Mozilla/5.0"}`},
		{CloudflareChallenge{WebsiteURL: u, Proxy: px, UserAgent: ua, Variant: "waf"}, TypeCloudflareChallenge,
			`{"type":"cloudflare-challenge","websiteURL":"https://example.com/login","proxy":"http://user:pass@203.0.113.10:8080","userAgent":"Mozilla/5.0","variant":"waf"}`},
		{AwsWaf{WebsiteURL: u, WebsiteKey: "k", IV: "iv", Context: "ctx"}, TypeAwsWaf,
			`{"type":"aws-waf","websiteURL":"https://example.com/login","websiteKey":"k","iv":"iv","context":"ctx"}`},
		{Mtcaptcha{WebsiteURL: u, WebsiteKey: "k"}, TypeMtcaptcha,
			`{"type":"mtcaptcha","websiteURL":"https://example.com/login","websiteKey":"k"}`},
		{Akamai{WebsiteURL: u, Proxy: px, UserAgent: ua, Version: "3"}, TypeAkamai,
			`{"type":"akamai","websiteURL":"https://example.com/login","proxy":"http://user:pass@203.0.113.10:8080","userAgent":"Mozilla/5.0","version":"3"}`},
		{Imperva{WebsiteURL: u, ScriptURL: "https://example.com/s", Cookies: "a=1", Proxy: px, Reese84Endpoint: "https://example.com/r"}, TypeImperva,
			`{"type":"imperva","websiteURL":"https://example.com/login","scriptUrl":"https://example.com/s","cookies":"a=1","proxy":"http://user:pass@203.0.113.10:8080","reese84Endpoint":"https://example.com/r"}`},
		{Kasada{WebsiteURL: u, Proxy: px, UserAgent: ua}, TypeKasada,
			`{"type":"kasada","websiteURL":"https://example.com/login","proxy":"http://user:pass@203.0.113.10:8080","userAgent":"Mozilla/5.0"}`},
		{ImageToText{Body: "aGk=", CaseSensitive: Bool(true), MinLength: Int(4)}, TypeImageToText,
			`{"type":"image-to-text","body":"aGk=","case":true,"minLength":4}`},
		{ImageToTextFromBytes([]byte("hi")), TypeImageToText,
			`{"type":"image-to-text","body":"aGk="}`},
		{Raw("turnstile", map[string]any{"websiteURL": u, "websiteKey": "k", "type": "ignored", "action": nil}), TypeTurnstile,
			`{"type":"turnstile","websiteKey":"k","websiteURL":"https://example.com/login"}`},
		{Raw("future-type", nil), TaskType("future-type"), `{"type":"future-type"}`},
	}
	seen := map[TaskType]bool{}
	for _, tc := range cases {
		if got := tc.req.TaskType(); got != tc.typ {
			t.Errorf("%T: type %q, want %q", tc.req, got, tc.typ)
		}
		body, err := encodeTask(tc.req)
		if err != nil {
			t.Errorf("%T: %v", tc.req, err)
			continue
		}
		if string(body) != tc.want {
			t.Errorf("%T:\n got  %s\n want %s", tc.req, body, tc.want)
		}
		seen[tc.typ] = true
	}
	for _, typ := range TaskTypes {
		if !seen[typ] {
			t.Errorf("no builder case for %s", typ)
		}
	}
	if _, err := encodeTask(nil); !errors.Is(err, ErrConfiguration) {
		t.Errorf("nil task: want ErrConfiguration, got %v", err)
	}
}

func TestSolutionAccessors(t *testing.T) {
	var nilSolution *Solution
	if nilSolution.Token() != "" || nilSolution.Cookies() != nil {
		t.Fatal("nil solution accessors must return zero values")
	}
	s := &Solution{}
	if err := s.UnmarshalJSON([]byte(`{"token":"t","userAgent":"ua","cookies":{"cf_clearance":"c"},"headers":{"x-kpsdk-ct":"h"},` +
		`"captcha_id":"i","lot_number":"l","pass_token":"p","gen_time":"g","captcha_output":"o","text":"abc","cookie":"d"}`)); err != nil {
		t.Fatal(err)
	}
	if s.Token() != "t" || s.UserAgent() != "ua" || s.Cookies()["cf_clearance"] != "c" || s.Headers()["x-kpsdk-ct"] != "h" ||
		s.CaptchaID() != "i" || s.LotNumber() != "l" || s.PassToken() != "p" || s.GenTime() != "g" ||
		s.CaptchaOutput() != "o" || s.Text() != "abc" || s.Cookie() != "d" || s.Challenge() != "" {
		t.Fatalf("accessors: %+v", s.Raw)
	}
}
