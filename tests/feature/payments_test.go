package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/paymentmethods"
	"app/payments"
	"app/tests"
)

var paymentNow = time.Date(2026, time.December, 27, 15, 0, 0, 0, time.UTC)

func paymentOwner(t *testing.T, client *laraveltest.Client) *models.User {
	t.Helper()
	owner := client.Create(factories.User)
	return &owner
}

func seedTestRates(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	when := time.Date(2026, time.December, 27, 12, 0, 0, 0, time.UTC)
	for house, cents := range map[string]int64{"oficial": 165500, "bolsa": 166310, "cripto": 174730} {
		rate := models.Rate{House: house, Cents: cents, SourceUpdatedAt: when}
		if err := model.Create(client.Context(), &rate); err != nil {
			t.Fatal(err)
		}
	}
}

func paymentForm(overrides map[string]string) url.Values {
	form := url.Values{
		"nombre":        {"Alquiler"},
		"monto":         {"600.000"},
		"moneda":        {"ARS"},
		"proxima_fecha": {"2027-01-10"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}
	return form
}

func createPayment(t *testing.T, client *laraveltest.Client, owner *models.User, form url.Values) models.Payment {
	t.Helper()
	client.ActingAs(owner).Post("/pagos", form).AssertRedirect("/pagos")
	paymentsList, err := model.Query[models.Payment]().OrderByDesc("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(paymentsList) == 0 {
		t.Fatal("payment was not created")
	}
	return paymentsList[0]
}

func TestCreatePaymentWithFourFieldsUsesDefaults(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	client.ActingAs(owner).Post("/pagos", paymentForm(nil)).
		AssertRedirect("/pagos").
		AssertSessionHas("status", "Pago agregado.")

	client.AssertDatabaseHas("payments", db.Values{
		"name":                "Alquiler",
		"amount_cents":        int64(60000000),
		"currency":            "ARS",
		"next_date":           "2027-01-10",
		"every_months":        int64(1),
		"payment_method_id":   nil,
		"tax_type":            "local",
		"variable_amount":     false,
		"share_numerator":     int64(1),
		"share_denominator":   int64(1),
		"accepts_global_card": false,
		"global_charges_iva":  false,
		"status":              "active",
	})
	client.AssertDatabaseCount("charges", 0)
}

func TestCreateUSDStartsAsExteriorAndKeepsOptions(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{Name: "Visa", Type: paymentmethods.TypeLocal})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(owner).Post("/pagos", paymentForm(map[string]string{
		"nombre":                   "Spotify",
		"monto":                    "2,99",
		"moneda":                   "USD",
		"proxima_fecha":            "2027-02-01",
		"frecuencia":               "12",
		"medio":                    strconv.FormatInt(method.ID, 10),
		"variable":                 "1",
		"fin_prueba":               "2027-01-20",
		"fecha_fin":                "2027-12-01",
		"partes":                   "3",
		"propias":                  "2",
		"acepta_tarjeta_global":    "1",
		"cobra_iva_tarjeta_global": "1",
	})).AssertRedirect("/pagos")

	created, err := model.Query[models.Payment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.AmountCents != 299 || created.Currency != "USD" || created.TaxType != "exterior" {
		t.Errorf("created = %+v, want USD 2,99 exterior", created)
	}
	if created.EveryMonths != 12 || created.PaymentMethodID == nil || *created.PaymentMethodID != method.ID {
		t.Errorf("frequency or method wrong: %+v", created)
	}
	if !created.VariableAmount || created.TrialEndDate == nil || created.TrialEndDate.String() != "2027-01-20" {
		t.Errorf("variable or trial wrong: %+v", created)
	}
	if created.EndDate == nil || created.EndDate.String() != "2027-12-01" {
		t.Errorf("end date wrong: %+v", created)
	}
	if created.ShareNumerator != 2 || created.ShareDenominator != 3 {
		t.Errorf("share wrong: %+v", created)
	}
	if !created.AcceptsGlobalCard || !created.GlobalChargesIVA {
		t.Errorf("global options wrong: %+v", created)
	}
}

func TestAmountParsingRules(t *testing.T) {
	cases := map[string]int64{
		"600.000":      60000000,
		"600000":       60000000,
		"2,99":         299,
		"2.99":         299,
		"1.234.567,89": 123456789,
		"999.999.999":  99999999900,
	}
	for raw, want := range cases {
		client := tests.New(t)
		client.TravelTo(paymentNow)
		owner := paymentOwner(t, client)
		client.ActingAs(owner).Post("/pagos", paymentForm(map[string]string{"monto": raw})).AssertRedirect("/pagos")
		payment, err := model.Query[models.Payment]().First(client.Context())
		if err != nil {
			t.Fatalf("amount %q: %v", raw, err)
		}
		if payment.AmountCents != want {
			t.Errorf("amount %q stored %d, want %d", raw, payment.AmountCents, want)
		}
	}
}

func TestPaymentValidationKeepsInputAndRejectsBadValues(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	past := paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "abc",
		"proxima_fecha": "2026-12-26",
		"partes":        "1",
		"propias":       "2",
		"fecha_fin":     "2026-12-01",
	})
	client.ActingAs(owner).From("/agregar").Post("/pagos", past).
		AssertRedirectBackWithErrors("monto", "proxima_fecha", "propias", "fecha_fin").
		AssertSessionHasInput("nombre", "Alquiler").
		AssertSessionHasInput("monto", "abc").
		AssertSessionHasInput("proxima_fecha", "2026-12-26")
	client.AssertDatabaseCount("payments", 0)

	longName := strings.Repeat("a", 81)
	client.ActingAs(owner).From("/agregar").Post("/pagos", paymentForm(map[string]string{
		"nombre": longName,
	})).AssertRedirectBackWithErrors("nombre").
		AssertInvalidMessage("nombre", "El nombre puede tener hasta 80 caracteres.")

	client.ActingAs(owner).From("/agregar").Post("/pagos", paymentForm(map[string]string{
		"nombre": strings.Repeat("a", 80),
	})).AssertRedirect("/pagos")

	client.ActingAs(owner).From("/agregar").Post("/pagos", paymentForm(map[string]string{
		"monto": "0",
	})).AssertRedirectBackWithErrors("monto")
}

