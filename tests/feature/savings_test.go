package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/payments"
	"app/tests"
)

func comparisonOptions(t *testing.T, comparison map[string]any) map[string]map[string]any {
	t.Helper()
	raw, ok := comparison["options"].([]any)
	if !ok {
		t.Fatalf("comparison options missing: %v", comparison)
	}
	byKey := make(map[string]map[string]any, len(raw))
	for _, entry := range raw {
		option := entry.(map[string]any)
		byKey[option["key"].(string)] = option
	}
	return byKey
}

func TestDetailComparesFormsWithTestQuotes(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Visa",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr(paymentmethods.USDModeARS),
	})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := payments.Create(client.Context(), payments.New{
		Name:              "Streaming",
		AmountCents:       1000,
		Currency:          pricing.USD,
		NextDate:          date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:       1,
		PaymentMethodID:   &method.ID,
		TaxType:           pricing.TaxExterior,
		ShareNumerator:    1,
		ShareDenominator:  1,
		AcceptsGlobalCard: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(payment.ID, 10)).AssertOK()
	comparison := page.Prop[map[string]any]("comparison")
	if comparison == nil {
		t.Fatal("comparison = nil, want comparison for exterior USD payment")
	}
	if comparison["current_key"] != "local_ars" || comparison["cheapest_key"] != "global" {
		t.Errorf("current/cheapest = %v/%v, want local_ars/global", comparison["current_key"], comparison["cheapest_key"])
	}
	if comparison["savings"] != "$7.848,50" || comparison["savings_cents"] != float64(784850) {
		t.Errorf("savings = %v, want $7.848,50 (global vs pesos)", comparison)
	}

	options := comparisonOptions(t, comparison)
	if len(options) != 3 {
		t.Fatalf("options = %d, want 3: %v", len(options), options)
	}
	wantTotals := map[string]string{
		"local_ars": "$25.321,50",
		"local_usd": "$20.437,50",
		"global":    "$17.473,00",
	}
	for key, want := range wantTotals {
		option, ok := options[key]
		if !ok {
			t.Errorf("missing option %s", key)
			continue
		}
		if option["status"] != "ok" || option["total"] != want {
			t.Errorf("%s = %v/%v, want ok/%s", key, option["status"], option["total"], want)
		}
		quotes := option["quotes"].([]any)
		if len(quotes) == 0 {
			t.Errorf("%s has no quotes", key)
		}
		for _, raw := range quotes {
			quote := raw.(map[string]any)
			if quote["date"] != "2026-12-27" || quote["available"] != true || quote["amount"] == "" {
				t.Errorf("%s quote = %v, want dated 2026-12-27 with amount", key, quote)
			}
		}
	}
	if options["local_ars"]["current"] != true || options["global"]["cheapest"] != true {
		t.Errorf("marks current/cheapest wrong: %v", options)
	}
}

func TestComparisonFromPesosToOwnDollarsSavesAndHidesUnacceptedGlobal(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Visa",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr(paymentmethods.USDModeARS),
	})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Streaming",
		AmountCents:      1000,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		PaymentMethodID:  &method.ID,
		TaxType:          pricing.TaxExterior,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(payment.ID, 10)).AssertOK()
	comparison := page.Prop[map[string]any]("comparison")
	options := comparisonOptions(t, comparison)
	if len(options) != 2 {
		t.Fatalf("options = %v, want only local_ars and local_usd", options)
	}
	if _, hasGlobal := options["global"]; hasGlobal {
		t.Errorf("global option present without accepts_global_card: %v", options)
	}
	if options["local_usd"]["cheapest"] != true {
		t.Errorf("cheapest = %v, want local_usd", comparison["cheapest_key"])
	}
	if comparison["savings"] != "$4.884,00" || comparison["savings_cents"] != float64(488400) {
		t.Errorf("savings = %v, want $4.884,00 from pesos to own dollars", comparison)
	}
}

