package payments

import (
	"context"
	"errors"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/internal/pricing"
	"app/internal/schedule"
	"app/models"
	"app/paymentmethods"
	"app/rates"
	"app/taxes"
)

type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Message }

type pricingContext struct {
	rates  pricing.Rates
	quotes pricing.Quotes
	latest map[rates.House]rates.Quote
}

func loadPricingContext(ctx context.Context) (pricingContext, error) {
	taxRates, err := taxes.Load(ctx)
	if err != nil {
		return pricingContext{}, err
	}
	latest, err := rates.Latest(ctx)
	if err != nil {
		return pricingContext{}, err
	}
	quotes := pricing.Quotes{}
	if quote, ok := latest[rates.Oficial]; ok {
		quotes.Oficial = quote.Cents
	}
	if quote, ok := latest[rates.MEP]; ok {
		quotes.MEP = quote.Cents
	}
	if quote, ok := latest[rates.Cripto]; ok {
		quotes.Cripto = quote.Cents
	}
	return pricingContext{rates: taxRates, quotes: quotes, latest: latest}, nil
}

// estimate is the price of a charge or payment calculated with the current
// quotes and tax rates. The charge keeps its own frozen inputs, so editing the
// payment later does not change what a pending charge estimates.
type estimate struct {
	status       string
	missingQuote string
	result       pricing.Result
	estimated    bool
}

func calculateEstimate(in pricing.Input) (estimate, error) {
	result, err := pricing.Calculate(in)
	if err != nil {
		var missing *pricing.MissingQuoteError
		if errors.As(err, &missing) {
			return estimate{
				status:       "missing_quote",
				missingQuote: string(missing.Quote),
				estimated:    true,
			}, nil
		}
		return estimate{}, err
	}
	return estimate{status: "ok", result: result, estimated: result.Estimated || in.PaymentMethod == pricing.Unknown}, nil
}

func paymentInput(payment *models.Payment, method *models.PaymentMethod, pctx pricingContext) pricing.Input {
	paymentMethod := pricing.Unknown
	if method != nil {
		paymentMethod = paymentmethods.PricingMethod(*method)
	}
	return pricing.Input{
		Amount:           payment.AmountCents,
		Currency:         pricing.Currency(payment.Currency),
		Share:            pricing.Share{Numerator: payment.ShareNumerator, Denominator: payment.ShareDenominator},
		TaxType:          pricing.TaxType(payment.TaxType),
		PaymentMethod:    paymentMethod,
		GlobalChargesIVA: payment.GlobalChargesIVA,
		Quotes:           pctx.quotes,
		Rates:            pctx.rates,
	}
}

func chargePaymentMethod(charge *models.Charge) models.PaymentMethod {
	method := models.PaymentMethod{}
	if charge.PaymentMethodType != nil {
		method.Type = *charge.PaymentMethodType
	}
	method.USDMode = charge.PaymentMethodUSDMode
	return method
}

func chargeInput(charge *models.Charge, pctx pricingContext) pricing.Input {
	return pricing.Input{
		Amount:           charge.AmountCents,
		Currency:         pricing.Currency(charge.Currency),
		Share:            pricing.Share{Numerator: charge.ShareNumerator, Denominator: charge.ShareDenominator},
		TaxType:          pricing.TaxType(charge.TaxType),
		PaymentMethod:    paymentmethods.PricingMethod(chargePaymentMethod(charge)),
		GlobalChargesIVA: charge.GlobalChargesIVA,
		Quotes:           pctx.quotes,
		Rates:            pctx.rates,
	}
}

func lastPaidCharge(ctx context.Context, paymentID int64, excludeID int64) (*models.Charge, error) {
	query := model.Query[models.Charge]().
		WhereEq("payment_id", paymentID).
		WhereEq("status", models.ChargeStatusPaid).
		OrderByDesc("due_date").
		OrderByDesc("id")
	if excludeID > 0 {
		query = query.WhereNe("id", excludeID)
	}
	last, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &last, nil
}

