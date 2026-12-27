package payments

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/internal/schedule"
	"app/models"
	"app/paymentmethods"
)

type PayDefaults struct {
	PaidOn    string `json:"fecha_pago"`
	Amount    string `json:"importe"`
	USD       string `json:"usd"`
	Taxes     string `json:"impuestos"`
	Ganancias string `json:"ganancias"`
	DueDate   string `json:"vencimiento,omitempty"`
}

type ChargeQuotesView struct {
	Oficial string `json:"oficial"`
	MEP     string `json:"mep"`
	Cripto  string `json:"cripto"`
}

type ChargeRatesView struct {
	IVA       string `json:"iva"`
	IIBB      string `json:"iibb"`
	Ganancias string `json:"ganancias"`
}

type ChargeItem struct {
	ID                  int64             `json:"id"`
	DueDate             string            `json:"due_date"`
	State               string            `json:"state"`
	StateLabel          string            `json:"state_label"`
	Status              string            `json:"status"`
	IsLocalUSD          bool              `json:"is_local_usd"`
	MethodName          string            `json:"method_name"`
	Price               PriceView         `json:"price"`
	EstimatedTotalCents int64             `json:"estimated_total_cents"`
	EstimatedTotal      string            `json:"estimated_total"`
	PaidTotalCents      int64             `json:"paid_total_cents"`
	PaidTotal           string            `json:"paid_total"`
	PaidUSDCents        int64             `json:"paid_usd_cents"`
	PaidUSD             string            `json:"paid_usd"`
	PaidTaxesCents      int64             `json:"paid_taxes_cents"`
	PaidTaxes           string            `json:"paid_taxes"`
	PaidOn              string            `json:"paid_on"`
	OmittedOn           string            `json:"omitted_on"`
	DifferenceCents     int64             `json:"difference_cents"`
	Difference          string            `json:"difference"`
	Rates               *ChargeRatesView  `json:"rates,omitempty"`
	Quotes              *ChargeQuotesView `json:"quotes,omitempty"`
	CanPay              bool              `json:"can_pay"`
	CanOmit             bool              `json:"can_omit"`
	CanUndo             bool              `json:"can_undo"`
	Defaults            PayDefaults       `json:"defaults"`
}

type PaymentDetailView struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	Amount                string `json:"amount"`
	AmountCents           int64  `json:"amount_cents"`
	Currency              string `json:"currency"`
	NextDate              string `json:"next_date"`
	NextState             string `json:"next_state"`
	NextStateLabel        string `json:"next_state_label"`
	EveryMonths           int64  `json:"every_months"`
	Frequency             string `json:"frequency"`
	Status                string `json:"status"`
	StatusLabel           string `json:"status_label"`
	TaxType               string `json:"tax_type"`
	VariableAmount        bool   `json:"variable_amount"`
	Shared                bool   `json:"shared"`
	ShareNumerator        int64  `json:"share_numerator"`
	ShareDenominator      int64  `json:"share_denominator"`
	PaymentMethodName     string `json:"payment_method_name"`
	PaymentMethodArchived bool   `json:"payment_method_archived"`
	IsLocalUSD            bool   `json:"is_local_usd"`
	TrialEndDate          string `json:"trial_end_date"`
	EndDate               string `json:"end_date"`
	CardDueDate           string `json:"card_due_date"`
}

type AdvanceView struct {
	DueDate    string      `json:"due_date"`
	Price      PriceView   `json:"price"`
	IsLocalUSD bool        `json:"is_local_usd"`
	Defaults   PayDefaults `json:"defaults"`
}

type DetailProps struct {
	Payment     PaymentDetailView `json:"payment"`
	Price       PriceView         `json:"price"`
	NextDate    string            `json:"next_date"`
	CardDueDate string            `json:"card_due_date"`
	Pending     []ChargeItem      `json:"pending"`
	Advance     *AdvanceView      `json:"advance"`
	History     []ChargeItem      `json:"history"`
	Today       string            `json:"today"`
	Comparison  *ComparisonView   `json:"comparison"`
}

