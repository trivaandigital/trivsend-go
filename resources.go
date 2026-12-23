package trivsend

import (
	"context"
	"net/http"
	"net/url"
)

// The resources below answer with the API's JSON as an Object (map[string]any); field names
// are the API's own (https://trivsend.com/docs/).

func (c *Client) object(ctx context.Context, method, path string, query url.Values, body any) (Object, error) {
	var out Object
	if err := c.Do(ctx, method, path, query, body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func merge(base Object, fields Object) Object {
	out := Object{}
	for k, v := range fields {
		out[k] = v
	}
	for k, v := range base {
		out[k] = v
	}
	return out
}

// DomainsService manages sending domains.
type DomainsService struct{ c *Client }

// Create adds a domain. The API reads only the name here; set open_tracking, click_tracking and
// the other settings with Update.
func (s *DomainsService) Create(ctx context.Context, name string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/domains", nil, merge(Object{"name": name}, fields))
}
func (s *DomainsService) Get(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/domains/"+seg(id), nil, nil)
}
func (s *DomainsService) List(ctx context.Context, query url.Values) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/domains", query, nil)
}
func (s *DomainsService) Verify(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/domains/"+seg(id)+"/verify", nil, Object{})
}
func (s *DomainsService) Update(ctx context.Context, id string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPatch, "/domains/"+seg(id), nil, fields)
}
func (s *DomainsService) Remove(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/domains/"+seg(id), nil, nil)
}

// APIKeysService manages API keys (full-access keys only).
type APIKeysService struct{ c *Client }

// Create makes a key; fields may hold permission, domain_id, allowed_ips. The token is only
// in this answer.
func (s *APIKeysService) Create(ctx context.Context, name string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/api-keys", nil, merge(Object{"name": name}, fields))
}
func (s *APIKeysService) List(ctx context.Context, query url.Values) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/api-keys", query, nil)
}
func (s *APIKeysService) Update(ctx context.Context, id string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPatch, "/api-keys/"+seg(id), nil, fields)
}
func (s *APIKeysService) Remove(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/api-keys/"+seg(id), nil, nil)
}

// TemplatesService manages hosted templates, by id or alias.
type TemplatesService struct{ c *Client }

func (s *TemplatesService) Create(ctx context.Context, template Object) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/templates", nil, template)
}
func (s *TemplatesService) Get(ctx context.Context, idOrAlias string) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/templates/"+seg(idOrAlias), nil, nil)
}
func (s *TemplatesService) List(ctx context.Context, query url.Values) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/templates", query, nil)
}
func (s *TemplatesService) Update(ctx context.Context, idOrAlias string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPatch, "/templates/"+seg(idOrAlias), nil, fields)
}
func (s *TemplatesService) Publish(ctx context.Context, idOrAlias string) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/templates/"+seg(idOrAlias)+"/publish", nil, Object{})
}
func (s *TemplatesService) Remove(ctx context.Context, idOrAlias string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/templates/"+seg(idOrAlias), nil, nil)
}

// Gallery lists the ready-made templates (OTP, password reset, receipt...).
func (s *TemplatesService) Gallery(ctx context.Context) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/templates/gallery", nil, nil)
}

// AddFromGallery copies a gallery template into the account, optionally with an alias.
func (s *TemplatesService) AddFromGallery(ctx context.Context, galleryID, alias string) (Object, error) {
	body := Object{}
	if alias != "" {
		body["alias"] = alias
	}
	return s.c.object(ctx, http.MethodPost, "/templates/gallery/"+seg(galleryID), nil, body)
}

// ContactsService manages marketing contacts, by id or email address.
type ContactsService struct{ c *Client }

func (s *ContactsService) Create(ctx context.Context, contact Object) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/contacts", nil, contact)
}
func (s *ContactsService) Get(ctx context.Context, idOrEmail string) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/contacts/"+seg(idOrEmail), nil, nil)
}
func (s *ContactsService) List(ctx context.Context, query url.Values) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/contacts", query, nil)
}
func (s *ContactsService) Update(ctx context.Context, idOrEmail string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPatch, "/contacts/"+seg(idOrEmail), nil, fields)
}
func (s *ContactsService) Remove(ctx context.Context, idOrEmail string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/contacts/"+seg(idOrEmail), nil, nil)
}

// SuppressionsService manages addresses that are never emailed, by id or email address.
type SuppressionsService struct{ c *Client }

// Add suppresses an address; fields may hold reason.
func (s *SuppressionsService) Add(ctx context.Context, email string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/suppressions", nil, merge(Object{"email": email}, fields))
}
func (s *SuppressionsService) Get(ctx context.Context, idOrEmail string) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/suppressions/"+seg(idOrEmail), nil, nil)
}
func (s *SuppressionsService) List(ctx context.Context, query url.Values) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/suppressions", query, nil)
}
func (s *SuppressionsService) Remove(ctx context.Context, idOrEmail string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/suppressions/"+seg(idOrEmail), nil, nil)
}

// WebhooksService manages webhook endpoints. To check a delivery, use VerifyWebhook.
type WebhooksService struct{ c *Client }

func (s *WebhooksService) Create(ctx context.Context, endpoint string, events []string) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/webhooks", nil, Object{"endpoint": endpoint, "events": events})
}
func (s *WebhooksService) Get(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/webhooks/"+seg(id), nil, nil)
}
func (s *WebhooksService) List(ctx context.Context) (Object, error) {
	return s.c.object(ctx, http.MethodGet, "/webhooks", nil, nil)
}
func (s *WebhooksService) Update(ctx context.Context, id string, fields Object) (Object, error) {
	return s.c.object(ctx, http.MethodPatch, "/webhooks/"+seg(id), nil, fields)
}
func (s *WebhooksService) Remove(ctx context.Context, id string) (Object, error) {
	return s.c.object(ctx, http.MethodDelete, "/webhooks/"+seg(id), nil, nil)
}

// ValidationsService checks addresses before you send to them.
type ValidationsService struct{ c *Client }

func (s *ValidationsService) Validate(ctx context.Context, email string) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/validations", nil, Object{"email": email})
}
func (s *ValidationsService) Batch(ctx context.Context, emails []string) (Object, error) {
	return s.c.object(ctx, http.MethodPost, "/validations/batch", nil, Object{"emails": emails})
}
