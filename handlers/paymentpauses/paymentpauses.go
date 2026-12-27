package paymentpauses

import (
	"errors"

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
	if err := payments.Pause(r, &payment); err != nil {
		if errors.Is(err, payments.ErrPaymentEnded) {
			return web.Invalid("pago", "Un pago terminado no se puede pausar.")
		}
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago pausado.")
}

func Destroy(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.Resume(r, &payment); err != nil {
		if errors.Is(err, payments.ErrPaymentEnded) {
			return web.Invalid("pago", "Un pago terminado no se puede reanudar.")
		}
		if errors.Is(err, payments.ErrNoNextDate) {
			return web.Invalid("pago", "Este pago ya no tiene fechas futuras.")
		}
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago reanudado.")
}
