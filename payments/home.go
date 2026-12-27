package payments

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/models"
)

type HomeView struct {
	Today         string            `json:"today"`
	HasPayments   bool              `json:"has_payments"`
	NextPayment   *NextPaymentView  `json:"next_payment"`
	MonthSummary  MonthSummaryView  `json:"month_summary"`
	PendingReview PendingReviewView `json:"pending_review"`
	Calendar      CalendarView      `json:"calendar"`
	Savings       *SavingsView      `json:"savings"`
}

type NextPaymentView struct {
	PaymentID  int64     `json:"payment_id"`
	ChargeID   int64     `json:"charge_id,omitempty"`
	Name       string    `json:"name"`
	DueDate    string    `json:"due_date"`
	DateLabel  string    `json:"date_label"`
	State      string    `json:"state"`
	StateLabel string    `json:"state_label"`
	Price      PriceView `json:"price"`
}

type MonthSummaryView struct {
	Month               string `json:"month"`
	TotalCents          int64  `json:"total_cents"`
	Total               string `json:"total"`
	Estimated           bool   `json:"estimated"`
	USDCents            int64  `json:"usd_cents"`
	USD                 string `json:"usd"`
	MissingQuote        bool   `json:"missing_quote"`
	MissingQuoteMessage string `json:"missing_quote_message"`
}

type PendingReviewView struct {
	Count int `json:"count"`
}

type SavingsView struct {
	TotalCents int64  `json:"total_cents"`
	Total      string `json:"total"`
}

type CalendarView struct {
	Month        string           `json:"month"`
	Charges      []CalendarCharge `json:"charges"`
	TotalCents   int64            `json:"total_cents"`
	Total        string           `json:"total"`
	Estimated    bool             `json:"estimated"`
	MissingQuote bool             `json:"missing_quote"`
}

type CalendarCharge struct {
	ID         string    `json:"id"`
	PaymentID  int64     `json:"payment_id"`
	ChargeID   int64     `json:"charge_id,omitempty"`
	Name       string    `json:"name"`
	DueDate    string    `json:"due_date"`
	State      string    `json:"state"`
	StateLabel string    `json:"state_label"`
	Status     string    `json:"status"`
	Price      PriceView `json:"price"`
}

type PendingChargeView struct {
	ChargeID    int64     `json:"charge_id"`
	PaymentID   int64     `json:"payment_id"`
	PaymentName string    `json:"payment_name"`
	DueDate     string    `json:"due_date"`
	State       string    `json:"state"`
	StateLabel  string    `json:"state_label"`
	Price       PriceView `json:"price"`
}

// PendingCharges lists every overdue charge that still needs confirmation,
// including those from earlier months, with its current estimate.
func PendingCharges(ctx context.Context) ([]PendingChargeView, error) {
	today := Today(ctx)
	pctx, err := loadPricingContext(ctx)
	if err != nil {
		return nil, err
	}
	charges, err := model.Query[models.Charge]().OrderBy("due_date").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	paymentsList, err := model.Query[models.Payment]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	paymentByID := make(map[int64]*models.Payment, len(paymentsList))
	for i := range paymentsList {
		paymentByID[paymentsList[i].ID] = &paymentsList[i]
	}
	lastPaid := make(map[int64]*models.Charge)
	for i := range charges {
		charge := &charges[i]
		if charge.Status == models.ChargeStatusPaid {
			lastPaid[charge.PaymentID] = charge
		}
	}
	items := make([]PendingChargeView, 0)
	for i := range charges {
		charge := &charges[i]
		if charge.Status != models.ChargeStatusPending || !charge.DueDate.Before(today) {
			continue
		}
		est, err := estimateChargeWithLast(charge, pctx, lastPaid[charge.PaymentID])
		if err != nil {
			return nil, err
		}
		name := ""
		if payment := paymentByID[charge.PaymentID]; payment != nil {
			name = payment.Name
		}
		items = append(items, PendingChargeView{
			ChargeID:    charge.ID,
			PaymentID:   charge.PaymentID,
			PaymentName: name,
			DueDate:     charge.DueDate.String(),
			State:       "overdue",
			StateLabel:  "Por confirmar",
			Price:       priceViewFromEstimate(est),
		})
	}
	return items, nil
}

