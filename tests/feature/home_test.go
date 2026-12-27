package feature_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/payments"
	"app/tests"
)

func TestHomeShowsMonthSummaryCalendarAndPendingReview(t *testing.T) {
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
	usdMethod, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Dólares",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr(paymentmethods.USDModeUSD),
	})
	if err != nil {
		t.Fatal(err)
	}

	mustCreate := func(input payments.New) *models.Payment {
		t.Helper()
		created, err := payments.Create(client.Context(), input)
		if err != nil {
			t.Fatal(err)
		}
		return created
	}
	mustCreate(payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      1,
		PaymentMethodID:  &arsMethod.ID,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	mustCreate(payments.New{
		Name:             "Streaming",
		AmountCents:      1000,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 28},
		EveryMonths:      1,
		TaxType:          pricing.TaxExterior,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	mustCreate(payments.New{
		Name:             "Dólares",
		AmountCents:      500,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 29},
		EveryMonths:      1,
		PaymentMethodID:  &usdMethod.ID,
		TaxType:          pricing.TaxExterior,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	gym := mustCreate(payments.New{
		Name:             "Gimnasio",
		AmountCents:      35000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 10},
		EveryMonths:      1,
		PaymentMethodID:  &arsMethod.ID,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	internet := mustCreate(payments.New{
		Name:             "Internet",
		AmountCents:      1000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 5},
		EveryMonths:      1,
		PaymentMethodID:  &arsMethod.ID,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	mustCreate(payments.New{
		Name:             "Seguro anual",
		AmountCents:      1000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.November, Day: 15},
		EveryMonths:      12,
		PaymentMethodID:  &arsMethod.ID,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})

	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	gymCharges := chargesForPayment(t, client, gym.ID)
	if len(gymCharges) != 1 {
		t.Fatalf("gym charges = %d, want 1", len(gymCharges))
	}
	if err := payments.OmitCharge(client.Context(), &gymCharges[0]); err != nil {
		t.Fatal(err)
	}
	internetCharges := chargesForPayment(t, client, internet.ID)
	if len(internetCharges) != 1 {
		t.Fatalf("internet charges = %d, want 1", len(internetCharges))
	}
	if err := payments.PayCharge(client.Context(), &internetCharges[0], payments.ChargePaymentForm{}); err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/").AssertOK().AssertInertia("Home")
	summary := page.Prop[map[string]any]("monthSummary")
	if summary["month"] != "2026-12" {
		t.Errorf("summary month = %v, want 2026-12", summary["month"])
	}
	// $600.000,00 (ARS, vence hoy) + $25.321,50 (USD 10 sin medio)
	// + $10.218,75 (USD 5 con dólares propios). Omitido y pagado no suman.
	if summary["total"] != "$635.540,25" || summary["total_cents"] != float64(63554025) {
		t.Errorf("summary = %v, want $635.540,25", summary)
	}
	if summary["usd"] != "USD 5,00" || summary["usd_cents"] != float64(500) {
		t.Errorf("summary usd = %v, want USD 5,00", summary)
	}
	if summary["estimated"] != true || summary["missing_quote"] != false {
		t.Errorf("summary estimate flags = %v", summary)
	}

	pending := page.Prop[map[string]any]("pendingReview")
	if pending["count"] != float64(1) {
		t.Errorf("pending review = %v, want only the prior-month annual charge", pending)
	}

	next := page.Prop[map[string]any]("nextPayment")
	if next["name"] != "Alquiler" || next["due_date"] != "2026-12-27" || next["date_label"] != "hoy" {
		t.Errorf("next payment = %v", next)
	}
	if next["state"] != "due_today" || next["state_label"] != "Vence hoy" {
		t.Errorf("next state = %v", next)
	}

	calendar := page.Prop[map[string]any]("calendar")
	if calendar["month"] != "2026-12" {
		t.Errorf("calendar month = %v", calendar["month"])
	}
	charges := calendar["charges"].([]any)
	if len(charges) != 5 {
		t.Fatalf("calendar charges = %d, want 5: %v", len(charges), charges)
	}
	byName := map[string]map[string]any{}
	for _, raw := range charges {
		charge := raw.(map[string]any)
		byName[charge["name"].(string)] = charge
	}
	if got := byName["Alquiler"]; got == nil || got["state"] != "due_today" || got["state_label"] != "Vence hoy" || got["price"].(map[string]any)["total"] != "$600.000,00" {
		t.Errorf("Alquiler charge = %v", got)
	}
	if got := byName["Streaming"]; got == nil || got["state"] != "upcoming" || got["state_label"] != "Próximo" || got["price"].(map[string]any)["total"] != "$25.321,50" || got["price"].(map[string]any)["estimated"] != true {
		t.Errorf("Streaming charge = %v", got)
	}
	if got := byName["Dólares"]; got == nil || got["state"] != "upcoming" || got["price"].(map[string]any)["total"] != "$10.218,75" {
		t.Errorf("Dólares charge = %v", got)
	}
	if got := byName["Gimnasio"]; got == nil || got["state"] != "omitted" || got["state_label"] != "Omitido" {
		t.Errorf("Gimnasio charge = %v", got)
	}
	if got := byName["Internet"]; got == nil || got["state"] != "paid" || got["state_label"] != "Pagado" || got["price"].(map[string]any)["total"] != "$10.000,00" {
		t.Errorf("Internet charge = %v", got)
	}

	february := client.ActingAs(owner).Get("/?mes=2027-01").AssertOK()
	janCalendar := february.Prop[map[string]any]("calendar")
	if janCalendar["month"] != "2027-01" {
		t.Errorf("January calendar month = %v", janCalendar["month"])
	}
	janSummary := february.Prop[map[string]any]("monthSummary")
	if janSummary["month"] != "2026-12" || janSummary["total"] != "$635.540,25" {
		t.Errorf("changing month changed current summary: %v", janSummary)
	}

	pagos := client.ActingAs(owner).Get("/pagos").AssertOK().AssertInertia("Payments")
	pendingCharges := pagos.Prop[[]map[string]any]("pendingCharges")
	if len(pendingCharges) != 1 || pendingCharges[0]["payment_name"] != "Seguro anual" || pendingCharges[0]["due_date"] != "2026-11-15" || pendingCharges[0]["state_label"] != "Por confirmar" {
		t.Errorf("pending charges list = %v, want previous-month Seguro anual", pendingCharges)
	}
}

func TestHomeOverduePendingNeverShowsAsPaid(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	_, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 10},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	page := client.ActingAs(owner).Get("/").AssertOK()
	calendar := page.Prop[map[string]any]("calendar")
	charges := calendar["charges"].([]any)
	if len(charges) != 1 {
		t.Fatalf("calendar charges = %v, want only the overdue charge", charges)
	}
	charge := charges[0].(map[string]any)
	if charge["due_date"] != "2026-12-10" || charge["state"] != "overdue" || charge["state_label"] != "Por confirmar" || charge["status"] != "pending" {
		t.Errorf("overdue charge = %v, want overdue/pending, never paid", charge)
	}
	summary := page.Prop[map[string]any]("monthSummary")
	if summary["total"] != "$600.000,00" {
		t.Errorf("summary = %v, want overdue charge included in current month", summary)
	}
	pending := page.Prop[map[string]any]("pendingReview")
	if pending["count"] != float64(1) {
		t.Errorf("pending review = %v, want 1", pending)
	}
}

func TestHomeCardStatementDueNextMonthCountsOnceInChargeMonth(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:       "Visa",
		Type:       paymentmethods.TypeLocal,
		USDMode:    stringPtr(paymentmethods.USDModeARS),
		ClosingDay: intPtr(25),
		DueDay:     intPtr(5),
	})
	if err != nil {
		t.Fatal(err)
	}
	payment, err := payments.Create(client.Context(), payments.New{
		Name:             "Streaming",
		AmountCents:      1000,
		Currency:         pricing.USD,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 27},
		EveryMonths:      12,
		PaymentMethodID:  &method.ID,
		TaxType:          pricing.TaxExterior,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	detail := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(payment.ID, 10)).AssertOK()
	if detail.Prop[map[string]any]("payment")["card_due_date"] != "2027-02-05" {
		t.Fatalf("card due date = %v, want 2027-02-05", detail.Prop[map[string]any]("payment")["card_due_date"])
	}

	december := client.ActingAs(owner).Get("/?mes=2026-12").AssertOK().Prop[map[string]any]("calendar")
	if charges := december["charges"].([]any); len(charges) != 1 {
		t.Fatalf("December charges = %v, want 1", charges)
	}
	february := client.ActingAs(owner).Get("/?mes=2027-02").AssertOK().Prop[map[string]any]("calendar")
	if charges := february["charges"].([]any); len(charges) != 0 {
		t.Fatalf("February charges = %v, want none from the statement due date", charges)
	}
	client.AssertDatabaseCount("charges", 1)
}

