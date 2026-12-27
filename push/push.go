// Package push sends Web Push notifications through a browser push service.
package push

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"app/models"
)

var ErrNotConfigured = errors.New("los avisos push no tienen claves VAPID")

const (
	defaultSubscriber = "hola@example.com"
	defaultTTL        = 24 * 60 * 60
	requestTimeout    = 10 * time.Second
)

// Sender delivers one encrypted payload to a browser push subscription.
// Implementations return the push service HTTP status and a transport error.
type Sender interface {
	Send(ctx context.Context, subscription *models.PushSubscription, payload []byte) (int, error)
}

type Client struct {
	publicKey  string
	privateKey string
	subscriber string
	disabled   bool
	httpClient webpush.HTTPClient
}

func NewClient(publicKey, privateKey, subject string, testing bool) *Client {
	return &Client{
		publicKey:  strings.TrimSpace(publicKey),
		privateKey: strings.TrimSpace(privateKey),
		subscriber: normalizeSubject(subject),
		disabled:   testing,
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

func (c *Client) Configured() bool {
	return c != nil && !c.disabled && c.publicKey != "" && c.privateKey != ""
}

func (c *Client) Send(ctx context.Context, subscription *models.PushSubscription, payload []byte) (int, error) {
	if !c.Configured() {
		return 0, ErrNotConfigured
	}
	if subscription == nil || strings.TrimSpace(subscription.Endpoint) == "" {
		return 0, errors.New("suscripción push vacía")
	}

	response, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys: webpush.Keys{
			Auth:   subscription.Auth,
			P256dh: subscription.P256DH,
		},
	}, &webpush.Options{
		HTTPClient:      c.httpClient,
		Subscriber:      c.subscriber,
		VAPIDPublicKey:  c.publicKey,
		VAPIDPrivateKey: c.privateKey,
		TTL:             defaultTTL,
	})
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))

	return response.StatusCode, nil
}

func normalizeSubject(subject string) string {
	subject = strings.TrimSpace(subject)
	subject = strings.TrimPrefix(subject, "mailto:")
	if subject == "" {
		return defaultSubscriber
	}
	return subject
}