type homeData struct {
	pctx         pricingContext
	today        date.Date
	payments     []models.Payment
	charges      []models.Charge
	paymentByID  map[int64]*models.Payment
	methodByID   map[int64]*models.PaymentMethod
	lastPaid     map[int64]*models.Charge
	storedByKey  map[string]*models.Charge
	chargesByKey map[string]bool
}

// Home assembles the start page from a fixed set of queries. Every charge and
// payment is loaded once and priced from in-memory maps, so the query count
// does not grow with the number of payments.
func Home(ctx context.Context, requestedMonth string) (HomeView, error) {
	today := Today(ctx)
	pctx, err := loadPricingContext(ctx)
	if err != nil {
		return HomeView{}, err
	}
	paymentsList, err := model.Query[models.Payment]().OrderBy("id").Get(ctx)
	if err != nil {
		return HomeView{}, err
	}
	chargesList, err := model.Query[models.Charge]().OrderBy("due_date").OrderBy("id").Get(ctx)
	if err != nil {
		return HomeView{}, err
	}
	methodsList, err := model.Query[models.PaymentMethod]().OrderBy("id").Get(ctx)
	if err != nil {
		return HomeView{}, err
	}

	data := homeData{
		pctx:         pctx,
		today:        today,
		payments:     paymentsList,
		charges:      chargesList,
		paymentByID:  make(map[int64]*models.Payment, len(paymentsList)),
		methodByID:   make(map[int64]*models.PaymentMethod, len(methodsList)),
		lastPaid:     make(map[int64]*models.Charge),
		storedByKey:  make(map[string]*models.Charge, len(chargesList)),
		chargesByKey: make(map[string]bool, len(chargesList)),
	}
	for i := range data.payments {
		payment := &data.payments[i]
		data.paymentByID[payment.ID] = payment
	}
	for _, method := range methodsList {
		methodCopy := method
		data.methodByID[methodCopy.ID] = &methodCopy
	}
	for i := range data.charges {
		charge := &data.charges[i]
		key := chargeKey(charge.PaymentID, charge.DueDate)
		data.storedByKey[key] = charge
		data.chargesByKey[key] = true
		if charge.Status == models.ChargeStatusPaid {
			data.lastPaid[charge.PaymentID] = charge
		}
	}

	calendarMonth := todayMonth(today)
	if year, month, ok := parseMonth(requestedMonth); ok {
		calendarMonth = monthKey(year, month)
	}

	currentCharges, err := data.monthCharges(today.Year, int(today.Month))
	if err != nil {
		return HomeView{}, err
	}
	calendarCharges := currentCharges
	if calendarMonth != todayMonth(today) {
		year, month, _ := splitMonth(calendarMonth)
		calendarCharges, err = data.monthCharges(year, month)
		if err != nil {
			return HomeView{}, err
		}
	}

	summary := summarizeMonth(todayMonth(today), currentCharges)
	calendar := buildCalendar(calendarMonth, calendarCharges)
	pendingCount := 0
	for i := range data.charges {
		charge := &data.charges[i]
		if charge.Status == models.ChargeStatusPending && charge.DueDate.Before(today) {
			pendingCount++
		}
	}
	next, err := data.nextPayment()
	if err != nil {
		return HomeView{}, err
	}
	savingsCents, err := data.monthSavings(today.Year, int(today.Month))
	if err != nil {
		return HomeView{}, err
	}
	var savings *SavingsView
	if savingsCents > 0 {
		savings = &SavingsView{TotalCents: savingsCents, Total: FormatARS(savingsCents)}
	}

	return HomeView{
		Today:         today.String(),
		HasPayments:   len(paymentsList) > 0,
		NextPayment:   next,
		MonthSummary:  summary,
		PendingReview: PendingReviewView{Count: pendingCount},
		Calendar:      calendar,
		Savings:       savings,
	}, nil
}

