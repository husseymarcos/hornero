package feature_test

import (
	"bytes"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/taxes"
	"app/tests"
)

func settingsOwner(t *testing.T, client *laraveltest.Client) *models.User {
	t.Helper()
	owner := client.Create(factories.User)
	return &owner
}

func TestSettingsShowsDefaultTaxesAndEmptyPaymentMethods(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	page := client.ActingAs(owner).Get("/ajustes").
		AssertOK().
		AssertInertia("Settings").
		AssertProp("taxes", map[string]string{"iva": "21", "iibb": "2", "ganancias": "30"}).
		AssertProp("taxDefaults", map[string]string{"iva": "21", "iibb": "2", "ganancias": "30"}).
		AssertProp("paymentMethods", []any{})

	client.AssertDatabaseHas("settings", db.Values{
		"iva_bps":       int64(2100),
		"iibb_bps":      int64(200),
		"ganancias_bps": int64(3000),
	})
	_ = page
}

func TestTaxesSaveAcceptsIntegerCommaDecimalAndZero(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"21"},
		"iibb":      {"21,5"},
		"ganancias": {"0"},
	}).AssertRedirect("/ajustes").AssertSessionHas("status", "Impuestos guardados.")

	client.AssertDatabaseHas("settings", db.Values{
		"iva_bps":       int64(2100),
		"iibb_bps":      int64(2150),
		"ganancias_bps": int64(0),
	})
	client.AssertDatabaseCount("settings", 1)

	client.ActingAs(owner).Get("/ajustes").
		AssertOK().
		AssertProp("taxes", map[string]string{"iva": "21", "iibb": "21,5", "ganancias": "0"})
}

func TestTaxesRejectInvalidPercentagesNextToEachField(t *testing.T) {
	cases := []struct {
		field string
		value string
	}{
		{"iva", "-1"},
		{"iva", "101"},
		{"iva", "abc"},
		{"iibb", "101"},
		{"ganancias", "abc"},
	}

	for _, tc := range cases {
		client := tests.New(t)
		owner := settingsOwner(t, client)
		form := url.Values{"iva": {"21"}, "iibb": {"2"}, "ganancias": {"30"}}
		form.Set(tc.field, tc.value)

		client.ActingAs(owner).From("/ajustes").Put("/ajustes/impuestos", form).
			AssertRedirectBackWithErrors(tc.field).
			AssertInvalidMessage(tc.field, "Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.").
			AssertSessionHasInput(tc.field, tc.value)

		client.AssertDatabaseHas("settings", db.Values{
			"iva_bps":       int64(2100),
			"iibb_bps":      int64(200),
			"ganancias_bps": int64(3000),
		})
	}
}

func TestTaxesResetRestoresInitialValues(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"10"},
		"iibb":      {"3,5"},
		"ganancias": {"15"},
	}).AssertRedirect("/ajustes")

	client.ActingAs(owner).Post("/ajustes/impuestos/restablecer", nil).
		AssertRedirect("/ajustes").
		AssertSessionHas("status", "Impuestos restablecidos.")

	client.AssertDatabaseHas("settings", db.Values{
		"iva_bps":       int64(2100),
		"iibb_bps":      int64(200),
		"ganancias_bps": int64(3000),
	})
}

