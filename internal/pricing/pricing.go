// Package pricing calcula el precio final en pesos con impuestos argentinos.
//
// Todos los importes están en unidades menores (centavos de ARS o de USD), los
// porcentajes en puntos básicos y las cotizaciones en centavos por dólar. No
// usa base de datos, red, reloj ni punto flotante.
package pricing

import (
	"math"
	"math/bits"
)

// Currency es la moneda del importe de entrada.
type Currency string

const (
	ARS Currency = "ARS"
	USD Currency = "USD"
)

// TaxType es el tipo de impuesto que corresponde al pago.
type TaxType string

const (
	TaxLocal    TaxType = "local"
	TaxExterior TaxType = "exterior"
	TaxCustom   TaxType = "personalizado"
)

// PaymentMethod es la forma de pago, según cómo se pague el saldo en dólares.
type PaymentMethod string

const (
	LocalARS PaymentMethod = "local_ars"
	LocalUSD PaymentMethod = "local_usd"
	Global   PaymentMethod = "global"
	Unknown  PaymentMethod = "unknown"
)

// Share es la parte propia de un pago compartido: Numerator de Denominator.
type Share struct {
	Numerator   int64
	Denominator int64
}

// Quotes tiene las cotizaciones vendedoras en centavos por dólar. Un valor en
// cero significa que esa cotización no está disponible.
type Quotes struct {
	Oficial int64
	MEP     int64
	Cripto  int64
}

// Rates tiene los porcentajes en puntos básicos (21% = 2100).
type Rates struct {
	IVA       int64
	IIBB      int64
	Ganancias int64
}

// Input es lo que hace falta para calcular un precio final.
type Input struct {
	Amount           int64
	Currency         Currency
	Share            Share
	TaxType          TaxType
	PaymentMethod    PaymentMethod
	GlobalChargesIVA bool
	Quotes           Quotes
	Rates            Rates
}

// Result es el precio final desglosado. USDPaid está en centavos de dólar y
// solo tiene valor cuando se pagan dólares en efectivo (local_usd); el resto
// de los importes está en centavos de peso.
type Result struct {
	BaseARS    int64
	IVA        int64
	IIBB       int64
	Ganancias  int64
	TotalARS   int64
	USDPaid    int64
	UsedQuotes Quotes
	Estimated  bool
}

// Taxes devuelve la suma de los impuestos ya redondeados, en centavos de ARS.
func (r Result) Taxes() int64 {
	return r.IVA + r.IIBB + r.Ganancias
}

