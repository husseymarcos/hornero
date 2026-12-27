package notifications

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/internal/schedule"
	"app/models"
	"app/payments"
)

const (
	MessageTitle      = "Hornero"
	MaxDetailedEvents = 3
	CutoffHour        = 21
	ArgentinaTimeZone = "America/Argentina/Buenos_Aires"
)

var BuenosAires = mustLoadBuenosAires()

type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

type digestEvent struct {
	days      int64
	paymentID int64
	kind      string
	name      string
	amount    int64
	currency  string
}

func mustLoadBuenosAires() *time.Location {
	location, err := time.LoadLocation(ArgentinaTimeZone)
	if err != nil {
		panic(err)
	}
	return location
}

func LoadMessage(ctx context.Context, now time.Time) (*Message, error) {
	prefs, err := LoadPreferences(ctx)
	if err != nil {
		return nil, err
	}
	today := dayOf(now)
	paymentsList, err := model.Query[models.Payment]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	chargesList, err := model.Query[models.Charge]().
		OrderBy("payment_id").
		OrderBy("due_date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	active := make(map[int64]*models.Payment, len(paymentsList))
	activeList := make([]*models.Payment, 0, len(paymentsList))
	for i := range paymentsList {
		payment := &paymentsList[i]
		if payment.Status != models.PaymentStatusActive {
			continue
		}
		active[payment.ID] = payment
		activeList = append(activeList, payment)
	}

	settled := make(map[string]bool, len(chargesList))
	seen := make(map[string]bool, len(chargesList))
	events := make([]digestEvent, 0)

	for i := range chargesList {
		charge := &chargesList[i]
		payment := active[charge.PaymentID]
		if payment == nil {
			continue
		}
		key := chargeDateKey(charge.PaymentID, charge.DueDate)
		if charge.Status == models.ChargeStatusPaid || charge.Status == models.ChargeStatusOmitted {
			settled[key] = true
			continue
		}
		if charge.Status != models.ChargeStatusPending {
			continue
		}
		days, enabled := effectiveNotifyDays(payment, prefs.Days)
		if !enabled {
			continue
		}
		if !targetDate(charge.DueDate, today, days) {
			continue
		}
		seen[key] = true
		events = append(events, digestEvent{
			days:      eventDays(charge.DueDate, today, days),
			paymentID: payment.ID,
			kind:      "charge",
			name:      payment.Name,
			amount:    charge.AmountCents,
			currency:  charge.Currency,
		})
	}

	for _, payment := range activeList {
		days, enabled := effectiveNotifyDays(payment, prefs.Days)
		if !enabled {
			continue
		}
		sched, err := paymentSchedule(payment)
		if err != nil {
			return nil, err
		}
		lastTarget := today
		if days > 0 {
			lastTarget = today.AddDays(int(days))
		}
		for _, due := range sched.Dates(toSchedule(today), toSchedule(lastTarget)) {
			dueDate := fromSchedule(due)
			if !targetDate(dueDate, today, days) {
				continue
			}
			key := chargeDateKey(payment.ID, dueDate)
			if settled[key] || seen[key] {
				continue
			}
			seen[key] = true
			events = append(events, digestEvent{
				days:      eventDays(dueDate, today, days),
				paymentID: payment.ID,
				kind:      "charge",
				name:      payment.Name,
				amount:    payment.AmountCents,
				currency:  payment.Currency,
			})
		}

		if payment.TrialEndDate == nil {
			continue
		}
		trialTarget := today
		if days > 0 {
			trialTarget = today.AddDays(int(days))
		}
		if *payment.TrialEndDate == trialTarget {
			events = append(events, digestEvent{
				days:      days,
				paymentID: payment.ID,
				kind:      "trial",
				name:      payment.Name,
				amount:    payment.AmountCents,
				currency:  payment.Currency,
			})
		}
	}

	if len(events) == 0 {
		return nil, nil
	}
	return composeMessage(events), nil
}

func effectiveNotifyDays(payment *models.Payment, defaultDays int64) (int64, bool) {
	switch payment.NotifyMode {
	case models.NotifyModeNone:
		return 0, false
	case models.NotifyModeCustom:
		if payment.NotifyDays == nil {
			return defaultDays, true
		}
		days := *payment.NotifyDays
		if days < 0 || days > models.MaxNotifyDays {
			return defaultDays, true
		}
		return days, true
	default:
		return defaultDays, true
	}
}

func targetDate(due, today date.Date, days int64) bool {
	if due == today {
		return true
	}
	if days <= 0 {
		return false
	}
	return due == today.AddDays(int(days))
}

func eventDays(due, today date.Date, days int64) int64 {
	if due == today {
		return 0
	}
	if days > 0 {
		return days
	}
	return 0
}

func composeMessage(events []digestEvent) *Message {
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].days != events[j].days {
			return events[i].days < events[j].days
		}
		if events[i].paymentID != events[j].paymentID {
			return events[i].paymentID < events[j].paymentID
		}
		if events[i].kind != events[j].kind {
			return events[i].kind == "charge"
		}
		return events[i].name < events[j].name
	})

	url := "/"
	if len(events) == 1 {
		url = fmt.Sprintf("/pagos/%d", events[0].paymentID)
	}

	body := ""
	if len(events) > MaxDetailedEvents {
		body = summarizeEvents(events)
	} else {
		body = detailEvents(events)
	}
	return &Message{
		Title: MessageTitle,
		Body:  body,
		URL:   url,
	}
}