func TestArchivedPaymentMethodCannotBeChosenButCanStay(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{Name: "Visa", Type: paymentmethods.TypeLocal})
	if err != nil {
		t.Fatal(err)
	}
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"medio": strconv.FormatInt(method.ID, 10),
	}))

	if err := paymentmethods.Archive(client.Context(), method.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(owner).From("/agregar").Post("/pagos", paymentForm(map[string]string{
		"medio": strconv.FormatInt(method.ID, 10),
	})).AssertRedirectBackWithErrors("medio").
		AssertInvalidMessage("medio", "Ese medio de pago está archivado.")
	client.AssertDatabaseCount("payments", 1)

	client.ActingAs(owner).Get("/pagos/"+strconv.FormatInt(payment.ID, 10)+"/editar").
		AssertOK().
		AssertInertia("EditPayment").
		AssertProp("payment.medio", strconv.FormatInt(method.ID, 10))
	client.ActingAs(owner).Put("/pagos/"+strconv.FormatInt(payment.ID, 10), paymentForm(map[string]string{
		"nombre": "Alquiler editado",
		"medio":  strconv.FormatInt(method.ID, 10),
	})).AssertRedirect("/pagos")
}

func TestPreviewCalculatesWithServerPricingAndHandlesMissingQuotes(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	client.ActingAs(owner).PostJSON("/pagos/vista-previa", map[string]any{
		"monto":  "10",
		"moneda": "USD",
	}).AssertOK().AssertJSONPath("status", "missing_quote").
		AssertJSONPath("total", "")

	seedTestRates(t, client)

	client.ActingAs(owner).PostJSON("/pagos/vista-previa", map[string]any{
		"monto":  "10",
		"moneda": "USD",
	}).AssertOK().
		AssertJSONPath("status", "ok").
		AssertJSONPath("total_cents", 2532150).
		AssertJSONPath("total", "$25.321,50").
		AssertJSONPath("estimated", true)

	cash, err := paymentmethods.Create(client.Context(), paymentmethods.New{Name: "Efectivo", Type: paymentmethods.TypeOther})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(owner).PostJSON("/pagos/vista-previa", map[string]any{
		"monto":  "600.000",
		"moneda": "ARS",
		"medio":  strconv.FormatInt(cash.ID, 10),
	}).AssertOK().
		AssertJSONPath("status", "ok").
		AssertJSONPath("total_cents", 60000000).
		AssertJSONPath("total", "$600.000,00").
		AssertJSONPath("estimated", true)

	client.ActingAs(owner).PostJSON("/pagos/vista-previa", map[string]any{
		"monto":    "600.000",
		"moneda":   "ARS",
		"variable": true,
	}).AssertOK().AssertJSONPath("estimated", true)

	client.ActingAs(owner).PostJSON("/pagos/vista-previa", map[string]any{
		"monto":  "abc",
		"moneda": "ARS",
	}).AssertUnprocessable().AssertInvalid("monto")
}

