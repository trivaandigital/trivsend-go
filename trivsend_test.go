package trivsend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type call struct {
	Method, Path, RawQuery string
	Header                 http.Header
	Body                   map[string]any
	RawBody                string
}

// fake answers every request with status and body, and records it.
func fake(t *testing.T, status int, body string) (*Client, *[]call) {
	t.Helper()
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		c := call{Method: r.Method, Path: r.URL.EscapedPath(), RawQuery: r.URL.RawQuery, Header: r.Header.Clone(), RawBody: string(raw)}
		_ = json.Unmarshal(raw, &c.Body)
		calls = append(calls, c)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	c, err := New("ts_abc", WithBaseURL(srv.URL+"/"))
	if err != nil {
		t.Fatal(err)
	}
	return c, &calls
}

func TestSendPostsJSONWithKeyAndIdempotency(t *testing.T) {
	c, calls := fake(t, 200, `{"id":"e1"}`)
	exp := time.Date(2026, 11, 18, 10, 5, 0, 0, time.UTC)
	out, err := c.Emails.Send(context.Background(), &SendEmailRequest{
		From: "Acme <a@x.test>", To: []string{"b@y.test"}, Subject: "s", Text: "t",
		Priority: PriorityHigh, ExpiresAt: &exp, Tags: []Tag{{Name: "category", Value: "otp"}},
	}, WithIdempotencyKey("k1"))
	if err != nil || out.ID != "e1" {
		t.Fatalf("got %v, %v", out, err)
	}
	got := (*calls)[0]
	if got.Method != "POST" || got.Path != "/emails" {
		t.Errorf("request %s %s", got.Method, got.Path)
	}
	if got.Header.Get("Authorization") != "Bearer ts_abc" || got.Header.Get("Idempotency-Key") != "k1" {
		t.Errorf("headers %v", got.Header)
	}
	if !strings.HasPrefix(got.Header.Get("User-Agent"), "trivsend-go/") || got.Header.Get("Content-Type") != "application/json" {
		t.Errorf("headers %v", got.Header)
	}
	if got.Body["expires_at"] != "2026-11-18T10:05:00Z" || got.Body["priority"] != "high" {
		t.Errorf("body %v", got.Body)
	}
	// Empty optional fields are left out, so the API's defaults apply.
	for _, k := range []string{"html", "cc", "scheduled_at", "template", "attachments"} {
		if _, ok := got.Body[k]; ok {
			t.Errorf("%s should be omitted: %s", k, got.RawBody)
		}
	}
}

