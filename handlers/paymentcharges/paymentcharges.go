package paymentcharges

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/payments"
)

func Pay(r *web.Request) *web.Response {
	payment, charge, failed := loadCharge(r)
	if failed != nil {
		return failed
	}
	form, err := r.Validate[payments.ChargePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.PayCharge(r, &charge, form); err != nil {
		return fail(r, err)
	}
	return web.Redirect("/pagos/"+idString(payment.ID)).With("status", "Cobro confirmado.")
}

func Omit(r *web.Request) *web.Response {
	payment, charge, failed := loadCharge(r)
	if failed != nil {
		return failed
	}
	if err := payments.OmitCharge(r, &charge); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/pagos/"+idString(payment.ID)).With("status", "Cobro omitido.")
}

func Undo(r *web.Request) *web.Response {
	payment, charge, failed := loadCharge(r)
	if failed != nil {
		return failed
	}
	if err := payments.UndoCharge(r, &charge); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/pagos/"+idString(payment.ID)).With("status", "Cobro vuelto a pendiente.")
}

func Advance(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[payments.ChargePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.PayAdvance(r, &payment, form); err != nil {
		if errors.Is(err, payments.ErrNoNextDate) {
			return web.Invalid("vencimiento", "Este pago ya no tiene fechas futuras.")
		}
		return fail(r, err)
	}
	return web.Redirect("/pagos/"+idString(payment.ID)).With("status", "Próximo cobro pagado.")
}

func loadCharge(r *web.Request) (models.Payment, models.Charge, *web.Response) {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return models.Payment{}, models.Charge{}, web.Fail(err)
	}
	charge, err := model.FromRoute[models.Charge](r, "cobro")
	if err != nil {
		return models.Payment{}, models.Charge{}, web.Fail(err)
	}
	if charge.PaymentID != payment.ID {
		return models.Payment{}, models.Charge{}, web.Abort(http.StatusNotFound)
	}
	return payment, charge, nil
}

func fail(r *web.Request, err error) *web.Response {
	if field, ok := errors.AsType[*payments.FieldError](err); ok {
		return web.Invalid(field.Field, field.Message)
	}
	return web.Fail(err)
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}