func TestComparisonUnknownComparesAgainstPesosMarkedEstimated(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Streaming",
		AmountCents:      1000,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		TaxType:          pricing.TaxExterior,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(payment.ID, 10)).AssertOK()
	comparison := page.Prop[map[string]any]("comparison")
	if comparison["current_key"] != "unknown" || comparison["estimated"] != true {
		t.Errorf("comparison = %v, want unknown and estimated", comparison)
	}
	options := comparisonOptions(t, comparison)
	current := options["local_ars"]
	if current["current"] != true || current["estimated"] != true || current["total"] != "$25.321,50" {
		t.Errorf("current estimated option = %v, want local_ars $25.321,50 estimated", current)
	}
	if comparison["cheapest_key"] != "local_usd" || comparison["savings"] != "$4.884,00" {
		t.Errorf("comparison savings = %v, want $4.884,00 vs cheapest local_usd", comparison)
	}
}

func TestComparisonOnlyForExteriorUSD(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	localARS, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	localUSD, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler USD",
		AmountCents:      1000,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []int64{localARS.ID, localUSD.ID} {
		page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(id, 10)).AssertOK()
		if got := page.Prop[any]("comparison"); got != nil {
			t.Errorf("payment %d comparison = %v, want nil", id, got)
		}
	}
}

func TestHomeSavingsAddsOnlyUnpaidChargesAndAcceptedForms(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	arsMethod, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Visa",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr(paymentmethods.USDModeARS),
	})
	if err != nil {
		t.Fatal(err)
	}
	create := func(name string, day int, acceptsGlobal bool) *models.Payment {
		t.Helper()
		created, err := payments.Create(client.Context(), payments.New{
			Name:              name,
			AmountCents:       1000,
			Currency:          pricing.USD,
			NextDate:          date.Date{Year: 2026, Month: time.December, Day: day},
			EveryMonths:       1,
			PaymentMethodID:   &arsMethod.ID,
			TaxType:           pricing.TaxExterior,
			ShareNumerator:    1,
			ShareDenominator:  1,
			AcceptsGlobalCard: acceptsGlobal,
		})
		if err != nil {
			t.Fatal(err)
		}
		return created
	}

	// $4.884,00 saving: local ARS -> own dollars.
	saveLocally := create("Sin global", 28, false)
	// $7.848,50 saving: local ARS -> global card accepted.
	saveGlobal := create("Con global", 29, true)
	// Already confirmed: must not add.
	alreadyPaid := create("Pagado", 10, true)
	// Local ARS: comparison does not apply.
	if _, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		PaymentMethodID:  &arsMethod.ID,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	}); err != nil {
		t.Fatal(err)
	}
	// Omitted charge: must not add.
	omitted := create("Omitido", 26, true)

	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	paidCharge := chargesForPayment(t, client, alreadyPaid.ID)[0]
	if err := payments.PayCharge(client.Context(), &paidCharge, payments.ChargePaymentForm{}); err != nil {
		t.Fatal(err)
	}
	omittedCharge := chargesForPayment(t, client, omitted.ID)[0]
	if err := payments.OmitCharge(client.Context(), &omittedCharge); err != nil {
		t.Fatal(err)
	}
	_ = saveLocally
	_ = saveGlobal

	page := client.ActingAs(owner).Get("/").AssertOK()
	savings := page.Prop[map[string]any]("savings")
	// $4.884,00 + $7.848,50 = $12.732,50
	if savings == nil || savings["total"] != "$12.732,50" || savings["total_cents"] != float64(1273250) {
		t.Errorf("savings = %v, want $12.732,50 from the two pending exterior USD charges", savings)
	}
}

func TestHomeSavingsIsAbsentWhenNothingCanBeSaved(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	charge := chargesForPayment(t, client, payment.ID)[0]
	if err := payments.PayCharge(client.Context(), &charge, payments.ChargePaymentForm{}); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/").AssertOK()
	if got := page.Prop[any]("savings"); got != nil {
		t.Errorf("savings = %v, want nil when there is nothing to save", got)
	}
}