func estimateFromPaid(last *models.Charge) estimate {
	result := pricing.Result{Estimated: true}
	if last.Breakdown != nil {
		b := last.Breakdown.V
		result.BaseARS = b.BaseARS
		result.IVA = b.IVA
		result.IIBB = b.IIBB
		result.Ganancias = b.Ganancias
		result.USDPaid = b.USDPaid
		result.TotalARS = b.TotalARS
	}
	if last.PaidTotalCents != nil {
		result.TotalARS = *last.PaidTotalCents
	}
	if last.Quotes != nil {
		result.UsedQuotes = pricing.Quotes{
			Oficial: last.Quotes.V.Oficial,
			MEP:     last.Quotes.V.MEP,
			Cripto:  last.Quotes.V.Cripto,
		}
	}
	return estimate{status: "ok", result: result, estimated: true}
}

func estimateCharge(ctx context.Context, charge *models.Charge, pctx pricingContext) (estimate, error) {
	if charge.VariableAmount {
		last, err := lastPaidCharge(ctx, charge.PaymentID, charge.ID)
		if err != nil {
			return estimate{}, err
		}
		return estimateChargeWithLast(charge, pctx, last)
	}
	return estimateChargeWithLast(charge, pctx, nil)
}

func estimateChargeWithLast(charge *models.Charge, pctx pricingContext, last *models.Charge) (estimate, error) {
	if charge.VariableAmount && last != nil {
		return estimateFromPaid(last), nil
	}
	est, err := calculateEstimate(chargeInput(charge, pctx))
	if err != nil {
		return estimate{}, err
	}
	if charge.VariableAmount {
		est.estimated = true
	}
	return est, nil
}

func estimatePayment(ctx context.Context, payment *models.Payment, pctx pricingContext, method *models.PaymentMethod) (estimate, error) {
	if payment.VariableAmount {
		last, err := lastPaidCharge(ctx, payment.ID, 0)
		if err != nil {
			return estimate{}, err
		}
		return estimatePaymentWithLast(payment, pctx, method, last)
	}
	return estimatePaymentWithLast(payment, pctx, method, nil)
}

func estimatePaymentWithLast(payment *models.Payment, pctx pricingContext, method *models.PaymentMethod, last *models.Charge) (estimate, error) {
	if payment.VariableAmount && last != nil {
		return estimateFromPaid(last), nil
	}
	est, err := calculateEstimate(paymentInput(payment, method, pctx))
	if err != nil {
		return estimate{}, err
	}
	if payment.VariableAmount {
		est.estimated = true
	}
	return est, nil
}

type PriceView struct {
	Status         string `json:"status"`
	TotalCents     int64  `json:"total_cents"`
	Total          string `json:"total"`
	Estimated      bool   `json:"estimated"`
	MissingQuote   string `json:"missing_quote,omitempty"`
	BaseCents      int64  `json:"base_cents"`
	Base           string `json:"base"`
	IVACents       int64  `json:"iva_cents"`
	IVA            string `json:"iva"`
	IIBBCents      int64  `json:"iibb_cents"`
	IIBB           string `json:"iibb"`
	GananciasCents int64  `json:"ganancias_cents"`
	Ganancias      string `json:"ganancias"`
	TaxesCents     int64  `json:"taxes_cents"`
	Taxes          string `json:"taxes"`
	USDPaidCents   int64  `json:"usd_paid_cents"`
	USDPaid        string `json:"usd_paid"`
}

func priceViewFromEstimate(est estimate) PriceView {
	if est.status != "ok" {
		return PriceView{
			Status:       est.status,
			Estimated:    est.estimated,
			MissingQuote: est.missingQuote,
		}
	}
	r := est.result
	return PriceView{
		Status:         "ok",
		TotalCents:     r.TotalARS,
		Total:          FormatARS(r.TotalARS),
		Estimated:      est.estimated || r.Estimated,
		BaseCents:      r.BaseARS,
		Base:           FormatARS(r.BaseARS),
		IVACents:       r.IVA,
		IVA:            FormatARS(r.IVA),
		IIBBCents:      r.IIBB,
		IIBB:           FormatARS(r.IIBB),
		GananciasCents: r.Ganancias,
		Ganancias:      FormatARS(r.Ganancias),
		TaxesCents:     r.Taxes(),
		Taxes:          FormatARS(r.Taxes()),
		USDPaidCents:   r.USDPaid,
		USDPaid:        FormatAmount(r.USDPaid, pricing.USD),
	}
}

