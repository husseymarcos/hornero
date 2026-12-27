package taxes_test

import (
	"testing"

	"app/taxes"
)

func TestParsePercentAcceptsCommaDecimalsFromZeroToHundred(t *testing.T) {
	cases := map[string]int64{
		"21":     2100,
		"21,5":   2150,
		"21,50":  2150,
		"0":      0,
		"0,05":   5,
		"100":    10000,
		"100,00": 10000,
		" 2,5 ":  250,
	}

	for input, want := range cases {
		got, err := taxes.ParsePercent(input)
		if err != nil {
			t.Errorf("ParsePercent(%q) error = %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParsePercent(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestParsePercentRejectsOutOfRangeAndMalformedValues(t *testing.T) {
	for _, input := range []string{"", "-1", "101", "abc", "21.5", "21,555", "100,01", "21,", ",5", "+21"} {
		if got, err := taxes.ParsePercent(input); err == nil {
			t.Errorf("ParsePercent(%q) = %d, want an error", input, got)
		}
	}
}

func TestFormatPercentUsesCommaAndDropsUnneededZeros(t *testing.T) {
	cases := map[int64]string{
		2100:  "21",
		2150:  "21,5",
		2155:  "21,55",
		0:     "0",
		200:   "2",
		3000:  "30",
		5:     "0,05",
		10000: "100",
	}

	for bps, want := range cases {
		if got := taxes.FormatPercent(bps); got != want {
			t.Errorf("FormatPercent(%d) = %q, want %q", bps, got, want)
		}
	}
}
