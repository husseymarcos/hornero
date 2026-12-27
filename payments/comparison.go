package payments

import (
	"errors"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/rates"
)

const (
	compareLocalARS = "local_ars"
	compareLocalUSD = "local_usd"
	compareGlobal   = "global"
	compareUnknown  = "unknown"
)

// ComparisonQuoteView shows which quote and date each payment form uses.
type ComparisonQuoteView struct {
	House       string `json:"house"`
	Label       string `json:"label"`
	AmountCents int64  `json:"amount_cents"`
	Amount      string `json:"amount"`
	Date        string `json:"date"`
	Available   bool   `json:"available"`
}

// ComparisonOption is one way to pay an exterior USD payment.
type ComparisonOption struct {
	Key          string                `json:"key"`
	Label        string                `json:"label"`
	Status       string                `json:"status"`
	MissingQuote string                `json:"missing_quote,omitempty"`
	TotalCents   int64                 `json:"total_cents"`
	Total        string                `json:"total"`
	Current      bool                  `json:"current"`
	Cheapest     bool                  `json:"cheapest"`
	Estimated    bool                  `json:"estimated"`
	Quotes       []ComparisonQuoteView `json:"quotes"`
}

// ComparisonView compares the current payment form with the cheapest accepted
// one for an exterior digital service in USD.
type ComparisonView struct {
	CurrentKey    string             `json:"current_key"`
	CurrentLabel  string             `json:"current_label"`
	CheapestKey   string             `json:"cheapest_key,omitempty"`
	CheapestLabel string             `json:"cheapest_label,omitempty"`
	SavingsCents  int64              `json:"savings_cents"`
	Savings       string             `json:"savings"`
	Estimated     bool               `json:"estimated"`
	Options       []ComparisonOption `json:"options"`
}

type comparisonInput struct {
	Amount            int64
	Currency          pricing.Currency
	Share             pricing.Share
	TaxType           pricing.TaxType
	GlobalChargesIVA  bool
	AcceptsGlobalCard bool
	Current           pricing.PaymentMethod
}

type comparisonSpec struct {
	key    string
	label  string
	method pricing.PaymentMethod
}

func buildComparison(in comparisonInput, pctx pricingContext) (*ComparisonView, error) {
	if in.Currency != pricing.USD || in.TaxType != pricing.TaxExterior {
		return nil, nil
	}

	specs := []comparisonSpec{
		{compareLocalARS, "Tarjeta local en pesos", pricing.LocalARS},
		{compareLocalUSD, "Tarjeta local con tus dólares", pricing.LocalUSD},
	}
	if in.AcceptsGlobalCard {
		specs = append(specs, comparisonSpec{compareGlobal, "Tarjeta global", pricing.Global})
	}

	currentKey := comparisonKey(in.Current)
	estimated := in.Current == pricing.Unknown
	options := make([]ComparisonOption, 0, len(specs))

	for _, spec := range specs {
		option := ComparisonOption{
			Key:    spec.key,
			Label:  spec.label,
			Status: "ok",
			Quotes: quoteViewsForMethod(spec.method, pctx),
		}
		result, err := pricing.Calculate(pricing.Input{
			Amount:           in.Amount,
			Currency:         in.Currency,
			Share:            in.Share,
			TaxType:          in.TaxType,
			PaymentMethod:    spec.method,
			GlobalChargesIVA: in.GlobalChargesIVA,
			Quotes:           pctx.quotes,
			Rates:            pctx.rates,
		})
		if err != nil {
			var missing *pricing.MissingQuoteError
			if errors.As(err, &missing) {
				option.Status = "missing_quote"
				option.MissingQuote = string(missing.Quote)
			} else {
				return nil, err
			}
		} else {
			option.TotalCents = result.TotalARS
			option.Total = FormatARS(result.TotalARS)
		}

		isCurrent := in.Current == spec.method ||
			(in.Current == pricing.Unknown && spec.method == pricing.LocalARS)
		if isCurrent {
			option.Current = true
			if in.Current == pricing.Unknown {
				option.Estimated = true
			}
		}
		options = append(options, option)
	}

	view := &ComparisonView{
		CurrentKey:   currentKey,
		CurrentLabel: comparisonLabel(currentKey),
		Estimated:    estimated,
		Options:      options,
	}

	cheapestIndex := -1
	for i := range options {
		if options[i].Status != "ok" {
			continue
		}
		if cheapestIndex == -1 || options[i].TotalCents < options[cheapestIndex].TotalCents {
			cheapestIndex = i
		}
	}
	if cheapestIndex >= 0 {
		options[cheapestIndex].Cheapest = true
		view.CheapestKey = options[cheapestIndex].Key
		view.CheapestLabel = options[cheapestIndex].Label
	}

	currentIndex := -1
	for i := range options {
		if options[i].Current {
			currentIndex = i
			break
		}
	}
	if currentIndex >= 0 && cheapestIndex >= 0 && options[currentIndex].Status == "ok" {
		if diff := options[currentIndex].TotalCents - options[cheapestIndex].TotalCents; diff > 0 {
			view.SavingsCents = diff
		}
	}
	view.Savings = FormatARS(view.SavingsCents)
	return view, nil
}

