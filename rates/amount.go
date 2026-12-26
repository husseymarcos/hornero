package rates

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseCents(text string) (int64, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, errors.New("valor vacío")
	}
	if text[0] == '"' {
		var quoted string
		if err := json.Unmarshal([]byte(text), &quoted); err != nil {
			return 0, fmt.Errorf("valor inválido %q: %w", text, err)
		}
		text = strings.TrimSpace(quoted)
	}

	negative := false
	switch {
	case strings.HasPrefix(text, "-"):
		negative = true
		text = text[1:]
	case strings.HasPrefix(text, "+"):
		text = text[1:]
	}
	if text == "" {
		return 0, errors.New("valor vacío")
	}

	whole, fraction, hasDot := strings.Cut(text, ".")
	if !allDigits(whole) {
		return 0, fmt.Errorf("valor inválido %q", text)
	}
	if hasDot && !allDigits(fraction) {
		return 0, fmt.Errorf("valor inválido %q", text)
	}

	roundUp := false
	if len(fraction) > 2 {
		roundUp = fraction[2] >= '5'
		fraction = fraction[:2]
	}
	if len(fraction) == 1 {
		fraction += "0"
	}
	if fraction == "" {
		fraction = "00"
	}

	wholeUnits, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor fuera de rango %q", text)
	}
	fractionCents, err := strconv.ParseInt(fraction, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido %q", text)
	}
	if roundUp {
		fractionCents++
	}
	if wholeUnits > (math.MaxInt64-fractionCents)/100 {
		return 0, fmt.Errorf("valor fuera de rango %q", text)
	}

	cents := wholeUnits*100 + fractionCents
	if negative {
		cents = -cents
	}

	return cents, nil
}

func allDigits(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}

	return true
}
