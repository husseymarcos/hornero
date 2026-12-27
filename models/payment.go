package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	PaymentStatusActive = "active"
	PaymentStatusPaused = "paused"
	PaymentStatusEnded  = "ended"

	ChargeStatusPending = "pending"
	ChargeStatusPaid    = "paid"
	ChargeStatusOmitted = "omitted"

	NotifyModeDefault = "default"
	NotifyModeCustom  = "custom"
	NotifyModeNone    = "none"
)

type Payment struct {
	model.Model

	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	AmountCents       int64      `json:"amount_cents" db:"amount_cents"`
	Currency          string     `json:"currency"`
	NextDate          date.Date  `json:"next_date" db:"next_date"`
	EveryMonths       int64      `json:"every_months" db:"every_months"`
	PaymentMethodID   *int64     `json:"payment_method_id" db:"payment_method_id"`
	TaxType           string     `json:"tax_type" db:"tax_type"`
	VariableAmount    bool       `json:"variable_amount" db:"variable_amount"`
	TrialEndDate      *date.Date `json:"trial_end_date" db:"trial_end_date"`
	EndDate           *date.Date `json:"end_date" db:"end_date"`
	ShareNumerator    int64      `json:"share_numerator" db:"share_numerator"`
	ShareDenominator  int64      `json:"share_denominator" db:"share_denominator"`
	AcceptsGlobalCard bool       `json:"accepts_global_card" db:"accepts_global_card"`
	GlobalChargesIVA  bool       `json:"global_charges_iva" db:"global_charges_iva"`
	NotifyMode        string     `json:"notify_mode" db:"notify_mode"`
	NotifyDays        *int64     `json:"notify_days" db:"notify_days"`
	Status            string     `json:"status" db:",default"`
	PausedAt          *time.Time `json:"paused_at" db:"paused_at"`
	EndedAt           *time.Time `json:"ended_at" db:"ended_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	PaymentMethod *PaymentMethod `json:"payment_method,omitzero" model:"belongs_to"`
	Charges       []Charge       `json:"charges,omitzero" model:"has_many"`
}

func (Payment) TableName() string { return "payments" }

// ChargeBreakdown is the frozen price breakdown kept once a charge is paid.
type ChargeBreakdown struct {
	BaseARS   int64 `json:"base_ars"`
	IVA       int64 `json:"iva"`
	IIBB      int64 `json:"iibb"`
	Ganancias int64 `json:"ganancias"`
	Taxes     int64 `json:"taxes"`
	TotalARS  int64 `json:"total_ars"`
	USDPaid   int64 `json:"usd_paid"`
	Estimated bool  `json:"estimated"`
}

type ChargeQuotes struct {
	Oficial int64 `json:"oficial"`
	MEP     int64 `json:"mep"`
	Cripto  int64 `json:"cripto"`
}

type ChargeRates struct {
	IVA       int64 `json:"iva"`
	IIBB      int64 `json:"iibb"`
	Ganancias int64 `json:"ganancias"`
}

type Charge struct {
	model.Model

	ID                   int64                     `json:"id"`
	PaymentID            int64                     `json:"payment_id" db:"payment_id"`
	DueDate              date.Date                 `json:"due_date" db:"due_date"`
	Status               string                    `json:"status" db:",default"`
	AmountCents          int64                     `json:"amount_cents" db:"amount_cents"`
	Currency             string                    `json:"currency"`
	ShareNumerator       int64                     `json:"share_numerator" db:"share_numerator"`
	ShareDenominator     int64                     `json:"share_denominator" db:"share_denominator"`
	TaxType              string                    `json:"tax_type" db:"tax_type"`
	GlobalChargesIVA     bool                      `json:"global_charges_iva" db:"global_charges_iva"`
	VariableAmount       bool                      `json:"variable_amount" db:"variable_amount"`
	PaymentMethodID      *int64                    `json:"payment_method_id" db:"payment_method_id"`
	PaymentMethodName    string                    `json:"payment_method_name" db:"payment_method_name"`
	PaymentMethodType    *string                   `json:"payment_method_type" db:"payment_method_type"`
	PaymentMethodUSDMode *string                   `json:"payment_method_usd_mode" db:"payment_method_usd_mode"`
	EstimatedTotalCents  int64                     `json:"estimated_total_cents" db:"estimated_total_cents"`
	PaidTotalCents       *int64                    `json:"paid_total_cents" db:"paid_total_cents"`
	PaidUSDCents         *int64                    `json:"paid_usd_cents" db:"paid_usd_cents"`
	PaidTaxesCents       *int64                    `json:"paid_taxes_cents" db:"paid_taxes_cents"`
	PaidOn               *date.Date                `json:"paid_on" db:"paid_on"`
	OmittedOn            *date.Date                `json:"omitted_on" db:"omitted_on"`
	Breakdown            *db.JSON[ChargeBreakdown] `json:"breakdown"`
	Quotes               *db.JSON[ChargeQuotes]    `json:"quotes"`
	Rates                *db.JSON[ChargeRates]     `json:"rates"`
	CreatedAt            time.Time                 `json:"created_at"`
	UpdatedAt            time.Time                 `json:"updated_at"`

	Payment *Payment `json:"payment,omitzero" model:"belongs_to"`
}

func (Charge) TableName() string { return "charges" }
