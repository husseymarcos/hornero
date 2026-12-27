package commands

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/backup"
)

type ImportData struct{}

func (*ImportData) Name() string { return "data:import" }
func (*ImportData) Description() string {
	return "Restaurar una copia de datos JSON en una base sin pagos ni medios de pago"
}

func (*ImportData) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "archivo", Description: "Ruta del archivo JSON exportado desde Ajustes", Required: true},
	}
}

func (*ImportData) Run(ctx context.Context, c *console.Console) error {
	stats, err := backup.ImportFile(ctx, c.Args[0])
	if err != nil {
		return err
	}

	c.Successf(
		"Datos restaurados: %d medios de pago, %d pagos, %d cobros y %d cotizaciones.",
		stats.PaymentMethods, stats.Payments, stats.Charges, stats.Rates,
	)

	return nil
}