func priceViewFromBreakdown(b models.ChargeBreakdown) PriceView {
	return PriceView{
		Status:         "ok",
		TotalCents:     b.TotalARS,
		Total:          FormatARS(b.TotalARS),
		BaseCents:      b.BaseARS,
		Base:           FormatARS(b.BaseARS),
		IVACents:       b.IVA,
		IVA:            FormatARS(b.IVA),
		IIBBCents:      b.IIBB,
		IIBB:           FormatARS(b.IIBB),
		GananciasCents: b.Ganancias,
		Ganancias:      FormatARS(b.Ganancias),
		TaxesCents:     b.Taxes,
		Taxes:          FormatARS(b.Taxes),
		USDPaidCents:   b.USDPaid,
		USDPaid:        FormatAmount(b.USDPaid, pricing.USD),
	}
}

func breakdownFromResult(result pricing.Result) models.ChargeBreakdown {
	return models.ChargeBreakdown{
		BaseARS:   result.BaseARS,
		IVA:       result.IVA,
		IIBB:      result.IIBB,
		Ganancias: result.Ganancias,
		Taxes:     result.Taxes(),
		TotalARS:  result.TotalARS,
		USDPaid:   result.USDPaid,
		Estimated: result.Estimated,
	}
}

func quotesSnapshot(pctx pricingContext) models.ChargeQuotes {
	return models.ChargeQuotes{
		Oficial: pctx.quotes.Oficial,
		MEP:     pctx.quotes.MEP,
		Cripto:  pctx.quotes.Cripto,
	}
}

func ratesSnapshot(pctx pricingContext) models.ChargeRates {
	return models.ChargeRates{
		IVA:       pctx.rates.IVA,
		IIBB:      pctx.rates.IIBB,
		Ganancias: pctx.rates.Ganancias,
	}
}

func chargeSnapshotValues(payment *models.Payment, method *models.PaymentMethod, due date.Date) db.Values {
	values := db.Values{
		"payment_id":              payment.ID,
		"due_date":                due,
		"status":                  models.ChargeStatusPending,
		"amount_cents":            payment.AmountCents,
		"currency":                payment.Currency,
		"share_numerator":         payment.ShareNumerator,
		"share_denominator":       payment.ShareDenominator,
		"tax_type":                payment.TaxType,
		"global_charges_iva":      payment.GlobalChargesIVA,
		"variable_amount":         payment.VariableAmount,
		"payment_method_id":       nullableInt64(payment.PaymentMethodID),
		"payment_method_name":     "",
		"payment_method_type":     nil,
		"payment_method_usd_mode": nil,
	}
	if method != nil {
		values["payment_method_name"] = method.Name
		values["payment_method_type"] = method.Type
		values["payment_method_usd_mode"] = nullableString(method.USDMode)
	}
	return values
}