func TestEditPauseResumeAndEndPayment(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"proxima_fecha": "2027-01-10",
	}))

	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Put(path, paymentForm(map[string]string{
		"nombre":        "Alquiler nuevo",
		"monto":         "650.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-02-10",
	})).AssertRedirect("/pagos").AssertSessionHas("status", "Pago actualizado.")

	updated, err := model.Find[models.Payment](client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Alquiler nuevo" || updated.AmountCents != 65000000 || updated.NextDate.String() != "2027-02-10" {
		t.Errorf("updated = %+v", updated)
	}

	client.ActingAs(owner).Post(path+"/pausa", nil).
		AssertRedirect("/pagos").AssertSessionHas("status", "Pago pausado.")
	paused, err := model.Find[models.Payment](client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paused.Status != "paused" || paused.PausedAt == nil {
		t.Errorf("paused = %+v", paused)
	}

	client.Travel(70 * 24 * time.Hour)
	client.ActingAs(owner).Delete(path+"/pausa").
		AssertRedirect("/pagos").AssertSessionHas("status", "Pago reanudado.")
	resumed, err := model.Find[models.Payment](client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Status != "active" || resumed.PausedAt != nil {
		t.Errorf("resumed = %+v", resumed)
	}
	today := payments.Today(client.Context())
	if resumed.NextDate.Before(today) {
		t.Errorf("resumed next date %s is before today %s", resumed.NextDate, today)
	}

	client.ActingAs(owner).Post(path+"/fin", nil).
		AssertRedirect("/pagos").AssertSessionHas("status", "Pago terminado.")
	ended, err := model.Find[models.Payment](client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != "ended" || ended.EndedAt == nil {
		t.Errorf("ended = %+v", ended)
	}
	client.ActingAs(owner).From(path+"/editar").Post(path+"/pausa", nil).AssertRedirectBackWithErrors("pago")
	client.AssertDatabaseCount("charges", 0)
}

func TestEditingNameOnlyKeepsPastNextDateButChangingCadenceRequiresFuture(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	p3, err := payments.Create(client.Context(), payments.New{
		Name:             "Viejo",
		AmountCents:      10000,
		Currency:         "ARS",
		NextDate:         date.Date{Year: 2026, Month: 12, Day: 1},
		EveryMonths:      1,
		TaxType:          "local",
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/pagos/" + strconv.FormatInt(p3.ID, 10)
	client.ActingAs(owner).Put(path, paymentForm(map[string]string{
		"nombre":        "Nuevo nombre",
		"proxima_fecha": "2026-12-01",
	})).AssertRedirect("/pagos")

	client.ActingAs(owner).From(path+"/editar").Put(path, paymentForm(map[string]string{
		"proxima_fecha": "2026-12-01",
		"frecuencia":    "3",
	})).AssertRedirectBackWithErrors("proxima_fecha")
}

func TestDeleteOnlyOfferedWithoutChargesAndEndedShownInList(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	withCharges := createPayment(t, client, owner, paymentForm(map[string]string{"nombre": "Con cobro"}))
	withoutCharges := createPayment(t, client, owner, paymentForm(map[string]string{"nombre": "Sin cobro"}))
	charge := models.Charge{
		PaymentID:   withCharges.ID,
		DueDate:     date.Date{Year: 2027, Month: 1, Day: 10},
		AmountCents: withCharges.AmountCents,
		Currency:    withCharges.Currency,
		Status:      "pending",
	}
	if err := model.Create(client.Context(), &charge); err != nil {
		t.Fatal(err)
	}

	path := "/pagos/" + strconv.FormatInt(withCharges.ID, 10)
	client.ActingAs(owner).From("/pagos").Delete(path).AssertRedirectBackWithErrors("pago")
	client.AssertDatabaseCount("payments", 2)

	client.ActingAs(owner).Delete("/pagos/"+strconv.FormatInt(withoutCharges.ID, 10)).
		AssertRedirect("/pagos").AssertSessionHas("status", "Pago borrado.")
	client.AssertDatabaseCount("payments", 1)

	client.ActingAs(owner).Post(path+"/fin", nil).AssertRedirect("/pagos")

	page := client.ActingAs(owner).Get("/pagos").
		AssertOK().
		AssertInertia("Payments").
		AssertTitle("Pagos · Hornero")
	items := page.Prop[[]map[string]any]("payments")
	if len(items) != 1 {
		t.Fatalf("payments prop = %v, want 1 item", items)
	}
	if items[0]["status"] != "ended" || items[0]["status_label"] != "Terminado" {
		t.Errorf("item status = %v", items[0])
	}
	if items[0]["can_delete"] != false || items[0]["charges_count"] != float64(1) {
		t.Errorf("delete guard wrong: %v", items[0])
	}
}

func TestPaymentsListShowsActivePausedAndEnded(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	createPayment(t, client, owner, paymentForm(map[string]string{"nombre": "Activo"}))
	paused := createPayment(t, client, owner, paymentForm(map[string]string{"nombre": "Pausado"}))
	ended := createPayment(t, client, owner, paymentForm(map[string]string{"nombre": "Terminado"}))
	client.ActingAs(owner).Post("/pagos/"+strconv.FormatInt(paused.ID, 10)+"/pausa", nil).AssertRedirect("/pagos")
	client.ActingAs(owner).Post("/pagos/"+strconv.FormatInt(ended.ID, 10)+"/fin", nil).AssertRedirect("/pagos")

	page := client.ActingAs(owner).Get("/pagos").AssertOK().AssertInertia("Payments")
	items := page.Prop[[]map[string]any]("payments")
	statuses := map[string]string{}
	for _, item := range items {
		statuses[item["name"].(string)] = item["status"].(string)
	}
	if statuses["Activo"] != "active" || statuses["Pausado"] != "paused" || statuses["Terminado"] != "ended" {
		t.Errorf("statuses = %v", statuses)
	}

	client.ActingAs(owner).Get("/ajustes").AssertOK().AssertInertia("Settings")
}

func TestEditPagePrefillsAndPreview(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler",
		"monto":  "600.000",
	}))

	page := client.ActingAs(owner).Get("/pagos/"+strconv.FormatInt(payment.ID, 10)+"/editar").
		AssertOK().
		AssertInertia("EditPayment").
		AssertTitle("Editar pago · Hornero").
		AssertProp("preview.status", "ok").
		AssertProp("preview.total", "$600.000,00")
	form := page.Prop[map[string]any]("payment")
	if form["nombre"] != "Alquiler" || form["monto"] != "600.000" {
		t.Errorf("payment form = %v", form)
	}
	if page.Prop[map[string]any]("preview")["estimated"] != true {
		t.Errorf("no-method preview should be estimated: %v", page.Prop[map[string]any]("preview"))
	}
}

func TestSamplePaymentsSeederCreatesInventedExamples(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	client.Seed("payments")

	list, err := model.Query[models.Payment]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 6 {
		t.Fatalf("seeded %d payments, want 6", len(list))
	}
	var hasARS, hasUSD, hasVariable, hasAnnual, hasShared, hasTrial bool
	for _, payment := range list {
		hasARS = hasARS || payment.Currency == "ARS"
		hasUSD = hasUSD || payment.Currency == "USD"
		hasVariable = hasVariable || payment.VariableAmount
		hasAnnual = hasAnnual || payment.EveryMonths == 12
		hasShared = hasShared || payment.ShareDenominator > 1
		hasTrial = hasTrial || payment.TrialEndDate != nil
	}
	if !hasARS || !hasUSD || !hasVariable || !hasAnnual || !hasShared || !hasTrial {
		t.Errorf("seeded samples missing a case: ARS=%v USD=%v variable=%v annual=%v shared=%v trial=%v",
			hasARS, hasUSD, hasVariable, hasAnnual, hasShared, hasTrial)
	}
	client.AssertDatabaseCount("charges", 0)
}