func Detail(ctx context.Context, payment *models.Payment) (DetailProps, error) {
	pctx, err := loadPricingContext(ctx)
	if err != nil {
		return DetailProps{}, err
	}
	today := Today(ctx)

	var method *models.PaymentMethod
	if payment.PaymentMethodID != nil {
		found, findErr := model.Find[models.PaymentMethod](ctx, *payment.PaymentMethodID)
		if findErr != nil && !db.IsNotFound(findErr) {
			return DetailProps{}, findErr
		}
		if findErr == nil {
			method = &found
		}
	}

	priceEstimate, err := estimatePayment(ctx, payment, pctx, method)
	if err != nil {
		return DetailProps{}, err
	}
	comparison, err := comparisonForPayment(payment, method, pctx)
	if err != nil {
		return DetailProps{}, err
	}

	nextDue, hasNext, err := nextUnsettledDate(ctx, payment, today, false)
	if err != nil {
		return DetailProps{}, err
	}
	if payment.Status == models.PaymentStatusEnded {
		hasNext = false
	}
	nextDate := ""
	nextState := ""
	nextStateLabel := ""
	if hasNext {
		nextDate = nextDue.String()
		if nextDue == today {
			nextState, nextStateLabel = "due_today", "Vence hoy"
		} else {
			nextState, nextStateLabel = "upcoming", "Próximo"
		}
	}

	cardDue := ""
	if hasNext && method != nil && method.ClosingDay != nil && method.DueDay != nil {
		due, cardErr := schedule.CardDue(*method.ClosingDay, *method.DueDay, toSchedule(nextDue))
		if cardErr == nil {
			cardDue = fromSchedule(due).String()
		}
	}

	paymentView := PaymentDetailView{
		ID:               payment.ID,
		Name:             payment.Name,
		Amount:           FormatAmount(payment.AmountCents, pricing.Currency(payment.Currency)),
		AmountCents:      payment.AmountCents,
		Currency:         payment.Currency,
		NextDate:         nextDate,
		NextState:        nextState,
		NextStateLabel:   nextStateLabel,
		EveryMonths:      payment.EveryMonths,
		Frequency:        FrequencyLabel(payment.EveryMonths),
		Status:           payment.Status,
		StatusLabel:      StatusLabel(payment.Status),
		TaxType:          payment.TaxType,
		VariableAmount:   payment.VariableAmount,
		Shared:           payment.ShareDenominator > 1,
		ShareNumerator:   payment.ShareNumerator,
		ShareDenominator: payment.ShareDenominator,
		IsLocalUSD:       method != nil && paymentmethods.PricingMethod(*method) == pricing.LocalUSD,
		CardDueDate:      cardDue,
	}
	if payment.TrialEndDate != nil {
		paymentView.TrialEndDate = payment.TrialEndDate.String()
	}
	if payment.EndDate != nil {
		paymentView.EndDate = payment.EndDate.String()
	}
	if method != nil {
		paymentView.PaymentMethodName = method.Name
		paymentView.PaymentMethodArchived = method.Archived()
	}

	charges, err := model.Query[models.Charge]().
		WhereEq("payment_id", payment.ID).
		OrderBy("due_date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return DetailProps{}, err
	}

	pending := make([]ChargeItem, 0)
	history := make([]ChargeItem, 0)
	for i := range charges {
		charge := &charges[i]
		item, err := chargeItem(ctx, charge, pctx, today)
		if err != nil {
			return DetailProps{}, err
		}
		if charge.Status == models.ChargeStatusPending {
			pending = append(pending, item)
		} else {
			history = append(history, item)
		}
	}
	// History shows newest first.
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}

	var advance *AdvanceView
	if payment.Status != models.PaymentStatusEnded {
		advanceDue, ok, err := nextUnsettledDate(ctx, payment, today, true)
		if err != nil {
			return DetailProps{}, err
		}
		if ok {
			advEstimate, err := estimatePayment(ctx, payment, pctx, method)
			if err != nil {
				return DetailProps{}, err
			}
			advance = &AdvanceView{
				DueDate:    advanceDue.String(),
				Price:      priceViewFromEstimate(advEstimate),
				IsLocalUSD: paymentView.IsLocalUSD,
				Defaults:   payDefaults(advEstimate, paymentView.IsLocalUSD, today, advanceDue.String()),
			}
		}
	}

	return DetailProps{
		Payment:     paymentView,
		Price:       priceViewFromEstimate(priceEstimate),
		NextDate:    nextDate,
		CardDueDate: cardDue,
		Pending:     pending,
		Advance:     advance,
		History:     history,
		Today:       today.String(),
		Comparison:  comparison,
	}, nil
}

