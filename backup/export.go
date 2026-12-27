package backup

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/taxes"
)

func Export(ctx context.Context) (Document, error) {
	doc := Document{
		FormatVersion:  FormatVersion,
		ExportedAt:     date.Now(ctx).UTC(),
		PaymentMethods: make([]PaymentMethod, 0),
		Payments:       make([]Payment, 0),
		Charges:        make([]Charge, 0),
		Rates:          make([]Rate, 0),
	}

	err := db.Transaction(ctx, func(txCtx context.Context) error {
		settings, err := exportSettings(txCtx)
		if err != nil {
			return err
		}
		doc.Settings = &settings

		methods, err := model.Query[models.PaymentMethod]().OrderBy("id").Get(txCtx)
		if err != nil {
			return err
		}
		for _, method := range methods {
			doc.PaymentMethods = append(doc.PaymentMethods, exportPaymentMethod(method))
		}

		payments, err := model.Query[models.Payment]().OrderBy("id").Get(txCtx)
		if err != nil {
			return err
		}
		for _, payment := range payments {
			doc.Payments = append(doc.Payments, exportPayment(payment))
		}

		charges, err := model.Query[models.Charge]().OrderBy("id").Get(txCtx)
		if err != nil {
			return err
		}
		for _, charge := range charges {
			doc.Charges = append(doc.Charges, exportCharge(charge))
		}

		rates, err := model.Query[models.Rate]().OrderBy("id").Get(txCtx)
		if err != nil {
			return err
		}
		for _, rate := range rates {
			doc.Rates = append(doc.Rates, exportRate(rate))
		}

		return nil
	})
	if err != nil {
		return Document{}, err
	}

	return doc, nil
}

func exportSettings(ctx context.Context) (Settings, error) {
	settings, err := model.Query[models.Settings]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		defaults := taxes.Defaults()
		days := models.DefaultNotifyDays
		hour := models.DefaultNotifyHour
		minute := models.DefaultNotifyMinute
		return Settings{
			IVABps:       defaults.IVA,
			IIBBBps:      defaults.IIBB,
			GananciasBps: defaults.Ganancias,
			NotifyDays:   &days,
			NotifyHour:   &hour,
			NotifyMinute: &minute,
		}, nil
	}
	if err != nil {
		return Settings{}, err
	}

	days := settings.NotifyDays
	hour := settings.NotifyHour
	minute := settings.NotifyMinute
	return Settings{
		IVABps:       settings.IVABps,
		IIBBBps:      settings.IIBBBps,
		GananciasBps: settings.GananciasBps,
		NotifyDays:   &days,
		NotifyHour:   &hour,
		NotifyMinute: &minute,
	}, nil
}

func exportPaymentMethod(method models.PaymentMethod) PaymentMethod {
	return PaymentMethod{
		ID:         method.ID,
		Name:       method.Name,
		Type:       method.Type,
		USDMode:    copyString(method.USDMode),
		ClosingDay: copyInt(method.ClosingDay),
		DueDay:     copyInt(method.DueDay),
		ArchivedAt: utcTimePtr(method.ArchivedAt),
		CreatedAt:  method.CreatedAt.UTC(),
		UpdatedAt:  method.UpdatedAt.UTC(),
	}
}

func exportPayment(payment models.Payment) Payment {
	return Payment{
		ID:                payment.ID,
		Name:              payment.Name,
		AmountCents:       payment.AmountCents,
		Currency:          payment.Currency,
		NextDate:          payment.NextDate,
		EveryMonths:       payment.EveryMonths,
		PaymentMethodID:   copyInt64(payment.PaymentMethodID),
		TaxType:           payment.TaxType,
		VariableAmount:    payment.VariableAmount,
		TrialEndDate:      copyDate(payment.TrialEndDate),
		EndDate:           copyDate(payment.EndDate),
		ShareNumerator:    payment.ShareNumerator,
		ShareDenominator:  payment.ShareDenominator,
		AcceptsGlobalCard: payment.AcceptsGlobalCard,
		GlobalChargesIVA:  payment.GlobalChargesIVA,
		NotifyMode:        payment.NotifyMode,
		NotifyDays:        copyInt64(payment.NotifyDays),
		Status:            payment.Status,
		PausedAt:          utcTimePtr(payment.PausedAt),
		EndedAt:           utcTimePtr(payment.EndedAt),
		CreatedAt:         payment.CreatedAt.UTC(),
		UpdatedAt:         payment.UpdatedAt.UTC(),
	}
}

func exportCharge(charge models.Charge) Charge {
	return Charge{
		ID:                   charge.ID,
		PaymentID:            charge.PaymentID,
		DueDate:              charge.DueDate,
		Status:               charge.Status,
		AmountCents:          charge.AmountCents,
		Currency:             charge.Currency,
		ShareNumerator:       charge.ShareNumerator,
		ShareDenominator:     charge.ShareDenominator,
		TaxType:              charge.TaxType,
		GlobalChargesIVA:     charge.GlobalChargesIVA,
		VariableAmount:       charge.VariableAmount,
		PaymentMethodID:      copyInt64(charge.PaymentMethodID),
		PaymentMethodName:    charge.PaymentMethodName,
		PaymentMethodType:    copyString(charge.PaymentMethodType),
		PaymentMethodUSDMode: copyString(charge.PaymentMethodUSDMode),
		EstimatedTotalCents:  charge.EstimatedTotalCents,
		PaidTotalCents:       copyInt64(charge.PaidTotalCents),
		PaidUSDCents:         copyInt64(charge.PaidUSDCents),
		PaidTaxesCents:       copyInt64(charge.PaidTaxesCents),
		PaidOn:               copyDate(charge.PaidOn),
		OmittedOn:            copyDate(charge.OmittedOn),
		Breakdown:            jsonValuePtr(charge.Breakdown),
		Quotes:               jsonValuePtr(charge.Quotes),
		Rates:                jsonValuePtr(charge.Rates),
		CreatedAt:            charge.CreatedAt.UTC(),
		UpdatedAt:            charge.UpdatedAt.UTC(),
	}
}

func exportRate(rate models.Rate) Rate {
	return Rate{
		ID:              rate.ID,
		House:           rate.House,
		Cents:           rate.Cents,
		SourceUpdatedAt: rate.SourceUpdatedAt.UTC(),
		CreatedAt:       rate.CreatedAt.UTC(),
		UpdatedAt:       rate.UpdatedAt.UTC(),
	}
}

func copyString(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func copyInt(value *int) *int {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func copyInt64(value *int64) *int64 {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func copyDate(value *date.Date) *date.Date {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func utcTimePtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func jsonValuePtr[T any](value *db.JSON[T]) *T {
	if value == nil {
		return nil
	}
	copied := value.V
	return &copied
}
