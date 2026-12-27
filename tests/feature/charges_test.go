package feature_test

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/paymentmethods"
	"app/payments"
	"app/tests"
)

func chargeForPayment(t *testing.T, client interface {
	Context() context.Context
}, paymentID int64) models.Charge {
	t.Helper()
	list, err := model.Query[models.Charge]().WhereEq("payment_id", paymentID).OrderBy("due_date").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Fatal("charge was not created")
	}
	return list[0]
}

func chargesForPayment(t *testing.T, client interface {
	Context() context.Context
}, paymentID int64) []models.Charge {
	t.Helper()
	list, err := model.Query[models.Charge]().WhereEq("payment_id", paymentID).OrderBy("due_date").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestChargesPersistIsScheduledHourly(t *testing.T) {
	client := tests.New(t)
	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("charges:persist")
}

func TestPersistDueCreatesPendingChargesOnceAndCommandRuns(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         "ARS",
		NextDate:         date.Date{Year: 2026, Month: 12, Day: 27},
		EveryMonths:      1,
		TaxType:          "local",
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	count, err := payments.PersistDue(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("first PersistDue inserted %d charges, want 1", count)
	}
	count, err = payments.PersistDue(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("second PersistDue inserted %d charges, want 0", count)
	}
	client.AssertDatabaseCount("charges", 1)

	client.Command("charges:persist").AssertSuccessful()
	client.AssertDatabaseCount("charges", 1)

	charge := chargeForPayment(t, client, payment.ID)
	if charge.DueDate.String() != "2026-12-27" || charge.Status != models.ChargeStatusPending {
		t.Errorf("charge = %+v", charge)
	}
	if charge.AmountCents != payment.AmountCents || charge.Currency != payment.Currency || charge.ShareDenominator != 1 {
		t.Errorf("snapshot wrong: %+v", charge)
	}
}

func TestServerOffFortyDaysCreatesMissedChargesAsPendingOnHomeAndDetail(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      10000000,
		Currency:         "ARS",
		NextDate:         date.Date{Year: 2026, Month: 12, Day: 10},
		EveryMonths:      1,
		TaxType:          "local",
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(40 * 24 * time.Hour)

	client.ActingAs(owner).Get("/").AssertOK().AssertInertia("Home")
	charges := chargesForPayment(t, client, payment.ID)
	if len(charges) != 2 {
		t.Fatalf("got %d charges after 40 days, want 2", len(charges))
	}
	for _, charge := range charges {
		if charge.Status != models.ChargeStatusPending {
			t.Errorf("charge %s status = %s, want pending", charge.DueDate, charge.Status)
		}
	}

	page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(payment.ID, 10)).
		AssertOK().
		AssertInertia("PaymentDetail").
		AssertTitle("Detalle del pago · Hornero")
	pending := page.Prop[[]map[string]any]("pending")
	if len(pending) != 2 {
		t.Fatalf("pending prop = %v, want 2", pending)
	}
	if pending[0]["state"] != "overdue" || pending[0]["state_label"] != "Por confirmar" {
		t.Errorf("pending state = %v", pending[0])
	}
}