func chargeKey(paymentID int64, due date.Date) string {
	return strconv.FormatInt(paymentID, 10) + "|" + due.String()
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// PersistDue stores a pending charge for every due date that has arrived
// (including today) for active payments. It is idempotent and safe to run
// twice or from two workers at the same time: the (payment_id, due_date)
// unique index plus insert-or-ignore make duplicates impossible.
func PersistDue(ctx context.Context) (int, error) {
	today := Today(ctx)
	now := date.Now(ctx).UTC()
	inserted := 0

	err := db.TransactionWithAttempts(ctx, 5, func(txCtx context.Context) error {
		paymentsList, err := model.Query[models.Payment]().
			WhereEq("status", models.PaymentStatusActive).
			OrderBy("id").
			Get(txCtx)
		if err != nil {
			return err
		}

		// Load charges and pay methods once, so the whole pass runs the same
		// number of queries no matter how many payments are due.
		charges, err := model.Query[models.Charge]().Get(txCtx)
		if err != nil {
			return err
		}
		existing := make(map[string]bool, len(charges))
		for _, charge := range charges {
			existing[chargeKey(charge.PaymentID, charge.DueDate)] = true
		}
		methods, err := model.Query[models.PaymentMethod]().Get(txCtx)
		if err != nil {
			return err
		}
		methodByID := make(map[int64]models.PaymentMethod, len(methods))
		for _, method := range methods {
			methodByID[method.ID] = method
		}

		rows := make([]db.Values, 0)
		for i := range paymentsList {
			payment := &paymentsList[i]
			anchor := toSchedule(payment.NextDate)
			var end schedule.Date
			if payment.EndDate != nil {
				end = toSchedule(*payment.EndDate)
			}
			sched, err := schedule.New(anchor, int(payment.EveryMonths), end)
			if err != nil {
				return err
			}
			dueDates := sched.Dates(anchor, toSchedule(today))
			if len(dueDates) == 0 {
				continue
			}

			var method *models.PaymentMethod
			if payment.PaymentMethodID != nil {
				if found, ok := methodByID[*payment.PaymentMethodID]; ok {
					method = &found
				}
			}

			for _, due := range dueDates {
				dueDate := fromSchedule(due)
				if existing[chargeKey(payment.ID, dueDate)] {
					continue
				}
				values := chargeSnapshotValues(payment, method, dueDate)
				values["created_at"] = now
				values["updated_at"] = now
				rows = append(rows, values)
			}
		}
		if len(rows) == 0 {
			return nil
		}
		if _, err := db.Table("charges").InsertOrIgnore(txCtx, rows...); err != nil {
			return err
		}
		inserted = len(rows)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return inserted, nil
}

// ChargePaymentForm is the confirmation form for a charge. Blank fields use
// the current estimate, so accepting the proposed amount takes one tap.
type ChargePaymentForm struct {
	PaidOn    string `json:"fecha_pago"`
	Amount    string `json:"importe"`
	USD       string `json:"usd"`
	Taxes     string `json:"impuestos"`
	Ganancias string `json:"ganancias"`
	DueDate   string `json:"vencimiento"`
}

func (f *ChargePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaidOn, rule.Func(func(_ context.Context, field validation.Field) error {
			raw := strings.TrimSpace(field.String())
			if raw == "" {
				return nil
			}
			if _, err := date.Parse(raw); err != nil {
				return field.Fail("Ingresá una fecha de pago válida.")
			}
			return nil
		})).Label("fecha de pago"),
		rule.Field(&f.Amount,
			rule.Func(func(_ context.Context, field validation.Field) error {
				return validateOptionalAmount(field, false)
			}),
		).Label("importe"),
		rule.Field(&f.USD,
			rule.Func(func(_ context.Context, field validation.Field) error {
				return validateOptionalAmount(field, false)
			}),
		).Label("dólares"),
		rule.Field(&f.Taxes,
			rule.Func(func(_ context.Context, field validation.Field) error {
				return validateOptionalAmount(field, true)
			}),
		).Label("impuestos"),
		rule.Field(&f.Ganancias,
			rule.Func(func(_ context.Context, field validation.Field) error {
				return validateOptionalAmount(field, true)
			}),
		).Label("ganancias"),
		rule.Field(&f.DueDate, rule.Func(func(_ context.Context, field validation.Field) error {
			raw := strings.TrimSpace(field.String())
			if raw == "" {
				return nil
			}
			if _, err := date.Parse(raw); err != nil {
				return field.Fail("Ingresá una fecha válida.")
			}
			return nil
		})).Label("vencimiento"),
	)
}

func validateOptionalAmount(field validation.Field, allowZero bool) error {
	raw := strings.TrimSpace(field.String())
	if raw == "" {
		return nil
	}
	cents, err := ParseAmount(raw)
	if err != nil {
		return field.Fail("Ingresá un importe válido.")
	}
	if cents < 0 || (!allowZero && cents == 0) {
		return field.Fail("El importe tiene que ser mayor a cero.")
	}
	return nil
}

func parseOptionalFormAmount(raw string) (*int64, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	cents, err := ParseAmount(text)
	if err != nil {
		return nil, err
	}
	return &cents, nil
}

func PayCharge(ctx context.Context, charge *models.Charge, form ChargePaymentForm) error {
	return db.TransactionWithAttempts(ctx, 5, func(txCtx context.Context) error {
		fresh, err := model.Find[models.Charge](txCtx, charge.ID)
		if err != nil {
			return err
		}
		if fresh.Status == models.ChargeStatusPaid {
			*charge = fresh
			return nil
		}
		if fresh.Status == models.ChargeStatusOmitted {
			return &FieldError{Field: "cobro", Message: "Deshaz la omisión antes de marcarlo como pagado."}
		}

		values, err := paymentValuesForCharge(txCtx, &fresh, form)
		if err != nil {
			return err
		}
		affected, err := db.Table("charges").
			WhereEq("id", fresh.ID).
			WhereEq("status", models.ChargeStatusPending).
			Update(txCtx, values)
		if err != nil {
			return err
		}
		if affected == 0 {
			reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
			if err != nil {
				return err
			}
			if reloaded.Status == models.ChargeStatusPaid {
				*charge = reloaded
				return nil
			}
			if reloaded.Status == models.ChargeStatusOmitted {
				return &FieldError{Field: "cobro", Message: "Deshaz la omisión antes de marcarlo como pagado."}
			}
			return errors.New("no se pudo confirmar el cobro")
		}
		reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
		if err != nil {
			return err
		}
		*charge = reloaded
		return nil
	})
}

func PayAdvance(ctx context.Context, payment *models.Payment, form ChargePaymentForm) error {
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	today := Today(ctx)
	now := date.Now(ctx).UTC()
	return db.TransactionWithAttempts(ctx, 5, func(txCtx context.Context) error {
		due, ok, err := advanceDueDate(txCtx, payment, today, form.DueDate)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNoNextDate
		}

		charge, err := model.Query[models.Charge]().
			WhereEq("payment_id", payment.ID).
			WhereEq("due_date", due).
			First(txCtx)
		if db.IsNotFound(err) {
			var method *models.PaymentMethod
			if payment.PaymentMethodID != nil {
				found, findErr := model.Find[models.PaymentMethod](txCtx, *payment.PaymentMethodID)
				if findErr != nil && !db.IsNotFound(findErr) {
					return findErr
				}
				if findErr == nil {
					method = &found
				}
			}
			values := chargeSnapshotValues(payment, method, due)
			values["created_at"] = now
			values["updated_at"] = now
			if _, err := db.Table("charges").InsertOrIgnore(txCtx, values); err != nil {
				return err
			}
			charge, err = model.Query[models.Charge]().
				WhereEq("payment_id", payment.ID).
				WhereEq("due_date", due).
				First(txCtx)
		}
		if err != nil {
			return err
		}
		if charge.Status == models.ChargeStatusPaid {
			return nil
		}
		if charge.Status == models.ChargeStatusOmitted {
			return &FieldError{Field: "cobro", Message: "Deshaz la omisión antes de marcarlo como pagado."}
		}

		values, err := paymentValuesForCharge(txCtx, &charge, form)
		if err != nil {
			return err
		}
		affected, err := db.Table("charges").
			WhereEq("id", charge.ID).
			WhereEq("status", models.ChargeStatusPending).
			Update(txCtx, values)
		if err != nil {
			return err
		}
		if affected == 0 {
			reloaded, err := model.Find[models.Charge](txCtx, charge.ID)
			if err != nil {
				return err
			}
			if reloaded.Status == models.ChargeStatusPaid {
				return nil
			}
			return errors.New("no se pudo confirmar el cobro")
		}
		return nil
	})
}

