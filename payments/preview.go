package payments

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/rates"
	"app/taxes"
)

type PreviewInput struct {
	Amount           int64
	Currency         pricing.Currency
	PaymentMethod    *models.PaymentMethod
	TaxType          pricing.TaxType
	VariableAmount   bool
	Share            pricing.Share
	GlobalChargesIVA bool
}

type Preview struct {
	Status       string `json:"status"`
	TotalCents   int64  `json:"total_cents"`
	Total        string `json:"total"`
	Estimated    bool   `json:"estimated"`
	MissingQuote string `json:"missing_quote,omitempty"`
}

func CalculatePreview(ctx context.Context, input PreviewInput) (Preview, error) {
	taxRates, err := taxes.Load(ctx)
	if err != nil {
		return Preview{}, err
	}
	latest, err := rates.Latest(ctx)
	if err != nil {
		return Preview{}, err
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

	method := pricing.Unknown
	if input.PaymentMethod != nil {
		method = paymentmethods.PricingMethod(*input.PaymentMethod)
	}
	result, err := pricing.Calculate(pricing.Input{
		Amount:           input.Amount,
		Currency:         input.Currency,
		Share:            input.Share,
		TaxType:          input.TaxType,
		PaymentMethod:    method,
		GlobalChargesIVA: input.GlobalChargesIVA,
		Quotes:           quotes,
		Rates:            taxRates,
	})
	if err != nil {
		var missing *pricing.MissingQuoteError
		if errors.As(err, &missing) {
			return Preview{
				Status:       "missing_quote",
				MissingQuote: string(missing.Quote),
			}, nil
		}
		return Preview{}, err
	}

	return Preview{
		Status:     "ok",
		TotalCents: result.TotalARS,
		Total:      FormatARS(result.TotalARS),
		Estimated:  result.Estimated || input.VariableAmount,
	}, nil
}

func PreviewFromForm(ctx context.Context, form *PreviewForm) (Preview, error) {
	amount, err := ParseAmount(form.Amount)
	if err != nil {
		return Preview{}, err
	}
	currency := pricing.Currency(strings.TrimSpace(form.Currency))
	taxType := pricing.TaxType(strings.TrimSpace(form.TaxType))
	if taxType == "" {
		taxType = DefaultTaxType(currency)
	}

	var method *models.PaymentMethod
	if raw := strings.TrimSpace(form.PaymentMethod); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return Preview{}, err
		}
		found, err := model.Find[models.PaymentMethod](ctx, id)
		if err != nil {
			return Preview{}, err
		}
		method = &found
	}

	denominator := shareDenominatorOrDefault(form.ShareDenominator)
	numerator := shareNumeratorOrDefault(form.ShareNumerator, form.ShareDenominator)
	return CalculatePreview(ctx, PreviewInput{
		Amount:           amount,
		Currency:         currency,
		PaymentMethod:    method,
		TaxType:          taxType,
		VariableAmount:   form.VariableAmount,
		Share:            pricing.Share{Numerator: int64(numerator), Denominator: int64(denominator)},
		GlobalChargesIVA: form.GlobalChargesIVA && taxType == pricing.TaxExterior,
	})
}

func PreviewForFormPayment(ctx context.Context, payment *models.Payment) (Preview, error) {
	var method *models.PaymentMethod
	if payment.PaymentMethodID != nil {
		found, err := model.Find[models.PaymentMethod](ctx, *payment.PaymentMethodID)
		if err != nil {
			return Preview{}, err
		}
		method = &found
	}
	return PreviewForPayment(ctx, payment, method)
}
