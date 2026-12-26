package pricing

import (
	"errors"
	"fmt"
)

var (
	ErrNegativeAmount       = errors.New("pricing: importe negativo")
	ErrInvalidShare         = errors.New("pricing: parte inválida")
	ErrInvalidCurrency      = errors.New("pricing: moneda desconocida")
	ErrInvalidTaxType       = errors.New("pricing: tipo de impuesto desconocido")
	ErrInvalidPaymentMethod = errors.New("pricing: forma de pago desconocida")
	ErrInvalidTaxRate       = errors.New("pricing: porcentaje inválido")
	ErrMissingQuote         = errors.New("pricing: falta cotización")
	ErrOverflow             = errors.New("pricing: resultado fuera de rango")
)

// QuoteName identifica una cotización del dólar.
type QuoteName string

const (
	QuoteOficial QuoteName = "oficial"
	QuoteMEP     QuoteName = "mep"
	QuoteCripto  QuoteName = "cripto"
)

// MissingQuoteError indica qué cotización faltaba cuando el cálculo la necesitaba.
type MissingQuoteError struct {
	Quote QuoteName
}

func (e *MissingQuoteError) Error() string {
	return fmt.Sprintf("pricing: falta cotización %s", e.Quote)
}

func (e *MissingQuoteError) Unwrap() error {
	return ErrMissingQuote
}
