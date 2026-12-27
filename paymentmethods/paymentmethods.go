// Package paymentmethods administra los medios de pago y su forma de cobro.
package paymentmethods

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/models"
)

const (
	TypeLocal  = models.PaymentTypeLocal
	TypeGlobal = models.PaymentTypeGlobal
	TypeOther  = models.PaymentTypeOther

	USDModeARS     = models.USDModeARS
	USDModeUSD     = models.USDModeUSD
	USDModeUnknown = models.USDModeUnknown

	MaxNameRunes  = 60
	MaxNameDigits = 11
)

type New struct {
	Name       string
	Type       string
	USDMode    *string
	ClosingDay *int
	DueDay     *int
}

func List(ctx context.Context) ([]models.PaymentMethod, error) {
	return model.Query[models.PaymentMethod]().OrderBy("id").Get(ctx)
}

func Available(ctx context.Context) ([]models.PaymentMethod, error) {
	return model.Query[models.PaymentMethod]().WhereNull("archived_at").OrderBy("id").Get(ctx)
}

func Create(ctx context.Context, input New) (*models.PaymentMethod, error) {
	method := models.PaymentMethod{
		Name:       CleanName(input.Name),
		Type:       input.Type,
		USDMode:    input.USDMode,
		ClosingDay: input.ClosingDay,
		DueDay:     input.DueDay,
	}
	if err := model.Create(ctx, &method); err != nil {
		return nil, err
	}

	return &method, nil
}

func Archive(ctx context.Context, id int64) error {
	method, err := model.Find[models.PaymentMethod](ctx, id)
	if err != nil {
		return err
	}
	if method.ArchivedAt != nil {
		return nil
	}
	now := date.Now(ctx)

	return model.Update(ctx, &method, db.Values{"archived_at": now})
}

func Unarchive(ctx context.Context, id int64) error {
	method, err := model.Find[models.PaymentMethod](ctx, id)
	if err != nil {
		return err
	}
	if method.ArchivedAt == nil {
		return nil
	}

	return model.Update(ctx, &method, db.Values{"archived_at": nil})
}

func PricingMethod(method models.PaymentMethod) pricing.PaymentMethod {
	switch method.Type {
	case TypeLocal:
		if method.USDMode == nil {
			return pricing.Unknown
		}
		switch *method.USDMode {
		case USDModeARS:
			return pricing.LocalARS
		case USDModeUSD:
			return pricing.LocalUSD
		default:
			return pricing.Unknown
		}
	case TypeGlobal:
		return pricing.Global
	default:
		return pricing.Unknown
	}
}

func HasCardNumber(value string) bool {
	return digitCount(value) > MaxNameDigits
}

func digitCount(value string) int {
	count := 0
	for _, r := range value {
		if unicode.IsDigit(r) {
			count++
			if count > MaxNameDigits {
				return count
			}
		}
	}

	return count
}

func CleanName(value string) string {
	return strings.TrimSpace(value)
}