// monthSavings adds what could be saved by switching the month's still unpaid
// charges to their cheapest accepted form. Confirmed, omitted and non exterior
// USD charges add nothing.
func (d *homeData) monthSavings(year, month int) (int64, error) {
	start := date.Date{Year: year, Month: time.Month(month), Day: 1}
	end := start.AddMonths(1).AddDays(-1)
	total := int64(0)

	for i := range d.charges {
		charge := &d.charges[i]
		if charge.DueDate.Year != year || int(charge.DueDate.Month) != month {
			continue
		}
		if charge.Status != models.ChargeStatusPending {
			continue
		}
		comparison, err := comparisonForCharge(charge, d.paymentByID[charge.PaymentID], d.pctx)
		if err != nil {
			return 0, err
		}
		if comparison != nil {
			total += comparison.SavingsCents
		}
	}

	for i := range d.payments {
		payment := &d.payments[i]
		if payment.Status != models.PaymentStatusActive {
			continue
		}
		sched, err := paymentSchedule(payment)
		if err != nil {
			return 0, err
		}
		dates := sched.Dates(toSchedule(start), toSchedule(end))
		var method *models.PaymentMethod
		if payment.PaymentMethodID != nil {
			method = d.methodByID[*payment.PaymentMethodID]
		}
		for _, due := range dates {
			dueDate := fromSchedule(due)
			if !dueDate.After(d.today) {
				continue
			}
			if d.chargesByKey[chargeKey(payment.ID, dueDate)] {
				continue
			}
			comparison, err := comparisonForPayment(payment, method, d.pctx)
			if err != nil {
				return 0, err
			}
			if comparison != nil {
				total += comparison.SavingsCents
			}
		}
	}
	return total, nil
}