func TestAnnualPerceptionsGroupByPaidOnYearAndUndoRemoves(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Visa",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr(paymentmethods.USDModeARS),
	})
	if err != nil {
		t.Fatal(err)
	}
	create := func(name string, amount int64, day int) *models.Payment {
		t.Helper()
		created, err := payments.Create(client.Context(), payments.New{
			Name:             name,
			AmountCents:      amount,
			Currency:         pricing.USD,
			NextDate:         date.Date{Year: 2026, Month: time.December, Day: day},
			EveryMonths:      1,
			PaymentMethodID:  &method.ID,
			TaxType:          pricing.TaxExterior,
			ShareNumerator:   1,
			ShareDenominator: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		return created
	}

	december := create("Diciembre", 1000, 10)
	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	// Pending estimates never sum.
	empty := client.ActingAs(owner).Get("/ajustes").AssertOK()
	if got := empty.Prop[[]map[string]any]("percepciones"); len(got) != 0 {
		t.Fatalf("pending perceptions = %v, want none", got)
	}

	decemberCharge := chargesForPayment(t, client, december.ID)[0]
	if err := payments.PayCharge(client.Context(), &decemberCharge, payments.ChargePaymentForm{PaidOn: "2026-12-15"}); err != nil {
		t.Fatal(err)
	}

	client.TravelTo(time.Date(2027, time.January, 5, 15, 0, 0, 0, time.UTC))
	// Due in December, paid in January: it belongs to January's year.
	january := create("Diciembre pagado en enero", 2000, 20)
	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	januaryCharge := chargesForPayment(t, client, january.ID)[0]
	if januaryCharge.DueDate.String() != "2026-12-20" {
		t.Fatalf("charge due date = %s, want 2026-12-20", januaryCharge.DueDate)
	}
	if err := payments.PayCharge(client.Context(), &januaryCharge, payments.ChargePaymentForm{PaidOn: "2027-01-05"}); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/ajustes").AssertOK()
	years := page.Prop[[]map[string]any]("percepciones")
	if len(years) != 2 {
		t.Fatalf("perception years = %v, want 2027 and 2026", years)
	}
	if years[0]["year"] != float64(2027) || years[0]["total"] != "$9.930,00" {
		t.Errorf("2027 = %v, want $9.930,00", years[0])
	}
	janCharges := years[0]["charges"].([]any)
	if len(janCharges) != 1 {
		t.Fatalf("2027 charges = %v, want one", janCharges)
	}
	janEntry := janCharges[0].(map[string]any)
	if janEntry["payment_name"] != "Diciembre pagado en enero" || janEntry["due_date"] != "2026-12-20" || janEntry["paid_on"] != "2027-01-05" {
		t.Errorf("2027 charge = %v, want December due date paid in January", janEntry)
	}
	if years[1]["year"] != float64(2026) || years[1]["total"] != "$4.965,00" {
		t.Errorf("2026 = %v, want $4.965,00", years[1])
	}

	// Undo removes the charge from the annual total.
	if err := payments.UndoCharge(client.Context(), &januaryCharge); err != nil {
		t.Fatal(err)
	}
	afterUndo := client.ActingAs(owner).Get("/ajustes").AssertOK().Prop[[]map[string]any]("percepciones")
	if len(afterUndo) != 1 || afterUndo[0]["year"] != float64(2026) || afterUndo[0]["total"] != "$4.965,00" {
		t.Errorf("perceptions after undo = %v, want only 2026 $4.965,00", afterUndo)
	}

	if err := payments.UndoCharge(client.Context(), &decemberCharge); err != nil {
		t.Fatal(err)
	}
	afterBoth := client.ActingAs(owner).Get("/ajustes").AssertOK().Prop[[]map[string]any]("percepciones")
	if len(afterBoth) != 0 {
		t.Errorf("perceptions after undoing all = %v, want none", afterBoth)
	}
}
