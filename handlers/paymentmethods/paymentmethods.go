package paymentmethods

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/paymentmethods"
)

type StorePaymentMethod struct {
	Apodo      string  `json:"apodo"`
	Type       string  `json:"type"`
	USDMode    *string `json:"usd_mode"`
	ClosingDay *int    `json:"closing_day"`
	DueDay     *int    `json:"due_day"`
}

func (f *StorePaymentMethod) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Apodo,
			rule.Required.Message("Ingresá un apodo."),
			rule.Max(paymentmethods.MaxNameRunes).Message("El apodo puede tener hasta 60 caracteres."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if paymentmethods.HasCardNumber(field.String()) {
					return field.Fail("El apodo no puede tener un número de tarjeta.")
				}
				return nil
			}),
		).Label("apodo"),
		rule.Field(&f.Type,
			rule.Required.Message("Elegí el tipo de medio de pago."),
			rule.In(paymentmethods.TypeLocal, paymentmethods.TypeGlobal, paymentmethods.TypeOther).
				Message("Elegí un tipo de medio de pago válido."),
		).Label("tipo"),
		rule.Field(&f.USDMode,
			rule.When(f.Type == paymentmethods.TypeLocal,
				rule.Required.Message("Elegí cómo pagás el saldo en dólares."),
				rule.In(paymentmethods.USDModeARS, paymentmethods.USDModeUSD, paymentmethods.USDModeUnknown).
					Message("Elegí cómo pagás el saldo en dólares."),
			),
		),
		rule.Field(&f.ClosingDay,
			rule.Min(1).Message("El día de cierre tiene que estar entre 1 y 31."),
			rule.Max(31).Message("El día de cierre tiene que estar entre 1 y 31."),
		).Label("día de cierre"),
		rule.Field(&f.DueDay,
			rule.Min(1).Message("El día de vencimiento tiene que estar entre 1 y 31."),
			rule.Max(31).Message("El día de vencimiento tiene que estar entre 1 y 31."),
		).Label("día de vencimiento"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePaymentMethod]()
	if err != nil {
		return web.Fail(err)
	}

	input := paymentmethods.New{
		Name: form.Apodo,
		Type: form.Type,
	}
	if form.Type == paymentmethods.TypeLocal {
		input.USDMode = form.USDMode
		input.ClosingDay = form.ClosingDay
		input.DueDay = form.DueDay
	}

	if _, err := paymentmethods.Create(r, input); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/ajustes").With("status", "Medio de pago agregado.")
}
