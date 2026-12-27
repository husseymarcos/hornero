package backup

import (
	"time"

	"go.laravel.com/date"

	"app/models"
)

const FormatVersion int64 = 1

type Document struct {
	FormatVersion  int64           `json:"format_version"`
	ExportedAt     time.Time       `json:"exported_at"`
	Settings       *Settings       `json:"settings"`
	PaymentMethods []PaymentMethod `json:"payment_methods"`
	Payments       []Payment       `json:"payments"`
	Charges        []Charge        `json:"charges"`
	Rates          []Rate          `json:"rates"`
}

type Settings struct {
	IVABps       int64  `json:"iva_bps"`
	IIBBBps      int64  `json:"iibb_bps"`
	GananciasBps int64  `json:"ganancias_bps"`
	NotifyDays   *int64 `json:"notify_days,omitempty"`
	NotifyHour   *int64 `json:"notify_hour,omitempty"`
	NotifyMinute *int64 `json:"notify_minute,omitempty"`
}

type PaymentMethod struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	USDMode    *string    `json:"usd_mode"`
	ClosingDay *int       `json:"closing_day"`
	DueDay     *int       `json:"due_day"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Payment struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	AmountCents       int64      `json:"amount_cents"`
	Currency          string     `json:"currency"`
	NextDate          date.Date  `json:"next_date"`
	EveryMonths       int64      `json:"every_months"`
	PaymentMethodID   *int64     `json:"payment_method_id"`
	TaxType           string     `json:"tax_type"`
	VariableAmount    bool       `json:"variable_amount"`
	TrialEndDate      *date.Date `json:"trial_end_date"`
	EndDate           *date.Date `json:"end_date"`
	ShareNumerator    int64      `json:"share_numerator"`
	ShareDenominator  int64      `json:"share_denominator"`
	AcceptsGlobalCard bool       `json:"accepts_global_card"`
	GlobalChargesIVA  bool       `json:"global_charges_iva"`
	NotifyMode        string     `json:"notify_mode,omitempty"`
	NotifyDays        *int64     `json:"notify_days,omitempty"`
	Status            string     `json:"status"`
	PausedAt          *time.Time `json:"paused_at"`
	EndedAt           *time.Time `json:"ended_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type Charge struct {
	ID                   int64                   `json:"id"`
	PaymentID            int64                   `json:"payment_id"`
	DueDate              date.Date               `json:"due_date"`
	Status               string                  `json:"status"`
	AmountCents          int64                   `json:"amount_cents"`
	Currency             string                  `json:"currency"`
	ShareNumerator       int64                   `json:"share_numerator"`
	ShareDenominator     int64                   `json:"share_denominator"`
	TaxType              string                  `json:"tax_type"`
	GlobalChargesIVA     bool                    `json:"global_charges_iva"`
	VariableAmount       bool                    `json:"variable_amount"`
	PaymentMethodID      *int64                  `json:"payment_method_id"`
	PaymentMethodName    string                  `json:"payment_method_name"`
	PaymentMethodType    *string                 `json:"payment_method_type"`
	PaymentMethodUSDMode *string                 `json:"payment_method_usd_mode"`
	EstimatedTotalCents  int64                   `json:"estimated_total_cents"`
	PaidTotalCents       *int64                  `json:"paid_total_cents"`
	PaidUSDCents         *int64                  `json:"paid_usd_cents"`
	PaidTaxesCents       *int64                  `json:"paid_taxes_cents"`
	PaidOn               *date.Date              `json:"paid_on"`
	OmittedOn            *date.Date              `json:"omitted_on"`
	Breakdown            *models.ChargeBreakdown `json:"breakdown"`
	Quotes               *models.ChargeQuotes    `json:"quotes"`
	Rates                *models.ChargeRates     `json:"rates"`
	CreatedAt            time.Time               `json:"created_at"`
	UpdatedAt            time.Time               `json:"updated_at"`
}

type Rate struct {
	ID              int64     `json:"id"`
	House           string    `json:"house"`
	Cents           int64     `json:"cents"`
	SourceUpdatedAt time.Time `json:"source_updated_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