func comparisonKey(method pricing.PaymentMethod) string {
	switch method {
	case pricing.LocalARS:
		return compareLocalARS
	case pricing.LocalUSD:
		return compareLocalUSD
	case pricing.Global:
		return compareGlobal
	default:
		return compareUnknown
	}
}

func comparisonLabel(key string) string {
	switch key {
	case compareLocalARS:
		return "Tarjeta local en pesos"
	case compareLocalUSD:
		return "Tarjeta local con tus dólares"
	case compareGlobal:
		return "Tarjeta global"
	default:
		return "No sé"
	}
}

func quoteViewsForMethod(method pricing.PaymentMethod, pctx pricingContext) []ComparisonQuoteView {
	type quoteSpec struct {
		house rates.House
		label string
	}
	var specs []quoteSpec
	switch method {
	case pricing.LocalARS:
		specs = []quoteSpec{{rates.Oficial, "Oficial"}}
	case pricing.LocalUSD:
		specs = []quoteSpec{{rates.MEP, "MEP"}, {rates.Oficial, "Oficial (impuestos)"}}
	case pricing.Global:
		specs = []quoteSpec{{rates.Cripto, "Cripto"}}
	}
	views := make([]ComparisonQuoteView, 0, len(specs))
	for _, spec := range specs {
		view := ComparisonQuoteView{House: string(spec.house), Label: spec.label}
		if quote, ok := pctx.latest[spec.house]; ok {
			view.Available = true
			view.AmountCents = quote.Cents
			view.Amount = FormatARS(quote.Cents)
			view.Date = quote.SourceUpdatedAt.In(BuenosAires).Format("2006-01-02")
		}
		views = append(views, view)
	}
	return views
}

func comparisonForPayment(payment *models.Payment, method *models.PaymentMethod, pctx pricingContext) (*ComparisonView, error) {
	current := pricing.Unknown
	if method != nil {
		current = paymentmethods.PricingMethod(*method)
	}
	return buildComparison(comparisonInput{
		Amount:            payment.AmountCents,
		Currency:          pricing.Currency(payment.Currency),
		Share:             pricing.Share{Numerator: payment.ShareNumerator, Denominator: payment.ShareDenominator},
		TaxType:           pricing.TaxType(payment.TaxType),
		GlobalChargesIVA:  payment.GlobalChargesIVA,
		AcceptsGlobalCard: payment.AcceptsGlobalCard,
		Current:           current,
	}, pctx)
}

func comparisonForCharge(charge *models.Charge, payment *models.Payment, pctx pricingContext) (*ComparisonView, error) {
	acceptsGlobal := payment != nil && payment.AcceptsGlobalCard
	return buildComparison(comparisonInput{
		Amount:            charge.AmountCents,
		Currency:          pricing.Currency(charge.Currency),
		Share:             pricing.Share{Numerator: charge.ShareNumerator, Denominator: charge.ShareDenominator},
		TaxType:           pricing.TaxType(charge.TaxType),
		GlobalChargesIVA:  charge.GlobalChargesIVA,
		AcceptsGlobalCard: acceptsGlobal,
		Current:           paymentmethods.PricingMethod(chargePaymentMethod(charge)),
	}, pctx)
}
