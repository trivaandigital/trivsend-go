package trivsend

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WebhookEvent is a delivery's body: the event type, when it happened, and its data.
type WebhookEvent struct {
	Type      string          `json:"type"`
	CreatedAt time.Time       `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

// ErrInvalidWebhook is returned (wrapped) when a delivery's signature or timestamp is wrong.
var ErrInvalidWebhook = errors.New("trivsend: invalid webhook")

// DefaultWebhookTolerance is how far a delivery's timestamp may be from now.
const DefaultWebhookTolerance = 5 * time.Minute

// VerifyWebhook checks a delivery's Standard Webhooks signature over the raw body (read it
// before any JSON decoding) and returns the event. headers may be the request's headers as
// they are; webhook-* and svix-* names both work. secret is the endpoint's whsec_... secret.
func VerifyWebhook(payload []byte, headers http.Header, secret string) (*WebhookEvent, error) {
	return verifyWebhookAt(payload, headers, secret, DefaultWebhookTolerance, time.Now())
}

func verifyWebhookAt(payload []byte, headers http.Header, secret string, tolerance time.Duration, now time.Time) (*WebhookEvent, error) {
	get := func(names ...string) string {
		for _, n := range names {
			if v := headers.Get(n); v != "" {
				return v
			}
		}
		return ""
	}
	id := get("webhook-id", "svix-id")
	ts := get("webhook-timestamp", "svix-timestamp")
	signatures := get("webhook-signature", "svix-signature")
	sec, err := strconv.ParseInt(ts, 10, 64)
	if id == "" || err != nil {
		return nil, errors.Join(ErrInvalidWebhook, errors.New("missing webhook id or timestamp"))
	}
	if d := now.Sub(time.Unix(sec, 0)); d > tolerance || d < -tolerance {
		return nil, errors.Join(ErrInvalidWebhook, errors.New("timestamp is too old or in the future"))
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil {
		return nil, errors.New("trivsend: the webhook secret isn't valid base64 after whsec_")
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + ts + "."))
	mac.Write(payload)
	expected := mac.Sum(nil)
	for _, part := range strings.Fields(signatures) {
		version, sig, ok := strings.Cut(part, ",")
		if !ok || version != "v1" {
			continue
		}
		given, err := base64.StdEncoding.DecodeString(sig)
		if err == nil && hmac.Equal(given, expected) {
			var event WebhookEvent
			if err := json.Unmarshal(payload, &event); err != nil {
				return nil, errors.Join(ErrInvalidWebhook, err)
			}
			return &event, nil
		}
	}
	return nil, errors.Join(ErrInvalidWebhook, errors.New("signature doesn't match"))
}
