# trivsend.com/go

The Go SDK for [TrivSend](https://trivsend.com): transactional and marketing email, run from India. Standard library only; Go 1.21 or later.

```bash
go get trivsend.com/go
```

```go
import trivsend "trivsend.com/go"

client, err := trivsend.New("") // or trivsend.New("ts_..."); "" reads TRIVSEND_API_KEY
if err != nil {
	log.Fatal(err)
}
expires := time.Now().Add(5 * time.Minute)
sent, err := client.Emails.Send(ctx, &trivsend.SendEmailRequest{
	From:      "Acme <noreply@notify.acme.com>",
	To:        []string{"asha@example.com"},
	Subject:   "Your code: 482913",
	Text:      "Your code is 482913. It expires in 5 minutes.",
	Priority:  trivsend.PriorityHigh,
	ExpiresAt: &expires, // never sent after this; you get email.failed with expired: true instead
}, trivsend.WithIdempotencyKey("otp-"+attemptID)) // your ID for this sign-in attempt, never the code itself

var apiErr *trivsend.Error
if errors.As(err, &apiErr) {
	log.Printf("%s (%d): %s", apiErr.Name, apiErr.StatusCode, apiErr.Message)
}
```

Field names follow the API (`ReplyTo` → `reply_to`, `ScheduledAt` → `scheduled_at`); see the [API docs](https://trivsend.com/docs/).

- `Emails`: Send, Check, Get, Events, List, Statuses, Reschedule, Cancel (typed `Email`, `EmailStatus`)
- `Batch.Send`, `Domains`, `APIKeys`, `Templates` (with `Gallery` and `AddFromGallery`), `Contacts`, `Suppressions`, `Webhooks`, `Validations`: answers as `trivsend.Object` (`map[string]any`)
- `client.Usage`, `client.Stats`, and `client.Do(ctx, method, path, query, body, &out)` for any other endpoint
- Options: `WithBaseURL` (or `TRIVSEND_BASE_URL`), `WithHTTPClient`, `WithTimeout` (30 s by default)

Errors from the API are `*trivsend.Error` with the API's error `name` (`validation_error`, `rate_limit_exceeded`...). `StatusCode` is 0 when TrivSend couldn't be reached.

## Verifying webhooks

```go
body, _ := io.ReadAll(r.Body) // the raw body, before any JSON decoding
event, err := trivsend.VerifyWebhook(body, r.Header, os.Getenv("TRIVSEND_WEBHOOK_SECRET"))
if errors.Is(err, trivsend.ErrInvalidWebhook) {
	http.Error(w, "bad signature", http.StatusUnauthorized)
	return
}
// event.Type, event.CreatedAt, event.Data (json.RawMessage)
```

It accepts `webhook-*` and `svix-*` headers and rejects timestamps more than 5 minutes off.

## Tests

```bash
go vet ./... && go test ./...
```

This module is developed in TrivSend's repository (`sdk/go`) and published from a public mirror, `github.com/trivaandigital/trivsend-go`, which `trivsend.com/go` points to.

MIT licence.