func TestPaymentMethodsCreateAndMapToPricing(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	client.ActingAs(owner).Post("/ajustes/medios", url.Values{
		"apodo":       {"Visa"},
		"type":        {"local"},
		"usd_mode":    {"ars"},
		"closing_day": {"25"},
		"due_day":     {"5"},
	}).AssertRedirect("/ajustes").AssertSessionHas("status", "Medio de pago agregado.")

	client.AssertDatabaseHas("payment_methods", db.Values{
		"name":        "Visa",
		"type":        "local",
		"usd_mode":    "ars",
		"closing_day": int64(25),
		"due_day":     int64(5),
		"archived_at": nil,
	})

	client.ActingAs(owner).Post("/ajustes/medios", url.Values{
		"apodo":    {"Global"},
		"type":     {"global"},
		"usd_mode": {"ars"},
	}).AssertRedirect("/ajustes")

	methods, err := paymentmethods.List(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 {
		t.Fatalf("got %d payment methods, want 2", len(methods))
	}
	if got := paymentmethods.PricingMethod(methods[0]); got != pricing.LocalARS {
		t.Errorf("first method maps to %q, want %q", got, pricing.LocalARS)
	}
	if got := paymentmethods.PricingMethod(methods[1]); got != pricing.Global {
		t.Errorf("second method maps to %q, want %q", got, pricing.Global)
	}
	if methods[1].ClosingDay != nil || methods[1].DueDay != nil {
		t.Errorf("global method kept local days: %+v", methods[1])
	}
}

func TestPaymentMethodsValidateApodoTypeModeAndDays(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	client.ActingAs(owner).From("/ajustes").Post("/ajustes/medios", url.Values{
		"apodo":    {""},
		"type":     {"local"},
		"usd_mode": {"ars"},
	}).
		AssertRedirectBackWithErrors("apodo").
		AssertInvalidMessage("apodo", "Ingresá un apodo.").
		AssertSessionMissingInput("apodo")

	client.ActingAs(owner).From("/ajustes").Post("/ajustes/medios", url.Values{
		"apodo": {"Visa"},
		"type":  {"efectivo"},
	}).AssertRedirectBackWithErrors("type").
		AssertInvalidMessage("type", "Elegí un tipo de medio de pago válido.")

	client.ActingAs(owner).From("/ajustes").Post("/ajustes/medios", url.Values{
		"apodo": {"Visa"},
		"type":  {"local"},
	}).AssertRedirectBackWithErrors("usd_mode").
		AssertInvalidMessage("usd_mode", "Elegí cómo pagás el saldo en dólares.")

	client.ActingAs(owner).From("/ajustes").Post("/ajustes/medios", url.Values{
		"apodo":       {"Visa"},
		"type":        {"local"},
		"usd_mode":    {"ars"},
		"closing_day": {"32"},
		"due_day":     {"0"},
	}).AssertRedirectBackWithErrors("closing_day", "due_day").
		AssertInvalidMessage("closing_day", "El día de cierre tiene que estar entre 1 y 31.").
		AssertInvalidMessage("due_day", "El día de vencimiento tiene que estar entre 1 y 31.")

	client.AssertDatabaseCount("payment_methods", 0)
}

func TestCardNumberApodoIsRejectedAndNotLoggedOrFlashed(t *testing.T) {
	var logs bytes.Buffer
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}))
	owner := settingsOwner(t, client)
	const card = "4111 1111 1111 1111"

	client.ActingAs(owner).From("/ajustes").Post("/ajustes/medios", url.Values{
		"apodo":    {card},
		"type":     {"local"},
		"usd_mode": {"ars"},
	}).
		AssertRedirectBackWithErrors("apodo").
		AssertInvalidMessage("apodo", "El apodo no puede tener un número de tarjeta.").
		AssertDontSee(card).
		AssertSessionMissingInput("apodo")

	client.AssertDatabaseCount("payment_methods", 0)
	client.ActingAs(owner).Get("/ajustes").AssertOK().AssertDontSee(card)
	if strings.Contains(logs.String(), "4111") || strings.Contains(logs.String(), "1111") {
		t.Errorf("logs contain card number:\n%s", logs.String())
	}
}

func TestArchivedPaymentMethodIsHiddenForNewPaymentsButShownInSettings(t *testing.T) {
	client := tests.New(t)
	owner := settingsOwner(t, client)

	client.ActingAs(owner).Post("/ajustes/medios", url.Values{
		"apodo": {"Visa"}, "type": {"local"}, "usd_mode": {"ars"},
	}).AssertRedirect("/ajustes")
	client.ActingAs(owner).Post("/ajustes/medios", url.Values{
		"apodo": {"Efectivo"}, "type": {"other"},
	}).AssertRedirect("/ajustes")

	methods, err := paymentmethods.List(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 {
		t.Fatalf("got %d methods, want 2", len(methods))
	}
	visa := methods[0]

	client.ActingAs(owner).Post("/ajustes/medios/"+strconv.FormatInt(visa.ID, 10)+"/archivo", nil).
		AssertRedirect("/ajustes").
		AssertSessionHas("status", "Medio de pago archivado.")

	client.AssertDatabaseCount("payment_methods", 2)
	archived, err := model.Find[models.PaymentMethod](client.Context(), visa.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil {
		t.Fatal("archived payment method has no archived_at")
	}

	available, err := paymentmethods.Available(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(available) != 1 || available[0].Name != "Efectivo" {
		t.Fatalf("available methods = %+v, want only Efectivo", available)
	}
	client.ActingAs(owner).Get("/agregar").
		AssertOK().
		AssertPropCount("paymentMethods", 1).
		AssertProp("paymentMethods.0.name", "Efectivo")

	page := client.ActingAs(owner).Get("/ajustes").AssertOK()
	page.AssertPropCount("paymentMethods", 2)
	if page.Prop[[]map[string]any]("paymentMethods")[0]["archived_at"] == nil {
		t.Error("archived method is not marked as archived in Settings")
	}

	client.ActingAs(owner).Delete("/ajustes/medios/"+strconv.FormatInt(visa.ID, 10)+"/archivo").
		AssertRedirect("/ajustes").
		AssertSessionHas("status", "Medio de pago reactivado.")
	client.ActingAs(owner).Get("/agregar").
		AssertOK().
		AssertPropCount("paymentMethods", 2)
}

func TestTaxDefaultsMatchPricingLimits(t *testing.T) {
	defaults := taxes.Defaults()
	if defaults.IVA != 2100 || defaults.IIBB != 200 || defaults.Ganancias != 3000 {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}
	loaded, err := taxes.ParsePercent("100")
	if err != nil || loaded != taxes.MaxBps {
		t.Fatalf("ParsePercent(100) = %d, %v; want 10000", loaded, err)
	}
}