func paymentValuesForCharge(ctx context.Context, charge *models.Charge, form ChargePaymentForm) (db.Values, error) {
	today := Today(ctx)
	paidOn := today
	if raw := strings.TrimSpace(form.PaidOn); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil {
			return nil, &FieldError{Field: "fecha_pago", Message: "Ingresá una fecha de pago válida."}
		}
		if parsed.After(today) {
			return nil, &FieldError{Field: "fecha_pago", Message: "La fecha de pago no puede ser futura."}
		}
		paidOn = parsed
	}

	pctx, err := loadPricingContext(ctx)
	if err != nil {
		return nil, err
	}
	est, err := estimateCharge(ctx, charge, pctx)
	if err != nil {
		return nil, err
	}

	amount, err := parseOptionalFormAmount(form.Amount)
	if err != nil {
		return nil, &FieldError{Field: "importe", Message: "Ingresá un importe válido."}
	}
	usd, err := parseOptionalFormAmount(form.USD)
	if err != nil {
		return nil, &FieldError{Field: "usd", Message: "Ingresá un importe válido."}
	}
	taxesAmount, err := parseOptionalFormAmount(form.Taxes)
	if err != nil {
		return nil, &FieldError{Field: "impuestos", Message: "Ingresá un importe válido."}
	}
	gananciasOverride, err := parseOptionalFormAmount(form.Ganancias)
	if err != nil {
		return nil, &FieldError{Field: "ganancias", Message: "Ingresá un importe válido."}
	}

	methodCode := paymentmethods.PricingMethod(chargePaymentMethod(charge))
	estimatedTotal := int64(0)
	if est.status == "ok" {
		estimatedTotal = est.result.TotalARS
	}

	var paidTotal int64
	var paidUSD *int64
	var paidTaxes *int64
	var breakdown models.ChargeBreakdown
	if methodCode == pricing.LocalUSD {
		if usd == nil {
			if est.status != "ok" || est.result.USDPaid <= 0 {
				return nil, &FieldError{Field: "usd", Message: "Ingresá los dólares pagados."}
			}
			value := est.result.USDPaid
			usd = &value
		}
		if *usd <= 0 {
			return nil, &FieldError{Field: "usd", Message: "Los dólares pagados tienen que ser mayores a cero."}
		}
		ganancias := int64(0)
		if est.status == "ok" {
			ganancias = est.result.Ganancias
		}
		if gananciasOverride != nil {
			if *gananciasOverride < 0 {
				return nil, &FieldError{Field: "ganancias", Message: "Las ganancias no pueden ser negativas."}
			}
			ganancias = *gananciasOverride
		}
		if taxesAmount == nil {
			if est.status != "ok" {
				return nil, &FieldError{Field: "impuestos", Message: "Ingresá los pesos pagados de impuestos."}
			}
			value := est.result.Taxes() - est.result.Ganancias + ganancias
			if value < 0 {
				value = 0
			}
			taxesAmount = &value
		}
		if *taxesAmount < 0 {
			return nil, &FieldError{Field: "impuestos", Message: "Los impuestos no pueden ser negativos."}
		}
		if *taxesAmount < ganancias {
			return nil, &FieldError{Field: "impuestos", Message: "Los impuestos no pueden ser menores a Ganancias."}
		}
		if pctx.quotes.MEP <= 0 {
			return nil, &FieldError{Field: "cobro", Message: "Falta la cotización del dólar MEP."}
		}
		base, err := mulDivHalfUp(*usd, pctx.quotes.MEP, 100)
		if err != nil {
			return nil, err
		}
		iva, iibb := splitLocalUSDTaxes(*taxesAmount-ganancias, est)
		breakdown = models.ChargeBreakdown{
			BaseARS:   base,
			IVA:       iva,
			IIBB:      iibb,
			Ganancias: ganancias,
			Taxes:     *taxesAmount,
			TotalARS:  base + *taxesAmount,
			USDPaid:   *usd,
			Estimated: est.estimated,
		}
		paidTotal = breakdown.TotalARS
		paidUSD = usd
		paidTaxes = taxesAmount
	} else {
		if est.status == "ok" {
			breakdown = breakdownFromResult(est.result)
		}
		ganancias := breakdown.Ganancias
		if gananciasOverride != nil {
			if *gananciasOverride < 0 {
				return nil, &FieldError{Field: "ganancias", Message: "Las ganancias no pueden ser negativas."}
			}
			ganancias = *gananciasOverride
		}
		if amount == nil {
			if est.status != "ok" {
				return nil, &FieldError{Field: "importe", Message: "Ingresá el importe pagado."}
			}
			diff := ganancias - breakdown.Ganancias
			paidTotal = est.result.TotalARS + diff
			if paidTotal < 0 {
				paidTotal = 0
			}
		} else {
			if *amount <= 0 {
				return nil, &FieldError{Field: "importe", Message: "El importe pagado tiene que ser mayor a cero."}
			}
			paidTotal = *amount
		}
		breakdown.Ganancias = ganancias
		breakdown.Taxes = breakdown.IVA + breakdown.IIBB + breakdown.Ganancias
		breakdown.TotalARS = paidTotal
		breakdown.Estimated = est.estimated
	}

	now := date.Now(ctx).UTC()
	return db.Values{
		"status":                models.ChargeStatusPaid,
		"paid_on":               paidOn,
		"omitted_on":            nil,
		"estimated_total_cents": estimatedTotal,
		"paid_total_cents":      paidTotal,
		"paid_usd_cents":        nullableInt64(paidUSD),
		"paid_taxes_cents":      nullableInt64(paidTaxes),
		"breakdown":             db.NewJSON(breakdown),
		"quotes":                db.NewJSON(quotesSnapshot(pctx)),
		"rates":                 db.NewJSON(ratesSnapshot(pctx)),
		"updated_at":            now,
	}, nil
}