func chargeItem(ctx context.Context, charge *models.Charge, pctx pricingContext, today date.Date) (ChargeItem, error) {
	state, label := ChargeState(charge, today)
	isLocalUSD := paymentmethods.PricingMethod(chargePaymentMethod(charge)) == pricing.LocalUSD
	item := ChargeItem{
		ID:         charge.ID,
		DueDate:    charge.DueDate.String(),
		State:      state,
		StateLabel: label,
		Status:     charge.Status,
		IsLocalUSD: isLocalUSD,
		MethodName: charge.PaymentMethodName,
		CanPay:     charge.Status == models.ChargeStatusPending,
		CanOmit:    charge.Status == models.ChargeStatusPending,
		CanUndo:    charge.Status == models.ChargeStatusPaid || charge.Status == models.ChargeStatusOmitted,
		Defaults:   PayDefaults{PaidOn: today.String()},
	}

	switch charge.Status {
	case models.ChargeStatusPending:
		est, err := estimateCharge(ctx, charge, pctx)
		if err != nil {
			return ChargeItem{}, err
		}
		item.Price = priceViewFromEstimate(est)
		item.Defaults = payDefaults(est, isLocalUSD, today, "")
	case models.ChargeStatusPaid:
		paidTotal := int64(0)
		if charge.PaidTotalCents != nil {
			paidTotal = *charge.PaidTotalCents
		}
		var breakdown models.ChargeBreakdown
		if charge.Breakdown != nil {
			breakdown = charge.Breakdown.V
		}
		breakdown.TotalARS = paidTotal
		item.Price = priceViewFromBreakdown(breakdown)
		item.EstimatedTotalCents = charge.EstimatedTotalCents
		item.EstimatedTotal = FormatARS(charge.EstimatedTotalCents)
		item.PaidTotalCents = paidTotal
		item.PaidTotal = FormatARS(paidTotal)
		if charge.PaidUSDCents != nil {
			item.PaidUSDCents = *charge.PaidUSDCents
			item.PaidUSD = FormatAmount(*charge.PaidUSDCents, pricing.USD)
		}
		if charge.PaidTaxesCents != nil {
			item.PaidTaxesCents = *charge.PaidTaxesCents
			item.PaidTaxes = FormatARS(*charge.PaidTaxesCents)
		}
		if charge.PaidOn != nil {
			item.PaidOn = charge.PaidOn.String()
		}
		item.DifferenceCents = paidTotal - charge.EstimatedTotalCents
		item.Difference = FormatSignedARS(item.DifferenceCents)
		if charge.Rates != nil {
			item.Rates = &ChargeRatesView{
				IVA:       FormatPercent(charge.Rates.V.IVA),
				IIBB:      FormatPercent(charge.Rates.V.IIBB),
				Ganancias: FormatPercent(charge.Rates.V.Ganancias),
			}
		}
		if charge.Quotes != nil {
			item.Quotes = &ChargeQuotesView{
				Oficial: FormatARS(charge.Quotes.V.Oficial),
				MEP:     FormatARS(charge.Quotes.V.MEP),
				Cripto:  FormatARS(charge.Quotes.V.Cripto),
			}
		}
	case models.ChargeStatusOmitted:
		if charge.OmittedOn != nil {
			item.OmittedOn = charge.OmittedOn.String()
		}
		est, err := estimateCharge(ctx, charge, pctx)
		if err != nil {
			return ChargeItem{}, err
		}
		item.Price = priceViewFromEstimate(est)
		item.EstimatedTotalCents = est.result.TotalARS
		item.EstimatedTotal = FormatARS(est.result.TotalARS)
		item.Difference = ""
	}
	return item, nil
}

func payDefaults(est estimate, localUSD bool, today date.Date, advanceDue string) PayDefaults {
	defaults := PayDefaults{PaidOn: today.String(), DueDate: advanceDue}
	if est.status != "ok" {
		return defaults
	}
	if localUSD {
		defaults.USD = FormatAmountInput(est.result.USDPaid)
		defaults.Taxes = FormatAmountInput(est.result.Taxes())
		defaults.Ganancias = FormatAmountInput(est.result.Ganancias)
		return defaults
	}
	defaults.Amount = FormatAmountInput(est.result.TotalARS)
	defaults.Ganancias = FormatAmountInput(est.result.Ganancias)
	return defaults
}
