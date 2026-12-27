package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	MaxEndpointLength = 4096
	MaxKeyLength      = 512
	MaxDeviceName     = 60
)

var ErrInvalidSubscription = errors.New("suscripción push inválida")

type SubscriptionInput struct {
	Endpoint string
	P256DH   string
	Auth     string
	Name     string
}

func ListSubscriptions(ctx context.Context) ([]models.PushSubscription, error) {
	return model.Query[models.PushSubscription]().OrderBy("id").Get(ctx)
}

func FindSubscription(ctx context.Context, id int64) (*models.PushSubscription, error) {
	found, err := model.Find[models.PushSubscription](ctx, id)
	if err != nil {
		return nil, err
	}
	return &found, nil
}

func Subscribe(ctx context.Context, input SubscriptionInput, userAgent string) (*models.PushSubscription, error) {
	endpoint := strings.TrimSpace(input.Endpoint)
	p256dh := strings.TrimSpace(input.P256DH)
	auth := strings.TrimSpace(input.Auth)
	if !validEndpoint(endpoint) || !validSubscriptionKey(p256dh) || !validSubscriptionKey(auth) {
		return nil, ErrInvalidSubscription
	}

	name := cleanDeviceName(input.Name)
	if name == "" {
		name = cleanDeviceName(deviceNameFromUserAgent(userAgent))
	}
	if name == "" {
		name = "Dispositivo"
	}

	hash := endpointHash(endpoint)
	existing, err := model.Query[models.PushSubscription]().
		WhereEq("endpoint_hash", hash).
		First(ctx)
	if db.IsNotFound(err) {
		subscription := models.PushSubscription{
			Endpoint:     endpoint,
			EndpointHash: hash,
			P256DH:       p256dh,
			Auth:         auth,
			Name:         name,
		}
		if err := model.Create(ctx, &subscription); err != nil {
			return nil, err
		}
		return &subscription, nil
	}
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &existing, db.Values{
		"endpoint":      endpoint,
		"p256dh":        p256dh,
		"auth":          auth,
		"name":          name,
		"endpoint_hash": hash,
	}); err != nil {
		return nil, err
	}
	return &existing, nil
}

func DeleteSubscription(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		subscription, err := model.Find[models.PushSubscription](txCtx, id)
		if err != nil {
			return err
		}
		if _, err := db.Table("push_deliveries").WhereEq("subscription_id", subscription.ID).Delete(txCtx); err != nil {
			return err
		}
		return model.Delete(txCtx, &subscription)
	})
}

func validEndpoint(endpoint string) bool {
	if endpoint == "" || len(endpoint) > MaxEndpointLength {
		return false
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "https" || parsed.Scheme == "http"
}

func validSubscriptionKey(key string) bool {
	return key != "" && len(key) <= MaxKeyLength
}

func cleanDeviceName(raw string) string {
	name := strings.TrimSpace(raw)
	if utf8.RuneCountInString(name) > MaxDeviceName {
		runes := []rune(name)
		name = string(runes[:MaxDeviceName])
	}
	return name
}

func deviceNameFromUserAgent(userAgent string) string {
	lower := strings.ToLower(userAgent)
	switch {
	case strings.Contains(lower, "iphone"):
		return "iPhone"
	case strings.Contains(lower, "ipad"):
		return "iPad"
	case strings.Contains(lower, "android"):
		return "Android"
	case strings.Contains(lower, "macintosh") || strings.Contains(lower, "mac os"):
		return "Mac"
	case strings.Contains(lower, "windows"):
		return "Windows"
	case strings.Contains(lower, "linux"):
		return "Linux"
	default:
		return "Dispositivo"
	}
}

func endpointHash(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:])
}