func splitLocalUSDTaxes(total int64, est estimate) (int64, int64) {
	if est.status == "ok" {
		original := est.result.IVA + est.result.IIBB
		if original > 0 && total == original {
			return est.result.IVA, est.result.IIBB
		}
		if original > 0 {
			iva, err := mulDivHalfUp(total, est.result.IVA, original)
			if err == nil {
				return iva, total - iva
			}
		}
	}
	return total, 0
}

func OmitCharge(ctx context.Context, charge *models.Charge) error {
	return db.TransactionWithAttempts(ctx, 5, func(txCtx context.Context) error {
		fresh, err := model.Find[models.Charge](txCtx, charge.ID)
		if err != nil {
			return err
		}
		if fresh.Status == models.ChargeStatusOmitted {
			*charge = fresh
			return nil
		}
		if fresh.Status == models.ChargeStatusPaid {
			*charge = fresh
			return nil
		}
		today := Today(ctx)
		affected, err := db.Table("charges").
			WhereEq("id", fresh.ID).
			WhereEq("status", models.ChargeStatusPending).
			Update(txCtx, db.Values{
				"status":     models.ChargeStatusOmitted,
				"omitted_on": today,
				"updated_at": date.Now(ctx).UTC(),
			})
		if err != nil {
			return err
		}
		if affected == 0 {
			reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
			if err != nil {
				return err
			}
			if reloaded.Status == models.ChargeStatusOmitted || reloaded.Status == models.ChargeStatusPaid {
				*charge = reloaded
				return nil
			}
		}
		reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
		if err != nil {
			return err
		}
		*charge = reloaded
		return nil
	})
}

