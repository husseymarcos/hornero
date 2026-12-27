package payments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/internal/schedule"
	"app/models"
)

var (
	ErrPaymentEnded = errors.New("el pago está terminado")
	ErrNoNextDate   = errors.New("el pago no tiene próximas fechas")
	ErrHasCharges   = errors.New("el pago tiene cobros")
)

func Create(ctx context.Context, input New) (*models.Payment, error) {
	normalize(&input)
	payment := models.Payment{
		Name:              input.Name,
		AmountCents:       input.AmountCents,
		Currency:          string(input.Currency),
		NextDate:          input.NextDate,
		EveryMonths:       input.EveryMonths,
		PaymentMethodID:   input.PaymentMethodID,
		TaxType:           string(input.TaxType),
		VariableAmount:    input.VariableAmount,
		TrialEndDate:      input.TrialEndDate,
		EndDate:           input.EndDate,
		ShareNumerator:    input.ShareNumerator,
		ShareDenominator:  input.ShareDenominator,
		AcceptsGlobalCard: input.AcceptsGlobalCard,
		GlobalChargesIVA:  input.GlobalChargesIVA,
		NotifyMode:        input.NotifyMode,
		NotifyDays:        input.NotifyDays,
		Status:            models.PaymentStatusActive,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

func Update(ctx context.Context, payment *models.Payment, input New) error {
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	normalize(&input)
	return model.Update(ctx, payment, db.Values{
		"name":                input.Name,
		"amount_cents":        input.AmountCents,
		"currency":            string(input.Currency),
		"next_date":           input.NextDate,
		"every_months":        input.EveryMonths,
		"payment_method_id":   input.PaymentMethodID,
		"tax_type":            string(input.TaxType),
		"variable_amount":     input.VariableAmount,
		"trial_end_date":      input.TrialEndDate,
		"end_date":            input.EndDate,
		"share_numerator":     input.ShareNumerator,
		"share_denominator":   input.ShareDenominator,
		"accepts_global_card": input.AcceptsGlobalCard,
		"global_charges_iva":  input.GlobalChargesIVA,
		"notify_mode":         input.NotifyMode,
		"notify_days":         input.NotifyDays,
	})
}

func Pause(ctx context.Context, payment *models.Payment) error {
	if payment.Status == models.PaymentStatusEnded {
		return ErrPaymentEnded
	}
	if payment.Status == models.PaymentStatusPaused {
		return nil
	}
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	now := date.Now(ctx)
	return model.Update(ctx, payment, db.Values{
		"status":    models.PaymentStatusPaused,
		"paused_at": now,
	})
}

func Resume(ctx context.Context, payment *models.Payment) error {
	if payment.Status == models.PaymentStatusEnded {
		return ErrPaymentEnded
	}
	if payment.Status == models.PaymentStatusActive {
		return nil
	}
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	next, err := nextDateFrom(ctx, payment)
	if err != nil {
		return err
	}
	return model.Update(ctx, payment, db.Values{
		"status":    models.PaymentStatusActive,
		"paused_at": nil,
		"next_date": next,
	})
}

func End(ctx context.Context, payment *models.Payment) error {
	if payment.Status == models.PaymentStatusEnded {
		return nil
	}
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	now := date.Now(ctx)
	return model.Update(ctx, payment, db.Values{
		"status":   models.PaymentStatusEnded,
		"ended_at": now,
	})
}

func Delete(ctx context.Context, payment *models.Payment) error {
	if _, err := PersistDue(ctx); err != nil {
		return err
	}
	count, err := ChargesCount(ctx, payment.ID)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrHasCharges
	}
	return model.Delete(ctx, payment)
}

func ChargesCount(ctx context.Context, paymentID int64) (int, error) {
	return model.Query[models.Charge]().WhereEq("payment_id", paymentID).Count(ctx)
}

func List(ctx context.Context) ([]models.Payment, error) {
	return model.Query[models.Payment]().OrderBy("next_date").OrderBy("id").Get(ctx)
}

func FrequencyLabel(months int64) string {
	switch months {
	case 1:
		return "Mensual"
	case 2:
		return "Bimestral"
	case 3:
		return "Trimestral"
	case 6:
		return "Semestral"
	case 12:
		return "Anual"
	default:
		return fmt.Sprintf("Cada %d meses", months)
	}
}

func StatusLabel(status string) string {
	switch status {
	case models.PaymentStatusActive:
		return "Activo"
	case models.PaymentStatusPaused:
		return "Pausado"
	case models.PaymentStatusEnded:
		return "Terminado"
	default:
		return status
	}
}

func normalize(input *New) {
	if input.EveryMonths == 0 {
		input.EveryMonths = 1
	}
	if input.ShareDenominator == 0 {
		input.ShareDenominator = 1
	}
	if input.ShareNumerator == 0 {
		input.ShareNumerator = 1
	}
	if input.NotifyMode == "" {
		input.NotifyMode = models.NotifyModeDefault
	}
	if input.NotifyMode != models.NotifyModeCustom {
		input.NotifyDays = nil
	}
}

func nextDateFrom(ctx context.Context, payment *models.Payment) (date.Date, error) {
	var end schedule.Date
	if payment.EndDate != nil {
		end = toSchedule(*payment.EndDate)
	}
	sched, err := schedule.New(toSchedule(payment.NextDate), int(payment.EveryMonths), end)
	if err != nil {
		return date.Date{}, err
	}
	next, ok := sched.Next(toSchedule(Today(ctx)))
	if !ok {
		return date.Date{}, ErrNoNextDate
	}
	return fromSchedule(next), nil
}

func toSchedule(d date.Date) schedule.Date {
	return schedule.Date{Year: d.Year, Month: int(d.Month), Day: d.Day}
}

func fromSchedule(d schedule.Date) date.Date {
	return date.Date{Year: d.Year, Month: time.Month(d.Month), Day: d.Day}
}

func PreviewForPayment(ctx context.Context, payment *models.Payment, method *models.PaymentMethod) (Preview, error) {
	input := PreviewInput{
		Amount:           payment.AmountCents,
		Currency:         pricing.Currency(payment.Currency),
		TaxType:          pricing.TaxType(payment.TaxType),
		VariableAmount:   payment.VariableAmount,
		Share:            pricing.Share{Numerator: payment.ShareNumerator, Denominator: payment.ShareDenominator},
		GlobalChargesIVA: payment.GlobalChargesIVA,
	}
	if method != nil {
		input.PaymentMethod = method
	}
	return CalculatePreview(ctx, input)
}