func detailEvents(events []digestEvent) string {
	groups := make(map[int64][]string)
	order := make([]int64, 0)
	for _, item := range events {
		if _, exists := groups[item.days]; !exists {
			order = append(order, item.days)
		}
		text := item.name + " " + payments.FormatAmount(item.amount, paymentsCurrency(item.currency))
		if item.kind == "trial" {
			text += " (fin de prueba)"
		}
		groups[item.days] = append(groups[item.days], text)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	parts := make([]string, 0, len(order))
	for _, days := range order {
		parts = append(parts, groupLabel(days)+": "+strings.Join(groups[days], ", "))
	}
	body := strings.Join(parts, ". ")
	if !strings.HasSuffix(body, ".") {
		body += "."
	}
	return body
}

func summarizeEvents(events []digestEvent) string {
	counts := make(map[int64]int)
	for _, item := range events {
		counts[item.days]++
	}
	order := make([]int64, 0, len(counts))
	for days := range counts {
		order = append(order, days)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })

	if len(order) == 1 && order[0] == 0 {
		return fmt.Sprintf("Tenés %d avisos para hoy. Abrí Hornero para verlos.", len(events))
	}
	segments := make([]string, 0, len(order))
	for _, days := range order {
		count := counts[days]
		if days == 0 {
			segments = append(segments, fmt.Sprintf("%d hoy", count))
		} else if days == 1 {
			segments = append(segments, fmt.Sprintf("%d en 1 día", count))
		} else {
			segments = append(segments, fmt.Sprintf("%d en %d días", count, days))
		}
	}
	return fmt.Sprintf("Tenés %d avisos: %s. Abrí Hornero para verlos.", len(events), strings.Join(segments, ", "))
}

func groupLabel(days int64) string {
	if days == 0 {
		return "Hoy"
	}
	if days == 1 {
		return "En 1 día"
	}
	return fmt.Sprintf("En %d días", days)
}

func paymentSchedule(payment *models.Payment) (schedule.Schedule, error) {
	var end schedule.Date
	if payment.EndDate != nil {
		end = toSchedule(*payment.EndDate)
	}
	return schedule.New(toSchedule(payment.NextDate), int(payment.EveryMonths), end)
}

func chargeDateKey(paymentID int64, due date.Date) string {
	return fmt.Sprintf("%d|%s", paymentID, due.String())
}

func toSchedule(d date.Date) schedule.Date {
	return schedule.Date{Year: d.Year, Month: int(d.Month), Day: d.Day}
}

func fromSchedule(d schedule.Date) date.Date {
	return date.Date{Year: d.Year, Month: time.Month(d.Month), Day: d.Day}
}

func dayOf(t time.Time) date.Date {
	local := t.In(BuenosAires)
	return date.Date{Year: local.Year(), Month: local.Month(), Day: local.Day()}
}

func paymentsCurrency(currency string) pricing.Currency {
	if currency == "USD" {
		return pricing.USD
	}
	return pricing.ARS
}