func (d *homeData) monthCharges(year, month int) ([]CalendarCharge, error) {
	start := date.Date{Year: year, Month: time.Month(month), Day: 1}
	end := start.AddMonths(1).AddDays(-1)
	items := make([]CalendarCharge, 0)

	for i := range d.charges {
		charge := &d.charges[i]
		if charge.DueDate.Year != year || int(charge.DueDate.Month) != month {
			continue
		}
		payment := d.paymentByID[charge.PaymentID]
		item, err := calendarChargeFromStored(charge, d.lastPaid[charge.PaymentID], d.pctx, d.today)
		if err != nil {
			return nil, err
		}
		if payment != nil {
			item.Name = payment.Name
		}
		items = append(items, item)
	}

	for i := range d.payments {
		payment := &d.payments[i]
		if payment.Status != models.PaymentStatusActive {
			continue
		}
		sched, err := paymentSchedule(payment)
		if err != nil {
			return nil, err
		}
		dates := sched.Dates(toSchedule(start), toSchedule(end))
		var method *models.PaymentMethod
		if payment.PaymentMethodID != nil {
			method = d.methodByID[*payment.PaymentMethodID]
		}
		for _, due := range dates {
			dueDate := fromSchedule(due)
			if !dueDate.After(d.today) {
				continue
			}
			if d.chargesByKey[chargeKey(payment.ID, dueDate)] {
				continue
			}
			item, err := calendarChargeFromPayment(payment, method, d.pctx, d.lastPaid[payment.ID], dueDate, d.today)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].DueDate != items[j].DueDate {
			return items[i].DueDate < items[j].DueDate
		}
		if items[i].PaymentID != items[j].PaymentID {
			return items[i].PaymentID < items[j].PaymentID
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func calendarChargeFromStored(charge *models.Charge, last *models.Charge, pctx pricingContext, today date.Date) (CalendarCharge, error) {
	state, label := ChargeState(charge, today)
	price := PriceView{}
	if charge.Status == models.ChargeStatusPaid {
		price = paidChargePrice(charge)
	} else {
		est, err := estimateChargeWithLast(charge, pctx, last)
		if err != nil {
			return CalendarCharge{}, err
		}
		price = priceViewFromEstimate(est)
	}
	return CalendarCharge{
		ID:         fmt.Sprintf("c-%d", charge.ID),
		PaymentID:  charge.PaymentID,
		ChargeID:   charge.ID,
		DueDate:    charge.DueDate.String(),
		State:      state,
		StateLabel: label,
		Status:     charge.Status,
		Price:      price,
	}, nil
}

func paidChargePrice(charge *models.Charge) PriceView {
	paidTotal := int64(0)
	if charge.PaidTotalCents != nil {
		paidTotal = *charge.PaidTotalCents
	}
	breakdown := models.ChargeBreakdown{}
	if charge.Breakdown != nil {
		breakdown = charge.Breakdown.V
	}
	price := priceViewFromBreakdown(breakdown)
	price.TotalCents = paidTotal
	price.Total = FormatARS(paidTotal)
	return price
}

func calendarChargeFromPayment(payment *models.Payment, method *models.PaymentMethod, pctx pricingContext, last *models.Charge, dueDate, today date.Date) (CalendarCharge, error) {
	est, err := estimatePaymentWithLast(payment, pctx, method, last)
	if err != nil {
		return CalendarCharge{}, err
	}
	state, label := pendingState(dueDate, today)
	return CalendarCharge{
		ID:         fmt.Sprintf("p-%d-%s", payment.ID, dueDate.String()),
		PaymentID:  payment.ID,
		Name:       payment.Name,
		DueDate:    dueDate.String(),
		State:      state,
		StateLabel: label,
		Status:     models.ChargeStatusPending,
		Price:      priceViewFromEstimate(est),
	}, nil
}

func pendingState(dueDate, today date.Date) (string, string) {
	if dueDate.Before(today) {
		return "overdue", "Por confirmar"
	}
	if dueDate == today {
		return "due_today", "Vence hoy"
	}
	return "upcoming", "Próximo"
}

func summarizeMonth(month string, charges []CalendarCharge) MonthSummaryView {
	total := int64(0)
	usd := int64(0)
	estimated := false
	missingQuotes := make(map[string]bool)
	for _, charge := range charges {
		if charge.Status == models.ChargeStatusPaid || charge.Status == models.ChargeStatusOmitted {
			continue
		}
		if charge.Price.Status != "ok" {
			if charge.Price.MissingQuote != "" {
				missingQuotes[charge.Price.MissingQuote] = true
			}
			continue
		}
		total += charge.Price.TotalCents
		if charge.Price.Estimated {
			estimated = true
		}
		if charge.Price.USDPaidCents > 0 {
			usd += charge.Price.USDPaidCents
		}
	}
	summary := MonthSummaryView{
		Month:        month,
		TotalCents:   total,
		Total:        FormatARS(total),
		Estimated:    estimated,
		USDCents:     usd,
		MissingQuote: len(missingQuotes) > 0,
	}
	if summary.MissingQuote && total == 0 {
		summary.Total = ""
	}
	if usd > 0 {
		summary.USD = FormatAmount(usd, pricing.USD)
	}
	summary.MissingQuoteMessage = missingQuoteMessage(missingQuotes)
	return summary
}

func missingQuoteMessage(names map[string]bool) string {
	if len(names) == 0 {
		return ""
	}
	labels := make([]string, 0, len(names))
	for name := range names {
		switch pricing.QuoteName(name) {
		case pricing.QuoteOficial:
			labels = append(labels, "oficial")
		case pricing.QuoteMEP:
			labels = append(labels, "MEP")
		case pricing.QuoteCripto:
			labels = append(labels, "cripto")
		default:
			labels = append(labels, name)
		}
	}
	sort.Strings(labels)
	if len(labels) == 1 {
		return "Falta la cotización del dólar " + labels[0] + ". El total está incompleto."
	}
	return "Faltan cotizaciones del dólar. El total está incompleto."
}

func buildCalendar(month string, charges []CalendarCharge) CalendarView {
	view := CalendarView{Month: month, Charges: charges}
	for _, charge := range charges {
		if charge.Status == models.ChargeStatusPaid || charge.Status == models.ChargeStatusOmitted {
			continue
		}
		if charge.Price.Status != "ok" {
			view.MissingQuote = true
			continue
		}
		view.TotalCents += charge.Price.TotalCents
		if charge.Price.Estimated {
			view.Estimated = true
		}
	}
	view.Total = FormatARS(view.TotalCents)
	return view
}

type nextCandidate struct {
	due       date.Date
	paymentID int64
	chargeID  int64
	virtual   bool
}

func (d *homeData) nextPayment() (*NextPaymentView, error) {
	var best *nextCandidate
	consider := func(candidate nextCandidate) {
		if best == nil || candidate.due.Before(best.due) ||
			(candidate.due == best.due && (candidate.paymentID < best.paymentID ||
				(candidate.paymentID == best.paymentID && candidate.chargeID < best.chargeID))) {
			value := candidate
			best = &value
		}
	}

	for i := range d.charges {
		charge := &d.charges[i]
		if charge.Status != models.ChargeStatusPending || charge.DueDate.Before(d.today) {
			continue
		}
		consider(nextCandidate{due: charge.DueDate, paymentID: charge.PaymentID, chargeID: charge.ID})
	}
	for i := range d.payments {
		payment := &d.payments[i]
		if payment.Status != models.PaymentStatusActive {
			continue
		}
		due, ok, err := d.nextVirtualDue(payment)
		if err != nil {
			return nil, err
		}
		if ok {
			consider(nextCandidate{due: due, paymentID: payment.ID, virtual: true})
		}
	}
	if best == nil {
		return nil, nil
	}

	var item CalendarCharge
	if !best.virtual {
		charge := d.storedByKey[chargeKey(best.paymentID, best.due)]
		if charge == nil {
			return nil, nil
		}
		built, err := calendarChargeFromStored(charge, d.lastPaid[charge.PaymentID], d.pctx, d.today)
		if err != nil {
			return nil, err
		}
		item = built
	} else {
		payment := d.paymentByID[best.paymentID]
		if payment == nil {
			return nil, nil
		}
		var method *models.PaymentMethod
		if payment.PaymentMethodID != nil {
			method = d.methodByID[*payment.PaymentMethodID]
		}
		built, err := calendarChargeFromPayment(payment, method, d.pctx, d.lastPaid[payment.ID], best.due, d.today)
		if err != nil {
			return nil, err
		}
		item = built
	}
	payment := d.paymentByID[best.paymentID]
	name := item.Name
	if name == "" && payment != nil {
		name = payment.Name
	}
	return &NextPaymentView{
		PaymentID:  best.paymentID,
		ChargeID:   best.chargeID,
		Name:       name,
		DueDate:    best.due.String(),
		DateLabel:  dateLabel(best.due, d.today),
		State:      item.State,
		StateLabel: item.StateLabel,
		Price:      item.Price,
	}, nil
}

func (d *homeData) nextVirtualDue(payment *models.Payment) (date.Date, bool, error) {
	sched, err := paymentSchedule(payment)
	if err != nil {
		return date.Date{}, false, err
	}
	cursor := d.today
	for {
		next, ok := sched.Next(toSchedule(cursor))
		if !ok {
			return date.Date{}, false, nil
		}
		dueDate := fromSchedule(next)
		stored := d.storedByKey[chargeKey(payment.ID, dueDate)]
		if stored != nil {
			if stored.Status == models.ChargeStatusPending {
				return date.Date{}, false, nil
			}
			cursor = dueDate.AddDays(1)
			continue
		}
		return dueDate, true, nil
	}
}

func dateLabel(day, today date.Date) string {
	if day == today {
		return "hoy"
	}
	if day == today.AddDays(1) {
		return "mañana"
	}
	weekdays := [...]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	months := [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	weekday := weekdays[int(day.Weekday())]
	month := months[int(day.Month)-1]
	if day.Year != today.Year {
		return fmt.Sprintf("el %s %d de %s de %d", weekday, day.Day, month, day.Year)
	}
	if day.Month != today.Month {
		return fmt.Sprintf("el %s %d de %s", weekday, day.Day, month)
	}
	return fmt.Sprintf("el %s %d", weekday, day.Day)
}

func todayMonth(today date.Date) string {
	return monthKey(today.Year, int(today.Month))
}

func monthKey(year, month int) string {
	return fmt.Sprintf("%04d-%02d", year, month)
}

func parseMonth(raw string) (int, int, bool) {
	raw = strings.TrimSpace(raw)
	if len(raw) != 7 || raw[4] != '-' {
		return 0, 0, false
	}
	for i, c := range raw {
		if i == 4 {
			continue
		}
		if c < '0' || c > '9' {
			return 0, 0, false
		}
	}
	year, month, ok := splitMonth(raw)
	if !ok || year < 1 || month < 1 || month > 12 {
		return 0, 0, false
	}
	return year, month, true
}

func splitMonth(value string) (int, int, bool) {
	if len(value) != 7 || value[4] != '-' {
		return 0, 0, false
	}
	year := int(value[0]-'0')*1000 + int(value[1]-'0')*100 + int(value[2]-'0')*10 + int(value[3]-'0')
	month := int(value[5]-'0')*10 + int(value[6]-'0')
	if year < 1 || month < 1 || month > 12 {
		return 0, 0, false
	}
	return year, month, true
}