func TestPaidChargeStaysFrozenWhenPaymentTaxesAndQuotesChange(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)
	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Visa",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr("ars"),
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/pagos"
	client.ActingAs(owner).Post(path, paymentForm(map[string]string{
		"nombre":        "Streaming",
		"monto":         "10",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(method.ID, 10),
	})).AssertRedirect("/pagos")
	list, err := model.Query[models.Payment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	detailPath := "/pagos/" + strconv.FormatInt(list.ID, 10)
	client.ActingAs(owner).Get(detailPath).AssertOK().AssertInertia("PaymentDetail")
	charge := chargeForPayment(t, client, list.ID)

	client.ActingAs(owner).Post(detailPath+"/cobros/"+strconv.FormatInt(charge.ID, 10)+"/pagado", nil).
		AssertRedirect(detailPath).
		AssertSessionHas("status", "Cobro confirmado.")
	paid := chargeForPayment(t, client, list.ID)
	if paid.Status != models.ChargeStatusPaid || paid.PaidTotalCents == nil || *paid.PaidTotalCents != 2532150 {
		t.Fatalf("paid charge = %+v", paid)
	}
	if paid.EstimatedTotalCents != 2532150 || paid.Breakdown == nil || paid.Quotes == nil || paid.Rates == nil {
		t.Fatalf("paid snapshot incomplete: %+v", paid)
	}
	originalGanancias := paid.Breakdown.V.Ganancias
	originalIVABps := paid.Rates.V.IVA

	client.ActingAs(owner).Put(detailPath, paymentForm(map[string]string{
		"nombre":        "Streaming",
		"monto":         "20",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(method.ID, 10),
	})).AssertRedirect("/pagos")
	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva": {"50"}, "iibb": {"5"}, "ganancias": {"40"},
	}).AssertRedirect("/ajustes")
	for house, cents := range map[string]int64{"oficial": 300000, "bolsa": 310000, "cripto": 320000} {
		rate := models.Rate{House: house, Cents: cents, SourceUpdatedAt: paymentNow}
		if err := model.Create(client.Context(), &rate); err != nil {
			t.Fatal(err)
		}
	}

	page := client.ActingAs(owner).Get(detailPath).AssertOK()
	price := page.Prop[map[string]any]("price")
	if price["total"] == "$25.321,50" {
		t.Fatalf("current payment price did not change: %v", price)
	}
	history := page.Prop[[]map[string]any]("history")
	if len(history) != 1 {
		t.Fatalf("history = %v, want 1", history)
	}
	if history[0]["paid_total"] != "$25.321,50" || history[0]["estimated_total"] != "$25.321,50" {
		t.Errorf("history paid/estimate changed: %v", history[0])
	}

	after := chargeForPayment(t, client, list.ID)
	if after.Status != models.ChargeStatusPaid || after.PaidTotalCents == nil || *after.PaidTotalCents != 2532150 {
		t.Fatalf("paid total changed: %+v", after)
	}
	if after.Breakdown == nil || after.Breakdown.V.Ganancias != originalGanancias || after.Breakdown.V.TotalARS != 2532150 {
		t.Fatalf("breakdown changed: %+v", after.Breakdown)
	}
	if after.Rates == nil || after.Rates.V.IVA != originalIVABps || after.Quotes == nil || after.Quotes.V.Oficial != 165500 {
		t.Fatalf("rates/quotes changed: %+v %+v", after.Rates, after.Quotes)
	}
	client.AssertDatabaseCount("charges", 1)
}

func TestPendingChargeKeepsPriceWhileFutureChargesUseNewPrice(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "600.000",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Get(path).AssertOK()

	pendingBefore := chargeForPayment(t, client, payment.ID)
	if pendingBefore.AmountCents != 60000000 {
		t.Fatalf("pending amount = %d, want old price", pendingBefore.AmountCents)
	}

	client.ActingAs(owner).Put(path, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "700.000",
		"proxima_fecha": "2026-12-27",
	})).AssertRedirect("/pagos")

	pendingAfter := chargeForPayment(t, client, payment.ID)
	if pendingAfter.AmountCents != 60000000 {
		t.Errorf("pending charge changed to %d after price edit", pendingAfter.AmountCents)
	}
	page := client.ActingAs(owner).Get(path).AssertOK()
	pending := page.Prop[[]map[string]any]("pending")
	if len(pending) != 1 {
		t.Fatalf("pending = %v", pending)
	}
	price := pending[0]["price"].(map[string]any)
	if price["total"] != "$600.000,00" {
		t.Errorf("pending price = %v, want old price", price["total"])
	}
	currentPrice := page.Prop[map[string]any]("price")
	if currentPrice["total"] != "$700.000,00" {
		t.Errorf("current price = %v, want new price", currentPrice["total"])
	}
	advance := page.Prop[map[string]any]("advance")
	if advance == nil {
		t.Fatal("advance prop missing")
	}
	advPrice := advance["price"].(map[string]any)
	if advPrice["total"] != "$700.000,00" {
		t.Errorf("future price = %v, want new price", advPrice["total"])
	}
}

