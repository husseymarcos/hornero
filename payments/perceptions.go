package payments

import (
	"context"
	"sort"

	"go.laravel.com/model"

	"app/models"
)

type PerceptionChargeView struct {
	ChargeID    int64  `json:"charge_id"`
	PaymentID   int64  `json:"payment_id"`
	PaymentName string `json:"payment_name"`
	PaidOn      string `json:"paid_on"`
	DueDate     string `json:"due_date"`
	AmountCents int64  `json:"amount_cents"`
	Amount      string `json:"amount"`
}

type PerceptionYearView struct {
	Year       int                    `json:"year"`
	TotalCents int64                  `json:"total_cents"`
	Total      string                 `json:"total"`
	Charges    []PerceptionChargeView `json:"charges"`
}

// AnnualPerceptions totals confirmed Ganancias perceptions per calendar year
// of payment date. Estimates, omitted charges and undone charges never count.
func AnnualPerceptions(ctx context.Context) ([]PerceptionYearView, error) {
	charges, err := model.Query[models.Charge]().
		WhereEq("status", models.ChargeStatusPaid).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	paymentsList, err := model.Query[models.Payment]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	paymentName := make(map[int64]string, len(paymentsList))
	for i := range paymentsList {
		paymentName[paymentsList[i].ID] = paymentsList[i].Name
	}

	byYear := make(map[int]*PerceptionYearView)
	for i := range charges {
		charge := &charges[i]
		if charge.PaidOn == nil || charge.Breakdown == nil {
			continue
		}
		ganancias := charge.Breakdown.V.Ganancias
		if ganancias <= 0 {
			continue
		}
		year := charge.PaidOn.Year
		entry := byYear[year]
		if entry == nil {
			entry = &PerceptionYearView{Year: year}
			byYear[year] = entry
		}
		entry.TotalCents += ganancias
		entry.Charges = append(entry.Charges, PerceptionChargeView{
			ChargeID:    charge.ID,
			PaymentID:   charge.PaymentID,
			PaymentName: paymentName[charge.PaymentID],
			PaidOn:      charge.PaidOn.String(),
			DueDate:     charge.DueDate.String(),
			AmountCents: ganancias,
			Amount:      FormatARS(ganancias),
		})
	}

	years := make([]int, 0, len(byYear))
	for year := range byYear {
		years = append(years, year)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	result := make([]PerceptionYearView, 0, len(years))
	for _, year := range years {
		entry := byYear[year]
		entry.Total = FormatARS(entry.TotalCents)
		sort.Slice(entry.Charges, func(i, j int) bool {
			if entry.Charges[i].PaidOn != entry.Charges[j].PaidOn {
				return entry.Charges[i].PaidOn > entry.Charges[j].PaidOn
			}
			return entry.Charges[i].ChargeID > entry.Charges[j].ChargeID
		})
		result = append(result, *entry)
	}
	return result, nil
}
