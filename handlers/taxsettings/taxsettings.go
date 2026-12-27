package taxsettings

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/pricing"
	"app/taxes"
)

type UpdateTaxes struct {
	IVA       string `json:"iva"`
	IIBB      string `json:"iibb"`
	Ganancias string `json:"ganancias"`
}

type percentRule struct{}

func (percentRule) Validate(_ context.Context, field validation.Field) error {
	if _, err := taxes.ParsePercent(field.String()); err != nil {
		return field.Fail("Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.")
	}

	return nil
}

func (f *UpdateTaxes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IVA,
			rule.Required.Message("Ingresá el IVA."),
			percentRule{},
		).Label("IVA"),
		rule.Field(&f.IIBB,
			rule.Required.Message("Ingresá Ingresos Brutos."),
			percentRule{},
		).Label("IIBB"),
		rule.Field(&f.Ganancias,
			rule.Required.Message("Ingresá Ganancias."),
			percentRule{},
		).Label("Ganancias"),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateTaxes]()
	if err != nil {
		return web.Fail(err)
	}

	iva, err := taxes.ParsePercent(form.IVA)
	if err != nil {
		return web.Fail(err)
	}
	iibb, err := taxes.ParsePercent(form.IIBB)
	if err != nil {
		return web.Fail(err)
	}
	ganancias, err := taxes.ParsePercent(form.Ganancias)
	if err != nil {
		return web.Fail(err)
	}

	if err := taxes.Save(r, pricing.Rates{IVA: iva, IIBB: iibb, Ganancias: ganancias}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/ajustes").With("status", "Impuestos guardados.")
}