func TestHomeMissingQuoteWarnsAndDoesNotCountAsZero(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	_, err := payments.Create(client.Context(), payments.New{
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

	page := client.ActingAs(owner).Get("/").AssertOK()
	summary := page.Prop[map[string]any]("monthSummary")
	if summary["missing_quote"] != true || summary["total"] != "" {
		t.Errorf("summary = %v, want missing quote and no $0 total", summary)
	}
	message, _ := summary["missing_quote_message"].(string)
	if message == "" {
		t.Errorf("missing quote message is empty: %v", summary)
	}
	calendar := page.Prop[map[string]any]("calendar")
	charge := calendar["charges"].([]any)[0].(map[string]any)
	price := charge["price"].(map[string]any)
	if price["status"] != "missing_quote" || price["total"] != "" {
		t.Errorf("charge price = %v, want Sin cotización without $0", price)
	}
}

func TestHomeNextPaymentUsesWordsForTomorrowAndWeekday(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	_, err := payments.Create(client.Context(), payments.New{
		Name:             "Alquiler",
		AmountCents:      60000000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2026, Month: time.December, Day: 28},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := client.ActingAs(owner).Get("/").AssertOK().Prop[map[string]any]("nextPayment")
	if tomorrow["date_label"] != "mañana" {
		t.Errorf("tomorrow date label = %v, want mañana", tomorrow["date_label"])
	}

	client.TravelTo(time.Date(2027, time.January, 1, 15, 0, 0, 0, time.UTC))
	_, err = payments.Create(client.Context(), payments.New{
		Name:             "Gimnasio",
		AmountCents:      3500000,
		Currency:         pricing.ARS,
		NextDate:         date.Date{Year: 2027, Month: time.January, Day: 8},
		EveryMonths:      1,
		TaxType:          pricing.TaxLocal,
		ShareNumerator:   1,
		ShareDenominator: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	friday := client.ActingAs(owner).Get("/").AssertOK().Prop[map[string]any]("nextPayment")
	if friday["date_label"] != "el viernes 8" {
		t.Errorf("friday date label = %v, want el viernes 8", friday["date_label"])
	}
}

func TestHomeUsesBuenosAiresTodayNearMidnight(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, time.December, 28, 2, 30, 0, 0, time.UTC))
	owner := paymentOwner(t, client)
	seedTestRates(t, client)

	_, err := payments.Create(client.Context(), payments.New{
		Name:             "Internet",
		AmountCents:      1000000,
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

	page := client.ActingAs(owner).Get("/").AssertOK()
	if page.Prop[string]("today") != "2026-12-27" {
		t.Errorf("today = %q, want 2026-12-27 (Buenos Aires)", page.Prop[string]("today"))
	}
	charges := page.Prop[map[string]any]("calendar")["charges"].([]any)
	if len(charges) != 1 {
		t.Fatalf("calendar charges = %v", charges)
	}
	charge := charges[0].(map[string]any)
	if charge["due_date"] != "2026-12-27" || charge["state"] != "due_today" || charge["state_label"] != "Vence hoy" {
		t.Errorf("late-night charge = %v, want Vence hoy on 2026-12-27", charge)
	}
}

func TestHomeUsesFixedQueryCountRegardlessOfPaymentCount(t *testing.T) {
	var queries []string
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.QueryListener = func(_ context.Context, q db.ExecutedQuery) {
			queries = append(queries, q.SQL)
		}
	}))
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
	create := func(name string, day int) {
		t.Helper()
		_, err := payments.Create(client.Context(), payments.New{
			Name:             name,
			AmountCents:      1000000,
			Currency:         pricing.ARS,
			NextDate:         date.Date{Year: 2026, Month: time.December, Day: day},
			EveryMonths:      1,
			PaymentMethodID:  &method.ID,
			TaxType:          pricing.TaxLocal,
			ShareNumerator:   1,
			ShareDenominator: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	create("Uno", 27)
	client.ActingAs(owner).Get("/").AssertOK()

	queries = nil
	client.ActingAs(owner).Get("/").AssertOK()
	baseline := len(queries)

	for i, day := range []int{26, 25, 24, 23, 22, 21, 20, 19, 18} {
		create("Pago "+strconv.Itoa(i), day)
	}
	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	queries = nil
	client.ActingAs(owner).Get("/").AssertOK()
	if len(queries) != baseline {
		t.Fatalf("GET / ran %d queries with 10 payments, want %d with 1 payment:\n%v", len(queries), baseline, queries)
	}
}
