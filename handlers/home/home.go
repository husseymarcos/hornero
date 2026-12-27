package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/payments"
)

func Show(r *web.Request) *web.Response {
	if _, err := payments.PersistDue(r); err != nil {
		return web.Fail(err)
	}
	view, err := payments.Home(r, r.URL.Query().Get("mes"))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Home", inertia.Props{
		"today":         view.Today,
		"hasPayments":   view.HasPayments,
		"nextPayment":   view.NextPayment,
		"monthSummary":  view.MonthSummary,
		"pendingReview": view.PendingReview,
		"calendar":      view.Calendar,
		"savings":       view.Savings,
	})
}