func UndoCharge(ctx context.Context, charge *models.Charge) error {
	return db.TransactionWithAttempts(ctx, 5, func(txCtx context.Context) error {
		fresh, err := model.Find[models.Charge](txCtx, charge.ID)
		if err != nil {
			return err
		}
		if fresh.Status == models.ChargeStatusPending {
			*charge = fresh
			return nil
		}
		affected, err := db.Table("charges").
			WhereEq("id", fresh.ID).
			WhereIn("status", []string{models.ChargeStatusPaid, models.ChargeStatusOmitted}).
			Update(txCtx, db.Values{
				"status":                models.ChargeStatusPending,
				"paid_on":               nil,
				"omitted_on":            nil,
				"estimated_total_cents": int64(0),
				"paid_total_cents":      nil,
				"paid_usd_cents":        nil,
				"paid_taxes_cents":      nil,
				"breakdown":             nil,
				"quotes":                nil,
				"rates":                 nil,
				"updated_at":            date.Now(ctx).UTC(),
			})
		if err != nil {
			return err
		}
		if affected == 0 {
			reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
			if err != nil {
				return err
			}
			if reloaded.Status == models.ChargeStatusPending {
				*charge = reloaded
				return nil
			}
		}
		reloaded, err := model.Find[models.Charge](txCtx, fresh.ID)
		if err != nil {
			return err
		}
		*charge = reloaded
		return nil
	})
}

