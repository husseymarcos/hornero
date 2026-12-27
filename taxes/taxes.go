// Package taxes guarda las alícuotas con las que se calculan los precios.
package taxes

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/models"
)

const (
	DefaultIVABps       int64 = 2100
	DefaultIIBBBps      int64 = 200
	DefaultGananciasBps int64 = 3000
	MaxBps              int64 = 10000
)

var ErrInvalidPercent = errors.New("porcentaje inválido")

var percentPattern = regexp.MustCompile(`^[0-9]+(,[0-9]{1,2})?$`)

func Defaults() pricing.Rates {
	return pricing.Rates{
		IVA:       DefaultIVABps,
		IIBB:      DefaultIIBBBps,
		Ganancias: DefaultGananciasBps,
	}
}

func Load(ctx context.Context) (pricing.Rates, error) {
	settings, err := model.Query[models.Settings]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		settings = models.Settings{
			IVABps:       DefaultIVABps,
			IIBBBps:      DefaultIIBBBps,
			GananciasBps: DefaultGananciasBps,
			NotifyDays:   models.DefaultNotifyDays,
			NotifyHour:   models.DefaultNotifyHour,
			NotifyMinute: models.DefaultNotifyMinute,
		}
		if err := model.Create(ctx, &settings); err != nil {
			return pricing.Rates{}, err
		}
	} else if err != nil {
		return pricing.Rates{}, err
	}

	return ratesOf(settings), nil
}

func Save(ctx context.Context, rates pricing.Rates) error {
	if !validBps(rates.IVA) || !validBps(rates.IIBB) || !validBps(rates.Ganancias) {
		return ErrInvalidPercent
	}

	settings, err := model.Query[models.Settings]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		settings = models.Settings{
			IVABps:       rates.IVA,
			IIBBBps:      rates.IIBB,
			GananciasBps: rates.Ganancias,
		}
		return model.Create(ctx, &settings)
	}
	if err != nil {
		return err
	}

	return model.Update(ctx, &settings, db.Values{
		"iva_bps":       rates.IVA,
		"iibb_bps":      rates.IIBB,
		"ganancias_bps": rates.Ganancias,
	})
}

func Reset(ctx context.Context) error {
	return Save(ctx, Defaults())
}

func ParsePercent(raw string) (int64, error) {
	text := strings.TrimSpace(raw)
	if text == "" || !percentPattern.MatchString(text) {
		return 0, ErrInvalidPercent
	}

	wholeText, fractionText, _ := strings.Cut(text, ",")
	whole, err := strconv.ParseInt(wholeText, 10, 64)
	if err != nil || whole > 100 {
		return 0, ErrInvalidPercent
	}

	fraction := int64(0)
	if fractionText != "" {
		if len(fractionText) == 1 {
			fractionText += "0"
		}
		fraction, err = strconv.ParseInt(fractionText, 10, 64)
		if err != nil {
			return 0, ErrInvalidPercent
		}
	}

	bps := whole*100 + fraction
	if !validBps(bps) {
		return 0, ErrInvalidPercent
	}

	return bps, nil
}

func FormatPercent(bps int64) string {
	whole := bps / 100
	fraction := bps % 100
	switch {
	case fraction == 0:
		return strconv.FormatInt(whole, 10)
	case fraction%10 == 0:
		return strconv.FormatInt(whole, 10) + "," + strconv.FormatInt(fraction/10, 10)
	default:
		return strconv.FormatInt(whole, 10) + "," + strconv.FormatInt(fraction/10, 10) + strconv.FormatInt(fraction%10, 10)
	}
}

func ratesOf(settings models.Settings) pricing.Rates {
	return pricing.Rates{
		IVA:       settings.IVABps,
		IIBB:      settings.IIBBBps,
		Ganancias: settings.GananciasBps,
	}
}

func validBps(bps int64) bool {
	return bps >= 0 && bps <= MaxBps
}
