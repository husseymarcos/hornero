package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"

	"app/database/factories"
	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/payments"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "payments", Run: samplePayments, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Hornero"
	})

	return err
}

func samplePayments(ctx context.Context) error {
	visa, err := paymentmethods.Create(ctx, paymentmethods.New{
		Name:       "Visa",
		Type:       paymentmethods.TypeLocal,
		USDMode:    stringPointer(paymentmethods.USDModeARS),
		ClosingDay: intPointer(25),
		DueDay:     intPointer(5),
	})
	if err != nil {
		return err
	}
	cash, err := paymentmethods.Create(ctx, paymentmethods.New{
		Name: "Efectivo",
		Type: paymentmethods.TypeOther,
	})
	if err != nil {
		return err
	}

	today := payments.Today(ctx)
	samples := []payments.New{
		{
			Name:             "Alquiler",
			AmountCents:      60000000,
			Currency:         pricing.ARS,
			NextDate:         today.AddDays(10),
			EveryMonths:      1,
			PaymentMethodID:  &cash.ID,
			TaxType:          pricing.TaxLocal,
			ShareNumerator:   1,
			ShareDenominator: 1,
		},
		{
			Name:              "Streaming de video",
			AmountCents:       1000,
			Currency:          pricing.USD,
			NextDate:          today.AddDays(5),
			EveryMonths:       1,
			PaymentMethodID:   &visa.ID,
			TaxType:           pricing.TaxExterior,
			AcceptsGlobalCard: true,
			ShareNumerator:    1,
			ShareDenominator:  1,
		},
		{
			Name:             "Gimnasio",
			AmountCents:      3500000,
			Currency:         pricing.ARS,
			NextDate:         today.AddDays(15),
			EveryMonths:      1,
			PaymentMethodID:  &cash.ID,
			TaxType:          pricing.TaxLocal,
			VariableAmount:   true,
			ShareNumerator:   1,
			ShareDenominator: 1,
		},
		{
			Name:             "Seguro del hogar",
			AmountCents:      24000000,
			Currency:         pricing.ARS,
			NextDate:         today.AddDays(45),
			EveryMonths:      12,
			PaymentMethodID:  &visa.ID,
			TaxType:          pricing.TaxLocal,
			ShareNumerator:   1,
			ShareDenominator: 1,
		},
		{
			Name:             "Internet compartido",
			AmountCents:      4500000,
			Currency:         pricing.ARS,
			NextDate:         today.AddDays(20),
			EveryMonths:      1,
			PaymentMethodID:  &visa.ID,
			TaxType:          pricing.TaxLocal,
			ShareNumerator:   1,
			ShareDenominator: 3,
		},
		{
			Name:             "Música en prueba",
			AmountCents:      699,
			Currency:         pricing.USD,
			NextDate:         today.AddDays(20),
			EveryMonths:      1,
			PaymentMethodID:  &visa.ID,
			TaxType:          pricing.TaxExterior,
			TrialEndDate:     datePointer(today.AddDays(20)),
			ShareNumerator:   1,
			ShareDenominator: 1,
		},
	}
	for _, sample := range samples {
		if _, err := payments.Create(ctx, sample); err != nil {
			return err
		}
	}
	return nil
}

func stringPointer(value string) *string { return &value }
func intPointer(value int) *int          { return &value }
func datePointer(value date.Date) *date.Date {
	return &value
}
