package commands

import (
	"context"

	"go.laravel.com/console"

	"app/payments"
)

type PersistCharges struct{}

func (*PersistCharges) Name() string { return "charges:persist" }
func (*PersistCharges) Description() string {
	return "Guardar los cobros que llegaron como pendientes"
}

func (*PersistCharges) Run(ctx context.Context, c *console.Console) error {
	if _, err := payments.PersistDue(ctx); err != nil {
		return err
	}
	c.Info("Cobros guardados.")
	return nil
}
