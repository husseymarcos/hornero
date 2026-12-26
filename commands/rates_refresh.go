package commands

import (
	"context"

	"go.laravel.com/console"

	"app/rates"
)

type RefreshRates struct{}

func (*RefreshRates) Name() string        { return "rates:refresh" }
func (*RefreshRates) Description() string { return "Actualizar cotizaciones del dólar desde DolarApi" }

func (*RefreshRates) Run(ctx context.Context, c *console.Console) error {
	if err := rates.Refresh(ctx); err != nil {
		return err
	}

	c.Info("Cotizaciones actualizadas.")

	return nil
}