func TestPathsAndQueries(t *testing.T) {
	c, calls := fake(t, 200, `{"object":"list","data":[],"has_more":false}`)
	ctx := context.Background()
	if _, err := c.Emails.List(ctx, url.Values{"limit": {"10"}, "recipient": {"a@b.test"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Suppressions.Get(ctx, "a+b@x.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Templates.AddFromGallery(ctx, "otp", "login-code"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Domains.Create(ctx, "notify.acme.com", Object{"name": "ignored", "click_tracking": true}); err != nil {
		t.Fatal(err)
	}
	cs := *calls
	if cs[0].Path != "/emails" || cs[0].RawQuery != "limit=10&recipient=a%40b.test" {
		t.Errorf("list: %s?%s", cs[0].Path, cs[0].RawQuery)
	}
	if cs[1].Path != "/suppressions/a%2Bb%40x.test" {
		t.Errorf("suppression path %s", cs[1].Path)
	}
	if cs[2].Path != "/templates/gallery/otp" || cs[2].Body["alias"] != "login-code" {
		t.Errorf("gallery %s %v", cs[2].Path, cs[2].Body)
	}
	// The name argument wins over a "name" in fields.
	if cs[3].Body["name"] != "notify.acme.com" || cs[3].Body["click_tracking"] != true {
		t.Errorf("domain body %v", cs[3].Body)
	}
}

func TestGetDecodesTheEmail(t *testing.T) {
	c, _ := fake(t, 200, `{"object":"email","id":"e1","from":"a@x.test","to":["b@y.test"],"status":"sent","last_event":"sent","test":false,"priority":"normal","expires_at":null,"created_at":"2026-12-15T10:00:00.000Z","sent_at":"2026-12-15T10:00:02.000Z","tags":[{"name":"category","value":"otp"}],"new_field":"ignored"}`)
	e, err := c.Emails.Get(context.Background(), "e1")
	if err != nil {
		t.Fatal(err)
	}
	if e.LastEvent != "sent" || e.SentAt == nil || e.ExpiresAt != nil || e.Tags[0].Value != "otp" || e.CreatedAt.Year() != 2026 {
		t.Errorf("email %+v", e)
	}
}

func TestStatusesAndBatch(t *testing.T) {
	c, calls := fake(t, 200, `{"object":"list","data":[{"object":"email_status","id":"e1","status":"bounced","last_event":"bounced","test":false,"created_at":"2026-12-14T10:00:00.000Z","sent_at":null,"advice":{"code":"address_not_found"}}]}`)
	st, err := c.Emails.Statuses(context.Background(), []string{"e1", "e2"})
	if err != nil || len(st) != 1 || st[0].Status != "bounced" || st[0].Advice["code"] != "address_not_found" {
		t.Fatalf("statuses %+v %v", st, err)
	}
	if got := (*calls)[0]; got.Path != "/emails/status" || len(got.Body["ids"].([]any)) != 2 {
		t.Errorf("request %s %v", got.Path, got.Body)
	}

	b, calls2 := fake(t, 200, `{"data":[{"id":"e1"},{"id":"e2"}]}`)
	out, err := b.Batch.Send(context.Background(), []SendEmailRequest{{To: []string{"a@x.test"}}, {To: []string{"b@x.test"}}})
	if err != nil || len(out.Data) != 2 || out.Data[1].ID != "e2" {
		t.Fatalf("batch %+v %v", out, err)
	}
	if !strings.HasPrefix((*calls2)[0].RawBody, "[") {
		t.Errorf("batch body should be an array: %s", (*calls2)[0].RawBody)
	}
}

func TestAPIErrors(t *testing.T) {
	c, _ := fake(t, 422, `{"statusCode":422,"name":"validation_error","message":"to: Required"}`)
	_, err := c.Emails.Send(context.Background(), &SendEmailRequest{})
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Name != "validation_error" || apiErr.StatusCode != 422 || apiErr.Message != "to: Required" {
		t.Fatalf("error %#v", err)
	}

	c2, _ := fake(t, 502, `Bad gateway`)
	_, err = c2.Usage(context.Background())
	if !errors.As(err, &apiErr) || apiErr.Name != "application_error" || apiErr.StatusCode != 502 || apiErr.Message != "Bad gateway" {
		t.Fatalf("error %#v", err)
	}
}

func TestUnreachable(t *testing.T) {
	c, _ := New("ts_abc", WithBaseURL("http://127.0.0.1:1"), WithTimeout(2*time.Second))
	_, err := c.Usage(context.Background())
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Name != "application_error" || apiErr.StatusCode != 0 {
		t.Fatalf("error %#v", err)
	}
}

func TestKeyFromEnvironment(t *testing.T) {
	t.Setenv("TRIVSEND_API_KEY", "")
	if _, err := New(""); err == nil {
		t.Fatal("expected an error without a key")
	}
	t.Setenv("TRIVSEND_API_KEY", "ts_env")
	t.Setenv("TRIVSEND_BASE_URL", "https://api.example.test/")
	c, err := New("")
	if err != nil || c.apiKey != "ts_env" || c.baseURL != "https://api.example.test" {
		t.Fatalf("client %+v %v", c, err)
	}
}

// Signed by TrivSend's own signer (src/webhooks/signing.ts), so the two must agree.
const (
	vectorSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
	vectorBody   = `{"type":"email.delivered","created_at":"2026-12-15T10:00:00.000Z","data":{"email_id":"3f2a1c9e-0000-4000-8000-000000000001"}}`
	vectorSig    = "v1,4TBbUr6Ha93SqaQTfnMny7A2D+I+W/f1MAMFXji2kys="
	vectorTS     = 1797328800
)

func vectorHeaders(prefix string) http.Header {
	h := http.Header{}
	h.Set(prefix+"-id", "msg_2Pqx")
	h.Set(prefix+"-timestamp", "1797328800")
	h.Set(prefix+"-signature", "v1,bm90LXRoaXM= "+vectorSig)
	return h
}

func TestVerifyWebhook(t *testing.T) {
	at := time.Unix(vectorTS, 0).Add(time.Minute)
	for _, prefix := range []string{"webhook", "svix", "Webhook"} {
		ev, err := verifyWebhookAt([]byte(vectorBody), vectorHeaders(prefix), vectorSecret, DefaultWebhookTolerance, at)
		if err != nil || ev.Type != "email.delivered" || !strings.Contains(string(ev.Data), "3f2a1c9e") {
			t.Fatalf("%s: %+v %v", prefix, ev, err)
		}
	}

	bad := []struct {
		name    string
		body    string
		headers http.Header
		now     time.Time
	}{
		{"tampered body", strings.Replace(vectorBody, "delivered", "bounced", 1), vectorHeaders("webhook"), at},
		{"too old", vectorBody, vectorHeaders("webhook"), time.Unix(vectorTS, 0).Add(6 * time.Minute)},
		{"from the future", vectorBody, vectorHeaders("webhook"), time.Unix(vectorTS, 0).Add(-6 * time.Minute)},
		{"no headers", vectorBody, http.Header{}, at},
	}
	for _, b := range bad {
		if _, err := verifyWebhookAt([]byte(b.body), b.headers, vectorSecret, DefaultWebhookTolerance, b.now); !errors.Is(err, ErrInvalidWebhook) {
			t.Errorf("%s: want ErrInvalidWebhook, got %v", b.name, err)
		}
	}
	if _, err := verifyWebhookAt([]byte(vectorBody), vectorHeaders("webhook"), "whsec_c2VjcmV0", DefaultWebhookTolerance, at); !errors.Is(err, ErrInvalidWebhook) {
		t.Errorf("wrong secret: %v", err)
	}
}