// Calculate devuelve el precio final con su desglose.
func Calculate(in Input) (Result, error) {
	if in.Amount < 0 {
		return Result{}, ErrNegativeAmount
	}
	if in.Share.Numerator <= 0 || in.Share.Denominator <= 0 || in.Share.Numerator > in.Share.Denominator {
		return Result{}, ErrInvalidShare
	}
	if in.Currency != ARS && in.Currency != USD {
		return Result{}, ErrInvalidCurrency
	}
	if in.TaxType != TaxLocal && in.TaxType != TaxExterior && in.TaxType != TaxCustom {
		return Result{}, ErrInvalidTaxType
	}
	if in.PaymentMethod != LocalARS && in.PaymentMethod != LocalUSD &&
		in.PaymentMethod != Global && in.PaymentMethod != Unknown {
		return Result{}, ErrInvalidPaymentMethod
	}
	if !validRate(in.Rates.IVA) || !validRate(in.Rates.IIBB) || !validRate(in.Rates.Ganancias) {
		return Result{}, ErrInvalidTaxRate
	}

	own, err := ownShare(in.Amount, in.Share)
	if err != nil {
		return Result{}, err
	}

	method := in.PaymentMethod
	result := Result{Estimated: method == Unknown}
	if method == Unknown {
		method = LocalARS
	}

	useQuote := func(name QuoteName) (int64, error) {
		var quote int64
		switch name {
		case QuoteOficial:
			quote = in.Quotes.Oficial
			result.UsedQuotes.Oficial = quote
		case QuoteMEP:
			quote = in.Quotes.MEP
			result.UsedQuotes.MEP = quote
		case QuoteCripto:
			quote = in.Quotes.Cripto
			result.UsedQuotes.Cripto = quote
		}
		if quote <= 0 {
			return 0, &MissingQuoteError{Quote: name}
		}
		return quote, nil
	}

	apply := func(base int64, iva, iibb, ganancias bool) error {
		var err error
		if iva {
			if result.IVA, err = taxOf(base, in.Rates.IVA); err != nil {
				return err
			}
		}
		if iibb {
			if result.IIBB, err = taxOf(base, in.Rates.IIBB); err != nil {
				return err
			}
		}
		if ganancias {
			if result.Ganancias, err = taxOf(base, in.Rates.Ganancias); err != nil {
				return err
			}
		}
		return nil
	}

	if in.Currency == ARS {
		result.BaseARS = own
		switch in.TaxType {
		case TaxExterior:
			if err := apply(own, true, true, false); err != nil {
				return Result{}, err
			}
		case TaxCustom:
			if err := apply(own, true, true, true); err != nil {
				return Result{}, err
			}
		}
		return finish(result)
	}

	if method == LocalUSD {
		result.USDPaid = own
	}

	switch in.TaxType {
	case TaxLocal:
		quote, err := useQuote(QuoteOficial)
		if err != nil {
			return Result{}, err
		}
		base, err := convert(own, quote)
		if err != nil {
			return Result{}, err
		}
		result.BaseARS = base

	case TaxExterior:
		switch method {
		case LocalARS:
			quote, err := useQuote(QuoteOficial)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, quote)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(base, true, true, true); err != nil {
				return Result{}, err
			}

		case LocalUSD:
			mep, err := useQuote(QuoteMEP)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, mep)
			if err != nil {
				return Result{}, err
			}
			oficial, err := useQuote(QuoteOficial)
			if err != nil {
				return Result{}, err
			}
			taxBase, err := convert(own, oficial)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(taxBase, true, true, false); err != nil {
				return Result{}, err
			}

		case Global:
			quote, err := useQuote(QuoteCripto)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, quote)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(base, in.GlobalChargesIVA, false, false); err != nil {
				return Result{}, err
			}
		}

	case TaxCustom:
		switch method {
		case LocalARS:
			quote, err := useQuote(QuoteOficial)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, quote)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(base, true, true, true); err != nil {
				return Result{}, err
			}

		case LocalUSD:
			mep, err := useQuote(QuoteMEP)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, mep)
			if err != nil {
				return Result{}, err
			}
			oficial, err := useQuote(QuoteOficial)
			if err != nil {
				return Result{}, err
			}
			taxBase, err := convert(own, oficial)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(taxBase, true, true, true); err != nil {
				return Result{}, err
			}

		case Global:
			quote, err := useQuote(QuoteCripto)
			if err != nil {
				return Result{}, err
			}
			base, err := convert(own, quote)
			if err != nil {
				return Result{}, err
			}
			result.BaseARS = base
			if err := apply(base, true, true, true); err != nil {
				return Result{}, err
			}
		}
	}

	return finish(result)
}

func validRate(bps int64) bool {
	return bps >= 0 && bps <= 10000
}

func ownShare(amount int64, share Share) (int64, error) {
	if share.Numerator == share.Denominator {
		return amount, nil
	}
	return mulDivHalfUp(amount, share.Numerator, share.Denominator)
}

func convert(amountUSD, quote int64) (int64, error) {
	return mulDivHalfUp(amountUSD, quote, 100)
}

func taxOf(base, bps int64) (int64, error) {
	if base == 0 || bps == 0 {
		return 0, nil
	}
	return mulDivHalfUp(base, bps, 10000)
}

func finish(result Result) (Result, error) {
	total := result.BaseARS
	for _, part := range []int64{result.IVA, result.IIBB, result.Ganancias} {
		var err error
		total, err = add(total, part)
		if err != nil {
			return Result{}, err
		}
	}
	result.TotalARS = total
	return result, nil
}

func add(a, b int64) (int64, error) {
	if b > math.MaxInt64-a {
		return 0, ErrOverflow
	}
	return a + b, nil
}

// mulDivHalfUp calcula a*b/d redondeando mitad hacia arriba, sin overflow
// intermedio. a, b >= 0 y d > 0.
func mulDivHalfUp(a, b, d int64) (int64, error) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(d/2), 0)
	var overflow uint64
	hi, overflow = bits.Add64(hi, 0, carry)
	if overflow != 0 || hi >= uint64(d) {
		return 0, ErrOverflow
	}
	quotient, _ := bits.Div64(hi, lo, uint64(d))
	if quotient > math.MaxInt64 {
		return 0, ErrOverflow
	}
	return int64(quotient), nil
}
