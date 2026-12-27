package paymentmethods_test

import (
	"testing"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
)

func text(value string) *string {
	return &value
}

func TestPricingMethodMapsEachKindToInternalPricing(t *testing.T) {
	cases := []struct {
		name   string
		method models.PaymentMethod
		want   pricing.PaymentMethod
	}{
		{"local en pesos", models.PaymentMethod{Type: "local", USDMode: text("ars")}, pricing.LocalARS},
		{"local con mis dólares", models.PaymentMethod{Type: "local", USDMode: text("usd")}, pricing.LocalUSD},
		{"local no sé", models.PaymentMethod{Type: "local", USDMode: text("unknown")}, pricing.Unknown},
		{"local sin modo", models.PaymentMethod{Type: "local"}, pricing.Unknown},
		{"tarjeta global", models.PaymentMethod{Type: "global"}, pricing.Global},
		{"otro", models.PaymentMethod{Type: "other"}, pricing.Unknown},
	}

	for _, tc := range cases {
		if got := paymentmethods.PricingMethod(tc.method); got != tc.want {
			t.Errorf("%s: PricingMethod = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestHasCardNumberRejectsTwelveOrMoreDigits(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"Visa", false},
		{"Cuenta DNI 12345678901", false},
		{"123456789012", true},
		{"4111 1111 1111 1111", true},
		{"4111-1111-1111-1111", true},
	}

	for _, tc := range cases {
		if got := paymentmethods.HasCardNumber(tc.value); got != tc.want {
			t.Errorf("HasCardNumber(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}
