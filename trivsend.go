// Package trivsend is the Go SDK for TrivSend (https://trivsend.com): transactional and
// marketing email, run from India. It has no dependencies outside the standard library.
//
//	client, err := trivsend.New("ts_...") // or "" to read TRIVSEND_API_KEY
//	sent, err := client.Emails.Send(ctx, &trivsend.SendEmailRequest{
//		From:    "Acme <noreply@notify.acme.com>",
//		To:      []string{"asha@example.com"},
//		Subject: "Your code: 482913",
//		Text:    "Your code is 482913. It expires in 5 minutes.",
//	})
//
// Errors from the API are *Error values with the API's error name, so callers can branch on
// errors.As(err, &apiErr) && apiErr.Name == "rate_limit_exceeded".
package trivsend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Version is the SDK version, sent in the User-Agent header.
const Version = "1.0.0"

// DefaultBaseURL is TrivSend's API.
const DefaultBaseURL = "https://api.trivsend.com"

// Object is a JSON object as the API returns it, for the endpoints without their own type.
type Object = map[string]any

// Error is an error answer from the API. StatusCode is 0 when TrivSend couldn't be reached.
type Error struct {
	Name       string `json:"name"`
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
}

func (e *Error) Error() string { return e.Name + ": " + e.Message }

// Client talks to the TrivSend API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	Emails       *EmailsService
	Batch        *BatchService
	Domains      *DomainsService
	APIKeys      *APIKeysService
	Templates    *TemplatesService
	Contacts     *ContactsService
	Suppressions *SuppressionsService
	Webhooks     *WebhooksService
	Validations  *ValidationsService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL points the client at another API address (TRIVSEND_BASE_URL works too).
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// WithHTTPClient uses your own *http.Client (proxies, tracing, timeouts).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.httpClient = h } }

// WithTimeout sets the timeout of the default HTTP client (30 seconds unless set).
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient = &http.Client{Timeout: d} }
}

// New returns a client for the API key, or for TRIVSEND_API_KEY when apiKey is empty.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		apiKey = os.Getenv("TRIVSEND_API_KEY")
	}
	if apiKey == "" {
		return nil, errors.New(`trivsend: missing API key; pass it to trivsend.New("ts_...") or set TRIVSEND_API_KEY`)
	}
	c := &Client{apiKey: apiKey, baseURL: DefaultBaseURL, httpClient: &http.Client{Timeout: 30 * time.Second}}
	if env := os.Getenv("TRIVSEND_BASE_URL"); env != "" {
		c.baseURL = strings.TrimRight(env, "/")
	}
	for _, o := range opts {
		o(c)
	}
	c.Emails = &EmailsService{c}
	c.Batch = &BatchService{c}
	c.Domains = &DomainsService{c}
	c.APIKeys = &APIKeysService{c}
	c.Templates = &TemplatesService{c}
	c.Contacts = &ContactsService{c}
	c.Suppressions = &SuppressionsService{c}
	c.Webhooks = &WebhooksService{c}
	c.Validations = &ValidationsService{c}
	return c, nil
}

// RequestOption changes one request.
type RequestOption func(*http.Request)

// WithIdempotencyKey makes a retried send safe: the same key returns the first email instead of
// sending again, even with another recipient. Use your own ID for the event ("otp-" plus the
// sign-in attempt's ID), never the code itself: codes repeat between people.
func WithIdempotencyKey(key string) RequestOption {
	return func(r *http.Request) { r.Header.Set("Idempotency-Key", key) }
}

// Do calls any endpoint, for what the helpers don't cover yet. body (if not nil) is sent as
// JSON; the answer is decoded into out (if not nil).
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body, out any, opts ...RequestOption) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("trivsend: encoding the request: %w", err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return fmt.Errorf("trivsend: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "trivsend-go/"+Version)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, o := range opts {
		o(req)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return &Error{Name: "application_error", Message: "Couldn't reach TrivSend: " + err.Error()}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return &Error{Name: "application_error", Message: "Couldn't read TrivSend's answer: " + err.Error(), StatusCode: res.StatusCode}
	}
	if res.StatusCode >= 400 {
		apiErr := &Error{StatusCode: res.StatusCode}
		if json.Unmarshal(raw, apiErr) != nil || apiErr.Name == "" {
			apiErr.Name = "application_error"
		}
		apiErr.StatusCode = res.StatusCode
		if apiErr.Message == "" {
			apiErr.Message = strings.TrimSpace(string(raw))
			if len(apiErr.Message) > 200 {
				apiErr.Message = apiErr.Message[:200]
			}
			if apiErr.Message == "" {
				apiErr.Message = fmt.Sprintf("HTTP %d", res.StatusCode)
			}
		}
		return apiErr
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("trivsend: decoding the answer: %w", err)
	}
	return nil
}

// Usage returns this month's usage against the plan.
func (c *Client) Usage(ctx context.Context) (Object, error) {
	var out Object
	return out, c.Do(ctx, http.MethodGet, "/usage", nil, nil, &out)
}

// Stats returns sending statistics; see the API docs for the query parameters.
func (c *Client) Stats(ctx context.Context, query url.Values) (Object, error) {
	var out Object
	return out, c.Do(ctx, http.MethodGet, "/stats", query, nil, &out)
}

// seg escapes one path segment the way the other SDKs do (a+b@x.test -> a%2Bb%40x.test).
func seg(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