func TestPauseTwoMonthsResumeDoesNotCreateChargesInPausedPeriod(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Gimnasio",
		"proxima_fecha": "2026-12-30",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Post(path+"/pausa", nil).AssertRedirect("/pagos")

	client.Travel(60 * 24 * time.Hour)
	client.ActingAs(owner).Get(path).AssertOK()
	client.AssertDatabaseCount("charges", 0)

	client.ActingAs(owner).Delete(path+"/pausa").AssertRedirect("/pagos").AssertSessionHas("status", "Pago reanudado.")
	resumed, err := model.Find[models.Payment](client.Context(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.NextDate.Before(payments.Today(client.Context())) {
		t.Fatalf("resumed next date %s is before today", resumed.NextDate)
	}
	client.AssertDatabaseCount("charges", 0)

	client.Travel(3 * 24 * time.Hour)
	client.ActingAs(owner).Get(path).AssertOK()
	charges := chargesForPayment(t, client, payment.ID)
	if len(charges) != 1 || charges[0].DueDate.String() != "2027-02-28" {
		t.Fatalf("charges after resume = %+v, want only 2027-02-28", charges)
	}
}

func TestDoubleTapPaidStoresOnlyOneAndKeepsFirstValues(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "600.000",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Get(path).AssertOK()
	charge := chargeForPayment(t, client, payment.ID)
	payPath := path + "/cobros/" + strconv.FormatInt(charge.ID, 10) + "/pagado"

	client.ActingAs(owner).Post(payPath, nil).AssertRedirect(path)
	client.ActingAs(owner).Post(payPath, url.Values{
		"importe": {"1"},
	}).AssertRedirect(path)

	client.AssertDatabaseCount("charges", 1)
	paid := chargeForPayment(t, client, payment.ID)
	if paid.Status != models.ChargeStatusPaid || paid.PaidTotalCents == nil || *paid.PaidTotalCents != 60000000 {
		t.Fatalf("double tap changed the paid charge: %+v", paid)
	}
}

func TestBuenosAiresLateNightStillShowsDueToday(t *testing.T) {
	client := tests.New(t)
	late := time.Date(2026, time.December, 28, 2, 30, 0, 0, time.UTC)
	client.TravelTo(late)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Internet",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	page := client.ActingAs(owner).Get(path).AssertOK().AssertInertia("PaymentDetail")

	pending := page.Prop[[]map[string]any]("pending")
	if len(pending) != 1 {
		t.Fatalf("pending = %v, want 1", pending)
	}
	if pending[0]["due_date"] != "2026-12-27" || pending[0]["state"] != "due_today" || pending[0]["state_label"] != "Vence hoy" {
		t.Errorf("late-night charge = %v, want Vence hoy", pending[0])
	}
	paymentProp := page.Prop[map[string]any]("payment")
	if paymentProp["next_date"] != "2026-12-27" || paymentProp["next_state_label"] != "Vence hoy" {
		t.Errorf("payment next = %v", paymentProp)
	}
	charges := chargesForPayment(t, client, payment.ID)
	if len(charges) != 1 || charges[0].DueDate.String() != "2026-12-27" {
		t.Errorf("charges = %+v, want only 2026-12-27", charges)
	}
}

func TestLocalUSDPayAcceptsUSDAndTaxesAmounts(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)
	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Cuenta dólares",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr("usd"),
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(owner).Post("/pagos", paymentForm(map[string]string{
		"nombre":        "Servicio",
		"monto":         "10",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(method.ID, 10),
	})).AssertRedirect("/pagos")
	payment, err := model.Query[models.Payment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Get(path).AssertOK()
	charge := chargeForPayment(t, client, payment.ID)

	client.ActingAs(owner).Post(path+"/cobros/"+strconv.FormatInt(charge.ID, 10)+"/pagado", url.Values{
		"usd":       {"10"},
		"impuestos": {"4000"},
	}).AssertRedirect(path)

	paid := chargeForPayment(t, client, payment.ID)
	if paid.Status != models.ChargeStatusPaid {
		t.Fatalf("status = %s", paid.Status)
	}
	if paid.PaidUSDCents == nil || *paid.PaidUSDCents != 1000 {
		t.Errorf("paid USD = %v", paid.PaidUSDCents)
	}
	if paid.PaidTaxesCents == nil || *paid.PaidTaxesCents != 400000 {
		t.Errorf("paid taxes = %v", paid.PaidTaxesCents)
	}
	if paid.PaidTotalCents == nil || *paid.PaidTotalCents != 2063100 {
		t.Errorf("paid total = %v, want 2063100", paid.PaidTotalCents)
	}
	if paid.Breakdown == nil || paid.Breakdown.V.BaseARS != 1663100 || paid.Breakdown.V.Taxes != 400000 {
		t.Errorf("breakdown = %+v", paid.Breakdown)
	}
}

func TestAdvancePaymentDoesNotDuplicateWhenDateArrives(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Seguro",
		"monto":         "10.000",
		"proxima_fecha": "2027-01-10",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	page := client.ActingAs(owner).Get(path).AssertOK()
	advance := page.Prop[map[string]any]("advance")
	if advance == nil {
		t.Fatal("advance prop missing")
	}
	if advance["due_date"] != "2027-01-10" {
		t.Errorf("advance = %v", advance)
	}

	client.ActingAs(owner).Post(path+"/cobros/adelantado", nil).AssertRedirect(path)
	client.ActingAs(owner).Post(path+"/cobros/adelantado", nil).AssertRedirect(path)
	charges := chargesForPayment(t, client, payment.ID)
	if len(charges) != 1 || charges[0].DueDate.String() != "2027-01-10" || charges[0].Status != models.ChargeStatusPaid {
		t.Fatalf("advanced charges = %+v", charges)
	}

	client.Travel(14 * 24 * time.Hour)
	client.ActingAs(owner).Get(path).AssertOK()
	client.AssertDatabaseCount("charges", 1)
	page = client.ActingAs(owner).Get(path).AssertOK()
	history := page.Prop[[]map[string]any]("history")
	if len(history) != 1 || history[0]["paid_total"] != "$10.000,00" {
		t.Errorf("history after due date = %v", history)
	}
}

func TestVariableAmountUsesLastRealTotalWithoutDividingOrAddingTaxesAgain(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Gimnasio",
		"monto":         "35.000",
		"proxima_fecha": "2026-12-27",
		"partes":        "3",
		"propias":       "1",
		"variable":      "1",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	page := client.ActingAs(owner).Get(path).AssertOK()
	pending := page.Prop[[]map[string]any]("pending")
	before := pending[0]["price"].(map[string]any)
	if before["total"] != "$11.666,67" {
		t.Fatalf("variable estimate before paying = %v", before)
	}
	charge := chargeForPayment(t, client, payment.ID)

	client.ActingAs(owner).Post(path+"/cobros/"+strconv.FormatInt(charge.ID, 10)+"/pagado", url.Values{
		"importe": {"12.000"},
	}).AssertRedirect(path)
	client.Travel(31 * 24 * time.Hour)
	page = client.ActingAs(owner).Get(path).AssertOK()
	pending = page.Prop[[]map[string]any]("pending")
	if len(pending) != 1 {
		t.Fatalf("next pending = %v, want 1", pending)
	}
	next := pending[0]["price"].(map[string]any)
	if next["total"] != "$12.000,00" || next["estimated"] != true {
		t.Errorf("next variable estimate = %v, want $12.000,00 estimated", next)
	}
}

func TestOmitAndUndoReturnChargeToPending(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Internet",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Get(path).AssertOK()
	charge := chargeForPayment(t, client, payment.ID)
	chargePath := path + "/cobros/" + strconv.FormatInt(charge.ID, 10)

	client.ActingAs(owner).Post(chargePath+"/omitido", nil).
		AssertRedirect(path).
		AssertSessionHas("status", "Cobro omitido.")
	omitted := chargeForPayment(t, client, payment.ID)
	if omitted.Status != models.ChargeStatusOmitted || omitted.OmittedOn == nil {
		t.Fatalf("omitted charge = %+v", omitted)
	}

	client.ActingAs(owner).Delete(chargePath+"/estado").
		AssertRedirect(path).
		AssertSessionHas("status", "Cobro vuelto a pendiente.")
	undone := chargeForPayment(t, client, payment.ID)
	if undone.Status != models.ChargeStatusPending || undone.PaidOn != nil || undone.OmittedOn != nil || undone.PaidTotalCents != nil {
		t.Fatalf("undone charge = %+v", undone)
	}
}

func TestMissingQuoteShowsSinCotizacionAndManualPayStillWorks(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Servicio USD",
		"monto":         "10",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	page := client.ActingAs(owner).Get(path).AssertOK()
	price := page.Prop[map[string]any]("price")
	if price["status"] != "missing_quote" || price["total"] != "" {
		t.Errorf("missing quote price = %v", price)
	}
	pending := page.Prop[[]map[string]any]("pending")
	pendingPrice := pending[0]["price"].(map[string]any)
	if pendingPrice["status"] != "missing_quote" || pendingPrice["total"] != "" {
		t.Errorf("missing quote pending = %v", pendingPrice)
	}

	charge := chargeForPayment(t, client, payment.ID)
	payPath := path + "/cobros/" + strconv.FormatInt(charge.ID, 10) + "/pagado"
	client.ActingAs(owner).From(path).Post(payPath, nil).AssertRedirectBackWithErrors("importe")
	client.ActingAs(owner).Post(payPath, url.Values{"importe": {"5000"}}).AssertRedirect(path)
	paid := chargeForPayment(t, client, payment.ID)
	if paid.Status != models.ChargeStatusPaid || paid.PaidTotalCents == nil || *paid.PaidTotalCents != 500000 {
		t.Fatalf("manual pay = %+v", paid)
	}
}

func TestDetailShowsCardDueDateAndGananciasCanBeCorrected(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)
	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:       "Visa",
		Type:       paymentmethods.TypeLocal,
		USDMode:    stringPtr("ars"),
		ClosingDay: intPtr(25),
		DueDay:     intPtr(5),
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(owner).Post("/pagos", paymentForm(map[string]string{
		"nombre":        "Streaming",
		"monto":         "10",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(method.ID, 10),
	})).AssertRedirect("/pagos")
	payment, err := model.Query[models.Payment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	page := client.ActingAs(owner).Get(path).AssertOK()
	if page.Prop[map[string]any]("payment")["card_due_date"] != "2027-02-05" {
		t.Errorf("card due date = %v", page.Prop[map[string]any]("payment")["card_due_date"])
	}
	charge := chargeForPayment(t, client, payment.ID)
	client.ActingAs(owner).Post(path+"/cobros/"+strconv.FormatInt(charge.ID, 10)+"/pagado", url.Values{
		"importe":   {"25.000"},
		"ganancias": {"5.000"},
	}).AssertRedirect(path)
	paid := chargeForPayment(t, client, payment.ID)
	if paid.PaidTotalCents == nil || *paid.PaidTotalCents != 2500000 || paid.EstimatedTotalCents != 2532150 {
		t.Fatalf("paid = %+v", paid)
	}
	if paid.Breakdown == nil || paid.Breakdown.V.Ganancias != 500000 {
		t.Fatalf("ganancias override = %+v", paid.Breakdown)
	}
	page = client.ActingAs(owner).Get(path).AssertOK()
	history := page.Prop[[]map[string]any]("history")
	if history[0]["difference"] != "-$321,50" {
		t.Errorf("difference = %v, want -$321,50", history[0]["difference"])
	}
}

func TestConcurrentDoubleConfirmationDoesNotDuplicateOrOverwrite(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "600.000",
		"proxima_fecha": "2026-12-27",
	}))
	path := "/pagos/" + strconv.FormatInt(payment.ID, 10)
	client.ActingAs(owner).Get(path).AssertOK()
	charge := chargeForPayment(t, client, payment.ID)

	first := charge
	second := charge
	errFirst := payments.PayCharge(client.Context(), &first, payments.ChargePaymentForm{})
	errSecond := payments.PayCharge(client.Context(), &second, payments.ChargePaymentForm{})
	if errFirst != nil || errSecond != nil {
		t.Fatalf("PayCharge errors: %v, %v", errFirst, errSecond)
	}
	if errors.Is(errFirst, payments.ErrNoNextDate) || errors.Is(errSecond, payments.ErrNoNextDate) {
		t.Fatal("unexpected no next date")
	}
	client.AssertDatabaseCount("charges", 1)
	paid := chargeForPayment(t, client, payment.ID)
	if paid.Status != models.ChargeStatusPaid || paid.PaidTotalCents == nil || *paid.PaidTotalCents != 60000000 {
		t.Fatalf("paid = %+v", paid)
	}
}

func stringPtr(value string) *string { return &value }
func intPtr(value int) *int          { return &value }