func ChargeState(charge *models.Charge, today date.Date) (string, string) {
	switch charge.Status {
	case models.ChargeStatusPaid:
		return "paid", "Pagado"
	case models.ChargeStatusOmitted:
		return "omitted", "Omitido"
	}
	if charge.DueDate.Before(today) {
		return "overdue", "Por confirmar"
	}
	if charge.DueDate == today {
		return "due_today", "Vence hoy"
	}
	return "upcoming", "Próximo"
}

func advanceDueDate(ctx context.Context, payment *models.Payment, today date.Date, raw string) (date.Date, bool, error) {
	sched, err := paymentSchedule(payment)
	if err != nil {
		return date.Date{}, false, err
	}
	text := strings.TrimSpace(raw)
	if text == "" {
		next, ok := sched.Next(toSchedule(today.AddDays(1)))
		if !ok {
			return date.Date{}, false, nil
		}
		return fromSchedule(next), true, nil
	}
	requested, err := date.Parse(text)
	if err != nil {
		return date.Date{}, false, &FieldError{Field: "vencimiento", Message: "Ingresá una fecha válida."}
	}
	if !requested.After(today) {
		return date.Date{}, false, &FieldError{Field: "vencimiento", Message: "El cobro adelantado tiene que ser futuro."}
	}
	matches := sched.Dates(toSchedule(requested), toSchedule(requested))
	if len(matches) != 1 {
		return date.Date{}, false, &FieldError{Field: "vencimiento", Message: "Esa fecha no corresponde al pago."}
	}
	return requested, true, nil
}

func paymentSchedule(payment *models.Payment) (schedule.Schedule, error) {
	var end schedule.Date
	if payment.EndDate != nil {
		end = toSchedule(*payment.EndDate)
	}
	return schedule.New(toSchedule(payment.NextDate), int(payment.EveryMonths), end)
}

func nextUnsettledDate(ctx context.Context, payment *models.Payment, from date.Date, strict bool) (date.Date, bool, error) {
	sched, err := paymentSchedule(payment)
	if err != nil {
		return date.Date{}, false, err
	}
	start := from
	if strict {
		start = from.AddDays(1)
	}
	next, ok := sched.Next(toSchedule(start))
	for ok {
		candidate := fromSchedule(next)
		charge, err := model.Query[models.Charge]().
			WhereEq("payment_id", payment.ID).
			WhereEq("due_date", candidate).
			First(ctx)
		if db.IsNotFound(err) {
			return candidate, true, nil
		}
		if err != nil {
			return date.Date{}, false, err
		}
		if charge.Status == models.ChargeStatusPending && !strict {
			return candidate, true, nil
		}
		next, ok = sched.Next(toSchedule(candidate.AddDays(1)))
	}
	return date.Date{}, false, nil
}

func FormatPercent(bps int64) string { return taxes.FormatPercent(bps) }

func mulDivHalfUp(a, b, d int64) (int64, error) {
	if a < 0 || b < 0 || d <= 0 {
		return 0, errors.New("importe inválido")
	}
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(d/2), 0)
	var overflow uint64
	hi, overflow = bits.Add64(hi, 0, carry)
	if overflow != 0 || hi >= uint64(d) {
		return 0, errors.New("importe demasiado grande")
	}
	quotient, _ := bits.Div64(hi, lo, uint64(d))
	if quotient > math.MaxInt64 {
		return 0, errors.New("importe demasiado grande")
	}
	return int64(quotient), nil
}
