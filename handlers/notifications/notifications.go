package notifications

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
	"app/push"
)

type subscribeForm struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Name string `json:"name"`
}

func Subscribe(r *web.Request) *web.Response {
	form, err := r.Bind[subscribeForm]()
	if err != nil {
		return jsonError(http.StatusUnprocessableEntity, "No se pudo activar el aviso.")
	}
	subscription, err := notifications.Subscribe(r, notifications.SubscriptionInput{
		Endpoint: form.Endpoint,
		P256DH:   form.Keys.P256DH,
		Auth:     form.Keys.Auth,
		Name:     form.Name,
	}, r.Header.Get("User-Agent"))
	if err != nil {
		if errors.Is(err, notifications.ErrInvalidSubscription) {
			return jsonError(http.StatusUnprocessableEntity, "La suscripción del navegador no es válida.")
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"subscription": subscription})
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("aviso")
	if err != nil {
		return jsonError(http.StatusNotFound, "No se encontró el dispositivo.")
	}
	if err := notifications.DeleteSubscription(r, id); err != nil {
		if db.IsNotFound(err) {
			return jsonError(http.StatusNotFound, "No se encontró el dispositivo.")
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"ok": true})
}

func Test(r *web.Request) *web.Response {
	sent, err := notifications.SendTest(r, 0)
	if err != nil {
		switch {
		case errors.Is(err, notifications.ErrNoSubscriptions):
			return jsonError(http.StatusUnprocessableEntity, "Activá los avisos en un dispositivo primero.")
		case errors.Is(err, push.ErrNotConfigured):
			return jsonError(http.StatusUnprocessableEntity, "Faltan las claves VAPID. Generá las con `go run . push:keys`.")
		case errors.Is(err, notifications.ErrNoDelivery):
			return jsonError(http.StatusBadGateway, "No se pudo enviar la prueba.")
		default:
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"ok": true, "sent": sent})
}

type updateForm struct {
	Days string `json:"dias"`
	Time string `json:"hora"`
}

func (f *updateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Days,
			rule.Required.Message("Elegí entre 0 y 14 días de anticipación."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				value, err := strconv.Atoi(strings.TrimSpace(field.String()))
				if err != nil || value < 0 || value > int(models.MaxNotifyDays) {
					return field.Fail("Elegí entre 0 y 14 días de anticipación.")
				}
				return nil
			}),
		).Label("días de anticipación"),
		rule.Field(&f.Time,
			rule.Required.Message("Elegí una hora hasta las 21:00."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if _, _, err := notifications.ParseTime(field.String()); err != nil {
					return field.Fail("Elegí una hora hasta las 21:00.")
				}
				return nil
			}),
		).Label("hora de aviso"),
	)
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	days, _ := strconv.ParseInt(strings.TrimSpace(form.Days), 10, 64)
	hour, minute, err := notifications.ParseTime(form.Time)
	if err != nil {
		return web.Invalid("hora", "Elegí una hora hasta las 21:00.")
	}
	if err := notifications.SavePreferences(r, days, hour, minute); err != nil {
		switch {
		case errors.Is(err, notifications.ErrInvalidNotifyDays):
			return web.Invalid("dias", "Elegí entre 0 y 14 días de anticipación.")
		case errors.Is(err, notifications.ErrInvalidNotifyTime):
			return web.Invalid("hora", "Elegí una hora hasta las 21:00.")
		default:
			return web.Fail(err)
		}
	}
	return web.Redirect("/ajustes").With("status", "Avisos guardados.")
}

func jsonError(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}
