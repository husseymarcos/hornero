package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/push"
	"app/services"
)

const (
	MaxSendAttempts = 3
)

var (
	ErrNoSubscriptions = errors.New("no hay dispositivos con avisos")
	ErrNoDelivery      = errors.New("no se pudo enviar el aviso")
	retryWaits         = []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}
)

type testMessage struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

// Dispatch sends the day's digest to every subscribed device at most once per
// device and Buenos Aires day. It runs every minute so a server that was down
// at the chosen hour catches up later that same day until 21:00.
func Dispatch(ctx context.Context) error {
	if !senderReady(ctx) {
		return nil
	}
	prefs, err := LoadPreferences(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx).In(BuenosAires)
	if !inDeliveryWindow(now, prefs) {
		return nil
	}
	subscriptions, err := ListSubscriptions(ctx)
	if err != nil {
		return err
	}
	if len(subscriptions) == 0 {
		return nil
	}
	message, err := LoadMessage(ctx, now)
	if err != nil {
		return err
	}
	if message == nil {
		return nil
	}
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}

	today := dayOf(now)
	for i := range subscriptions {
		subscription := &subscriptions[i]
		claimed, err := claimDelivery(ctx, subscription.ID, today, now)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		status, sendErr := sendWithRetry(ctx, subscription, payload)
		if sendErr != nil {
			slog.WarnContext(ctx, "No se pudo entregar el aviso push.", "subscription_id", subscription.ID, "status", status)
			continue
		}
		if status == 404 || status == 410 {
			if err := DeleteSubscription(ctx, subscription.ID); err != nil && !db.IsNotFound(err) {
				slog.WarnContext(ctx, "No se pudo borrar una suscripción vencida.", "subscription_id", subscription.ID)
			}
			continue
		}
		if status < 200 || status >= 300 {
			slog.WarnContext(ctx, "El servicio push rechazó el aviso.", "subscription_id", subscription.ID, "status", status)
		}
	}
	return nil
}

// SendTest delivers a test notification to one subscription, or to every
// subscription when subscriptionID is zero.
func SendTest(ctx context.Context, subscriptionID int64) (int, error) {
	if !senderReady(ctx) {
		return 0, push.ErrNotConfigured
	}
	var subscriptions []models.PushSubscription
	if subscriptionID > 0 {
		found, err := modelFindSubscription(ctx, subscriptionID)
		if err != nil {
			return 0, err
		}
		subscriptions = []models.PushSubscription{*found}
	} else {
		list, err := ListSubscriptions(ctx)
		if err != nil {
			return 0, err
		}
		subscriptions = list
	}
	if len(subscriptions) == 0 {
		return 0, ErrNoSubscriptions
	}
	payload, err := json.Marshal(testMessage{
		Title: MessageTitle,
		Body:  "Prueba de aviso. Si lo ves, los avisos funcionan.",
		URL:   "/ajustes",
	})
	if err != nil {
		return 0, err
	}
	sent := 0
	for i := range subscriptions {
		subscription := &subscriptions[i]
		status, sendErr := sendWithRetry(ctx, subscription, payload)
		if sendErr != nil {
			continue
		}
		if status == 404 || status == 410 {
			if err := DeleteSubscription(ctx, subscription.ID); err != nil && !db.IsNotFound(err) {
				return sent, err
			}
			continue
		}
		if status >= 200 && status < 300 {
			sent++
		}
	}
	if sent == 0 {
		return 0, ErrNoDelivery
	}
	return sent, nil
}

func modelFindSubscription(ctx context.Context, id int64) (*models.PushSubscription, error) {
	return FindSubscription(ctx, id)
}

func inDeliveryWindow(now time.Time, prefs Preferences) bool {
	local := now.In(BuenosAires)
	scheduled := time.Date(local.Year(), local.Month(), local.Day(), int(prefs.Hour), int(prefs.Minute), 0, 0, BuenosAires)
	cutoff := time.Date(local.Year(), local.Month(), local.Day(), CutoffHour, 0, 0, 0, BuenosAires)
	return !local.Before(scheduled) && !local.After(cutoff)
}

func claimDelivery(ctx context.Context, subscriptionID int64, day date.Date, now time.Time) (bool, error) {
	timestamp := now.UTC()
	inserted, err := db.Table("push_deliveries").InsertOrIgnore(ctx, db.Values{
		"subscription_id": subscriptionID,
		"sent_on":         day,
		"created_at":      timestamp,
		"updated_at":      timestamp,
	})
	if err != nil {
		return false, err
	}
	return inserted > 0, nil
}

func sendWithRetry(ctx context.Context, subscription *models.PushSubscription, payload []byte) (int, error) {
	sender := services.From(ctx).Push
	lastStatus := 0
	var lastErr error
	for attempt := 0; attempt < MaxSendAttempts; attempt++ {
		if attempt > 0 {
			waitIndex := attempt - 1
			if waitIndex >= len(retryWaits) {
				waitIndex = len(retryWaits) - 1
			}
			if !waitFor(ctx, retryWaits[waitIndex]) {
				return lastStatus, ctx.Err()
			}
		}
		status, err := sender.Send(ctx, subscription, payload)
		lastStatus, lastErr = status, err
		if err == nil && status >= 200 && status < 300 {
			return status, nil
		}
		if err == nil && (status == 404 || status == 410) {
			return status, nil
		}
		if !retryableSend(status, err) {
			return status, nil
		}
	}
	return lastStatus, lastErr
}

func retryableSend(status int, err error) bool {
	if err != nil {
		return true
	}
	if status >= 200 && status < 300 {
		return false
	}
	if status == 404 || status == 410 {
		return false
	}
	return status == 408 || status == 429 || status >= 500
}

func waitFor(ctx context.Context, wait time.Duration) bool {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func senderReady(ctx context.Context) bool {
	svc := services.From(ctx)
	if svc == nil || svc.Push == nil {
		return false
	}
	if client, ok := svc.Push.(*push.Client); ok {
		return client.Configured()
	}
	return true
}
