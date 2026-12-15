package trivsend

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Tag labels an email for search, stats and webhooks. Names and values: ASCII letters,
// digits, _ and -.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Attachment is a file sent with the email: Content (base64) or Path (an http(s) URL that
// TrivSend fetches when it accepts the email), not both.
type Attachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content,omitempty"`
	Path        string `json:"path,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
}

// TemplateRef sends a hosted template (by id or alias) with its variables.
type TemplateRef struct {
	ID        string         `json:"id"`
	Variables map[string]any `json:"variables,omitempty"`
}

// Priority is the order in the delivery queue: PriorityHigh for sign-in codes and password
// resets, PriorityLow for bulk work.
type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityNormal Priority = "normal"
	PriorityLow    Priority = "low"
)

// SendEmailRequest is the body of POST /emails. Field names follow the API.
type SendEmailRequest struct {
	From        string            `json:"from,omitempty"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Bcc         []string          `json:"bcc,omitempty"`
	ReplyTo     []string          `json:"reply_to,omitempty"`
	Subject     string            `json:"subject,omitempty"`
	HTML        string            `json:"html,omitempty"`
	Text        string            `json:"text,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Tags        []Tag             `json:"tags,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	Template    *TemplateRef      `json:"template,omitempty"`
	Priority    Priority          `json:"priority,omitempty"`
	// ScheduledAt: RFC 3339, or natural language such as "in 1 hour".
	ScheduledAt string `json:"scheduled_at,omitempty"`
	// ExpiresAt: never sent after this time (RFC 3339); you get email.failed with expired: true instead.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// SendEmailResponse is what POST /emails returns.
type SendEmailResponse struct {
	ID string `json:"id"`
}

// Email is an email in the log (GET /emails/{id}).
type Email struct {
	Object      string     `json:"object"`
	ID          string     `json:"id"`
	From        string     `json:"from"`
	To          []string   `json:"to"`
	Cc          []string   `json:"cc"`
	Bcc         []string   `json:"bcc"`
	ReplyTo     []string   `json:"reply_to"`
	Subject     string     `json:"subject"`
	HTML        *string    `json:"html"`
	Text        *string    `json:"text"`
	Tags        []Tag      `json:"tags"`
	Status      string     `json:"status"`
	LastEvent   string     `json:"last_event"`
	MessageID   *string    `json:"message_id"`
	TemplateID  *string    `json:"template_id"`
	Test        bool       `json:"test"`
	Priority    Priority   `json:"priority"`
	ExpiresAt   *time.Time `json:"expires_at"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	CreatedAt   time.Time  `json:"created_at"`
	SentAt      *time.Time `json:"sent_at"`
}

// EmailStatus is one entry of POST /emails/status: no addresses or content, so a
// sending-access key may read it.
type EmailStatus struct {
	ID        string     `json:"id"`
	Status    string     `json:"status"`
	LastEvent string     `json:"last_event"`
	Test      bool       `json:"test"`
	CreatedAt time.Time  `json:"created_at"`
	SentAt    *time.Time `json:"sent_at"`
	Advice    Object     `json:"advice"`
}

// List is a page of results.
type List[T any] struct {
	Object  string `json:"object"`
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
}

// EmailsService sends and looks up emails.
type EmailsService struct{ c *Client }

// Send sends one email. Pass WithIdempotencyKey to make a retry safe.
func (s *EmailsService) Send(ctx context.Context, req *SendEmailRequest, opts ...RequestOption) (*SendEmailResponse, error) {
	var out SendEmailResponse
	if err := s.c.Do(ctx, http.MethodPost, "/emails", nil, req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Check runs the pre-send check: what would hurt this email, without sending it.
func (s *EmailsService) Check(ctx context.Context, req *SendEmailRequest) (Object, error) {
	var out Object
	return out, s.c.Do(ctx, http.MethodPost, "/emails/check", nil, req, &out)
}

// Get returns one email.
func (s *EmailsService) Get(ctx context.Context, id string) (*Email, error) {
	var out Email
	if err := s.c.Do(ctx, http.MethodGet, "/emails/"+seg(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Events returns an email's delivery history, oldest first.
func (s *EmailsService) Events(ctx context.Context, id string) (Object, error) {
	var out Object
	return out, s.c.Do(ctx, http.MethodGet, "/emails/"+seg(id)+"/events", nil, nil, &out)
}

// List searches the log (limit, after, recipient, status, tag, from, to... see the API docs).
func (s *EmailsService) List(ctx context.Context, query url.Values) (*List[Email], error) {
	var out List[Email]
	if err := s.c.Do(ctx, http.MethodGet, "/emails", query, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Statuses returns the status of up to 100 emails at once; unknown ids are left out.
func (s *EmailsService) Statuses(ctx context.Context, ids []string) ([]EmailStatus, error) {
	var out struct {
		Data []EmailStatus `json:"data"`
	}
	if err := s.c.Do(ctx, http.MethodPost, "/emails/status", nil, map[string]any{"ids": ids}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Reschedule moves a scheduled email.
func (s *EmailsService) Reschedule(ctx context.Context, id, scheduledAt string) (Object, error) {
	var out Object
	return out, s.c.Do(ctx, http.MethodPatch, "/emails/"+seg(id), nil, map[string]string{"scheduled_at": scheduledAt}, &out)
}

// Cancel cancels a scheduled or queued email.
func (s *EmailsService) Cancel(ctx context.Context, id string) (Object, error) {
	var out Object
	return out, s.c.Do(ctx, http.MethodPost, "/emails/"+seg(id)+"/cancel", nil, Object{}, &out)
}

// BatchService sends up to 100 emails in one request.
type BatchService struct{ c *Client }

// Send sends the emails; the answer lists their ids in the same order.
func (s *BatchService) Send(ctx context.Context, emails []SendEmailRequest, opts ...RequestOption) (*List[SendEmailResponse], error) {
	var out List[SendEmailResponse]
	if err := s.c.Do(ctx, http.MethodPost, "/emails/batch", nil, emails, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
