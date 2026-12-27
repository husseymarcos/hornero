package payments

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/internal/pricing"
	"app/models"
)

const MaxNameRunes = 80
const MaxShareParts = 100

var BuenosAires = mustLoadLocation("America/Argentina/Buenos_Aires")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, BuenosAires)
}

func DefaultTaxType(currency pricing.Currency) pricing.TaxType {
	if currency == pricing.USD {
		return pricing.TaxExterior
	}
	return pricing.TaxLocal
}

type New struct {
	Name              string
	AmountCents       int64
	Currency          pricing.Currency
	NextDate          date.Date
	EveryMonths       int64
	PaymentMethodID   *int64
	TaxType           pricing.TaxType
	VariableAmount    bool
	TrialEndDate      *date.Date
	EndDate           *date.Date
	ShareNumerator    int64
	ShareDenominator  int64
	AcceptsGlobalCard bool
	GlobalChargesIVA  bool
	NotifyMode        string
	NotifyDays        *int64
}

type Form struct {
	Name              string `json:"nombre"`
	Amount            string `json:"monto"`
	Currency          string `json:"moneda"`
	NextDate          string `json:"proxima_fecha"`
	Frequency         string `json:"frecuencia"`
	PaymentMethod     string `json:"medio"`
	TaxType           string `json:"tipo_impuesto"`
	VariableAmount    bool   `json:"variable"`
	TrialEnd          string `json:"fin_prueba"`
	EndDate           string `json:"fecha_fin"`
	ShareDenominator  string `json:"partes"`
	ShareNumerator    string `json:"propias"`
	AcceptsGlobalCard bool   `json:"acepta_tarjeta_global"`
	GlobalChargesIVA  bool   `json:"cobra_iva_tarjeta_global"`
	NotifyMode        string `json:"aviso"`
	NotifyDays        string `json:"dias_aviso"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	var existing *models.Payment
	if r.PathValue("pago") != "" {
		payment, err := model.FromRoute[models.Payment](r, "pago")
		if err != nil {
			return validation.Rules{}, err
		}
		existing = &payment
	}

	today := Today(r)
	frequency := frequencyOrDefault(f.Frequency)
	requireFuture := existing == nil ||
		existing.EveryMonths != int64(frequency) ||
		existing.NextDate.String() != strings.TrimSpace(f.NextDate)

	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("Ingresá un nombre."),
			rule.Max(MaxNameRunes).Message("El nombre puede tener hasta 80 caracteres."),
		).Label("nombre"),
		rule.Field(&f.Amount,
			rule.Required.Message("Ingresá un monto."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				cents, err := ParseAmount(field.String())
				if err != nil {
					return field.Fail("Ingresá un monto válido. Podés usar 600.000, 600000, 2,99 o 2.99.")
				}
				if cents <= 0 {
					return field.Fail("El monto tiene que ser mayor a cero.")
				}
				return nil
			}),
		).Label("monto"),
		rule.Field(&f.Currency,
			rule.Required.Message("Elegí la moneda."),
			rule.In(string(pricing.ARS), string(pricing.USD)).Message("Elegí una moneda válida."),
		).Label("moneda"),
		rule.Field(&f.NextDate,
			rule.Required.Message("Ingresá la próxima fecha."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				parsed, err := date.Parse(field.String())
				if err != nil {
					return field.Fail("Ingresá una fecha válida.")
				}
				if requireFuture && parsed.Before(today) {
					return field.Fail("La próxima fecha tiene que ser hoy o futura.")
				}
				return nil
			}),
		).Label("próxima fecha"),
		rule.Field(&f.Frequency,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				value, err := strconv.Atoi(raw)
				if err != nil || value < 1 || value > 24 {
					return field.Fail("Elegí una frecuencia válida.")
				}
				return nil
			}),
		).Label("frecuencia"),
		rule.Field(&f.PaymentMethod,
			rule.Func(func(ctx context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				id, err := strconv.ParseInt(raw, 10, 64)
				if err != nil || id <= 0 {
					return field.Fail("Elegí un medio de pago válido.")
				}
				method, err := model.Find[models.PaymentMethod](ctx, id)
				if err != nil {
					return field.Fail("Elegí un medio de pago válido.")
				}
				if method.Archived() && (existing == nil || existing.PaymentMethodID == nil || *existing.PaymentMethodID != method.ID) {
					return field.Fail("Ese medio de pago está archivado.")
				}
				return nil
			}),
		).Label("medio de pago"),
		rule.Field(&f.TaxType,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				switch pricing.TaxType(raw) {
				case pricing.TaxLocal, pricing.TaxExterior, pricing.TaxCustom:
					return nil
				default:
					return field.Fail("Elegí un tipo de impuesto válido.")
				}
			}),
		).Label("tipo de impuesto"),
		rule.Field(&f.TrialEnd,
			optionalDateRule("Ingresá una fecha válida para el fin de prueba."),
		).Label("fin de prueba"),
		rule.Field(&f.EndDate,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				end, err := date.Parse(raw)
				if err != nil {
					return field.Fail("Ingresá una fecha válida para la fecha de fin.")
				}
				next, err := date.Parse(strings.TrimSpace(f.NextDate))
				if err == nil && end.Before(next) {
					return field.Fail("La fecha de fin tiene que ser igual o posterior a la próxima fecha.")
				}
				return nil
			}),
		).Label("fecha de fin"),
		rule.Field(&f.ShareDenominator,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				value, err := strconv.Atoi(raw)
				if err != nil || value < 1 || value > MaxShareParts {
					return field.Fail("Dividí el pago entre 1 y 100 partes.")
				}
				return nil
			}),
		).Label("partes"),
		rule.Field(&f.ShareNumerator,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				value, err := strconv.Atoi(raw)
				denominator := shareDenominatorOrDefault(f.ShareDenominator)
				if err != nil || value < 1 || value > denominator {
					return field.Fail("Las partes propias tienen que estar entre 1 y el total de partes.")
				}
				return nil
			}),
		).Label("partes propias"),
		rule.Field(&f.NotifyMode,
			rule.Func(func(_ context.Context, field validation.Field) error {
				switch strings.TrimSpace(field.String()) {
				case "", models.NotifyModeDefault, models.NotifyModeCustom, models.NotifyModeNone:
					return nil
				default:
					return field.Fail("Elegí cuándo avisar.")
				}
			}),
		).Label("avisos"),
		rule.Field(&f.NotifyDays,
			rule.Func(func(_ context.Context, field validation.Field) error {
				if strings.TrimSpace(f.NotifyMode) != models.NotifyModeCustom {
					return nil
				}
				value, err := strconv.Atoi(strings.TrimSpace(field.String()))
				if err != nil || value < 0 || value > int(models.MaxNotifyDays) {
					return field.Fail("Elegí entre 0 y 14 días de anticipación.")
				}
				return nil
			}),
		).Label("días de aviso"),
	), nil
}

func (f *Form) ToNew() (New, error) {
	amount, err := ParseAmount(f.Amount)
	if err != nil {
		return New{}, err
	}
	currency := pricing.Currency(strings.TrimSpace(f.Currency))
	nextDate, err := date.Parse(strings.TrimSpace(f.NextDate))
	if err != nil {
		return New{}, err
	}
	taxType := pricing.TaxType(strings.TrimSpace(f.TaxType))
	if taxType == "" {
		taxType = DefaultTaxType(currency)
	}

	var methodID *int64
	if raw := strings.TrimSpace(f.PaymentMethod); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return New{}, err
		}
		methodID = &id
	}
	trialEnd, err := parseOptionalDate(f.TrialEnd)
	if err != nil {
		return New{}, err
	}
	endDate, err := parseOptionalDate(f.EndDate)
	if err != nil {
		return New{}, err
	}

	acceptsGlobal := f.AcceptsGlobalCard && taxType == pricing.TaxExterior
	chargesIVA := f.GlobalChargesIVA && taxType == pricing.TaxExterior
	notifyMode := strings.TrimSpace(f.NotifyMode)
	if notifyMode == "" {
		notifyMode = models.NotifyModeDefault
	}
	var notifyDays *int64
	if notifyMode == models.NotifyModeCustom {
		value, err := strconv.Atoi(strings.TrimSpace(f.NotifyDays))
		if err != nil {
			return New{}, err
		}
		days := int64(value)
		notifyDays = &days
	}

	return New{
		Name:              strings.TrimSpace(f.Name),
		AmountCents:       amount,
		Currency:          currency,
		NextDate:          nextDate,
		EveryMonths:       int64(frequencyOrDefault(f.Frequency)),
		PaymentMethodID:   methodID,
		TaxType:           taxType,
		VariableAmount:    f.VariableAmount,
		TrialEndDate:      trialEnd,
		EndDate:           endDate,
		ShareNumerator:    int64(shareNumeratorOrDefault(f.ShareNumerator, f.ShareDenominator)),
		ShareDenominator:  int64(shareDenominatorOrDefault(f.ShareDenominator)),
		AcceptsGlobalCard: acceptsGlobal,
		GlobalChargesIVA:  chargesIVA,
		NotifyMode:        notifyMode,
		NotifyDays:        notifyDays,
	}, nil
}

type PreviewForm struct {
	Amount           string `json:"monto"`
	Currency         string `json:"moneda"`
	PaymentMethod    string `json:"medio"`
	TaxType          string `json:"tipo_impuesto"`
	VariableAmount   bool   `json:"variable"`
	ShareDenominator string `json:"partes"`
	ShareNumerator   string `json:"propias"`
	GlobalChargesIVA bool   `json:"cobra_iva_tarjeta_global"`
}

func (f *PreviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount,
			rule.Required.Message("Ingresá un monto."),
			rule.Func(func(_ context.Context, field validation.Field) error {
				cents, err := ParseAmount(field.String())
				if err != nil {
					return field.Fail("Ingresá un monto válido.")
				}
				if cents <= 0 {
					return field.Fail("El monto tiene que ser mayor a cero.")
				}
				return nil
			}),
		).Label("monto"),
		rule.Field(&f.Currency,
			rule.Required.Message("Elegí la moneda."),
			rule.In(string(pricing.ARS), string(pricing.USD)).Message("Elegí una moneda válida."),
		).Label("moneda"),
		rule.Field(&f.PaymentMethod,
			rule.Func(func(ctx context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				id, err := strconv.ParseInt(raw, 10, 64)
				if err != nil || id <= 0 {
					return field.Fail("Elegí un medio de pago válido.")
				}
				if _, err := model.Find[models.PaymentMethod](ctx, id); err != nil {
					return field.Fail("Elegí un medio de pago válido.")
				}
				return nil
			}),
		).Label("medio de pago"),
		rule.Field(&f.TaxType,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				switch pricing.TaxType(raw) {
				case pricing.TaxLocal, pricing.TaxExterior, pricing.TaxCustom:
					return nil
				default:
					return field.Fail("Elegí un tipo de impuesto válido.")
				}
			}),
		).Label("tipo de impuesto"),
		rule.Field(&f.ShareDenominator,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				value, err := strconv.Atoi(raw)
				if err != nil || value < 1 || value > MaxShareParts {
					return field.Fail("Dividí el pago entre 1 y 100 partes.")
				}
				return nil
			}),
		).Label("partes"),
		rule.Field(&f.ShareNumerator,
			rule.Func(func(_ context.Context, field validation.Field) error {
				raw := strings.TrimSpace(field.String())
				if raw == "" {
					return nil
				}
				value, err := strconv.Atoi(raw)
				denominator := shareDenominatorOrDefault(f.ShareDenominator)
				if err != nil || value < 1 || value > denominator {
					return field.Fail("Las partes propias tienen que estar entre 1 y el total de partes.")
				}
				return nil
			}),
		).Label("partes propias"),
	)
}

func optionalDateRule(message string) validation.Rule {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if _, err := parseOptionalDate(field.String()); err != nil {
			return field.Fail(message)
		}
		return nil
	})
}

func parseOptionalDate(raw string) (*date.Date, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	parsed, err := date.Parse(text)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func frequencyOrDefault(raw string) int {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 1
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return value
}

func shareDenominatorOrDefault(raw string) int {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 1
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return value
}

func shareNumeratorOrDefault(numerator, denominator string) int {
	text := strings.TrimSpace(numerator)
	if text == "" {
		return 1
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}
	return value
}
