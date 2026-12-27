package settings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/models"
	"app/notifications"
	"app/paymentmethods"
	"app/payments"
	"app/services"
	"app/taxes"
)

type taxRates struct {
	IVA       string `json:"iva"`
	IIBB      string `json:"iibb"`
	Ganancias string `json:"ganancias"`
}

func formattedRates(iva, iibb, ganancias int64) taxRates {
	return taxRates{
		IVA:       taxes.FormatPercent(iva),
		IIBB:      taxes.FormatPercent(iibb),
		Ganancias: taxes.FormatPercent(ganancias),
	}
}

func Show(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
	passkeys, err := access.PasskeysFor(r, owner.ID)
	if err != nil {
		return web.Fail(err)
	}
	rates, err := taxes.Load(r)
	if err != nil {
		return web.Fail(err)
	}
	methods, err := paymentmethods.List(r)
	if err != nil {
		return web.Fail(err)
	}
	perceptions, err := payments.AnnualPerceptions(r)
	if err != nil {
		return web.Fail(err)
	}
	prefs, err := notifications.LoadPreferences(r)
	if err != nil {
		return web.Fail(err)
	}
	subscriptions, err := notifications.ListSubscriptions(r)
	if err != nil {
		return web.Fail(err)
	}
	recoveryCode, _ := r.Session().Pull[string]("recovery_code")
	defaults := taxes.Defaults()
	props := inertia.Props{
		"passkeys":          passkeys,
		"hasRecoveryCode":   owner.RecoveryCodeHash != nil && *owner.RecoveryCodeHash != "",
		"taxes":             formattedRates(rates.IVA, rates.IIBB, rates.Ganancias),
		"taxDefaults":       formattedRates(defaults.IVA, defaults.IIBB, defaults.Ganancias),
		"paymentMethods":    methods,
		"percepciones":      perceptions,
		"notifyDays":        prefs.Days,
		"notifyTime":        prefs.TimeString(),
		"pushSubscriptions": subscriptions,
		"vapidPublicKey":    services.From(r).VAPIDPublicKey,
	}
	if recoveryCode != "" {
		props["recoveryCode"] = recoveryCode
	}
	head.Merge(r, head.Head{Title: "Ajustes"})

	return inertia.Render("Settings", props)
}
