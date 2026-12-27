package payments

import "testing"

func TestParseAmount(t *testing.T) {
	cases := []struct {
		raw  string
		want int64
	}{
		{"600.000", 60000000},
		{"600000", 60000000},
		{"2,99", 299},
		{"2.99", 299},
		{"2,999", 299900},
		{"2.999", 299900},
		{"1.234.567,89", 123456789},
		{"1,234.56", 123456},
		{"0,50", 50},
		{"999.999.999", 99999999900},
	}

	for _, tc := range cases {
		got, err := ParseAmount(tc.raw)
		if err != nil {
			t.Errorf("ParseAmount(%q) error = %v", tc.raw, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseAmount(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestParseAmountRejectsInvalidValues(t *testing.T) {
	for _, raw := range []string{"", "abc", "-10", "1,2345", "1.2.3", ".5", "10,", "10..5"} {
		if _, err := ParseAmount(raw); err == nil {
			t.Errorf("ParseAmount(%q) succeeded, want error", raw)
		}
	}
}

func TestFormatAmount(t *testing.T) {
	cases := []struct {
		cents int64
		ars   string
		input string
	}{
		{2532150, "$25.321,50", "25.321,50"},
		{60000000, "$600.000,00", "600.000"},
		{299, "$2,99", "2,99"},
		{99999999900, "$999.999.999,00", "999.999.999"},
	}

	for _, tc := range cases {
		if got := FormatARS(tc.cents); got != tc.ars {
			t.Errorf("FormatARS(%d) = %q, want %q", tc.cents, got, tc.ars)
		}
		if got := FormatAmountInput(tc.cents); got != tc.input {
			t.Errorf("FormatAmountInput(%d) = %q, want %q", tc.cents, got, tc.input)
		}
		if _, err := ParseAmount(tc.input); err != nil {
			t.Errorf("ParseAmount(FormatAmountInput(%d)) error = %v", tc.cents, err)
		}
	}
}
