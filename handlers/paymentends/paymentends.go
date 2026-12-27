package paymentends

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/payments"
)

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.End(r, &payment); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago terminado.")
}
