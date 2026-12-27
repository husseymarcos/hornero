package payments

import (
	"errors"
	"strconv"
	"strings"

	"app/internal/pricing"
)

const MaxAmountCents int64 = 99_999_999_999

var ErrInvalidAmount = errors.New("monto inválido")

// ParseAmount reads an amount written by a person and returns minor units.
// A dot or comma followed by exactly three digits is a thousands separator;
// any other dot or comma is the decimal separator.
func ParseAmount(raw string) (int64, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0, ErrInvalidAmount
	}

	var whole strings.Builder
	var fraction strings.Builder
	hasDecimal := false
	sawDigit := false

	for i := 0; i < len(text); {
		c := text[i]
		if c >= '0' && c <= '9' {
			sawDigit = true
			if hasDecimal {
				fraction.WriteByte(c)
			} else {
				whole.WriteByte(c)
			}
			i++
			continue
		}
		if c != '.' && c != ',' {
			return 0, ErrInvalidAmount
		}
		if i == 0 || !sawDigit {
			return 0, ErrInvalidAmount
		}

		end := i + 1
		for end < len(text) && text[end] >= '0' && text[end] <= '9' {
			end++
		}
		digits := end - (i + 1)
		if digits == 0 {
			return 0, ErrInvalidAmount
		}
		atBoundary := end == len(text) || text[end] == '.' || text[end] == ','
		if digits == 3 && atBoundary {
			if hasDecimal {
				return 0, ErrInvalidAmount
			}
			i++
			continue
		}

		if hasDecimal || digits > 2 {
			return 0, ErrInvalidAmount
		}
		hasDecimal = true
		i++
	}

	if !sawDigit || whole.Len() == 0 {
		return 0, ErrInvalidAmount
	}

	wholeUnits, err := strconv.ParseInt(whole.String(), 10, 64)
	if err != nil {
		return 0, ErrInvalidAmount
	}
	fract := fraction.String()
	if len(fract) == 0 {
		fract = "00"
	} else if len(fract) == 1 {
		fract += "0"
	}
	fractionCents, err := strconv.ParseInt(fract, 10, 64)
	if err != nil {
		return 0, ErrInvalidAmount
	}
	if wholeUnits > (MaxAmountCents-fractionCents)/100 {
		return 0, ErrInvalidAmount
	}

	return wholeUnits*100 + fractionCents, nil
}

// FormatAmountInput writes minor units back in a form ParseAmount reads.
func FormatAmountInput(cents int64) string {
	whole, fraction := splitCents(cents)
	text := groupThousands(whole)
	if fraction != 0 || cents%100 != 0 {
		text += "," + twoDigits(fraction)
	}
	return text
}

// FormatARS formats cents as an Argentine peso amount, such as $25.321,50.
func FormatARS(cents int64) string {
	return FormatAmount(cents, pricing.ARS)
}

// FormatAmount formats cents in the given currency with es-AR separators.
func FormatAmount(cents int64, currency pricing.Currency) string {
	whole, fraction := splitCents(cents)
	text := groupThousands(whole) + "," + twoDigits(fraction)
	if currency == pricing.USD {
		return "USD " + text
	}
	return "$" + text
}

func splitCents(cents int64) (int64, int64) {
	if cents < 0 {
		cents = -cents
	}
	return cents / 100, cents % 100
}

func twoDigits(value int64) string {
	if value < 10 {
		return "0" + strconv.FormatInt(value, 10)
	}
	return strconv.FormatInt(value, 10)
}

func groupThousands(value int64) string {
	digits := strconv.FormatInt(value, 10)
	if len(digits) <= 3 {
		return digits
	}
	var out strings.Builder
	lead := len(digits) % 3
	if lead == 0 {
		lead = 3
	}
	out.WriteString(digits[:lead])
	for i := lead; i < len(digits); i += 3 {
		out.WriteByte('.')
		out.WriteString(digits[i : i+3])
	}
	return out.String()
}

// FormatSignedARS formats a difference in cents, such as +$1.000,00 or -$50,00.
func FormatSignedARS(cents int64) string {
	if cents == 0 {
		return FormatARS(0)
	}
	if cents < 0 {
		return "-" + FormatARS(-cents)
	}
	return "+" + FormatARS(cents)
}
