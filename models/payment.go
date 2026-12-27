package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

const (
	PaymentStatusActive = "active"
	PaymentStatusPaused = "paused"
	PaymentStatusEnded  = "ended"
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
	Status            string     `json:"status" db:",default"`
	PausedAt          *time.Time `json:"paused_at" db:"paused_at"`
	EndedAt           *time.Time `json:"ended_at" db:"ended_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	PaymentMethod *PaymentMethod `json:"payment_method,omitzero" model:"belongs_to"`
	Charges       []Charge       `json:"charges,omitzero" model:"has_many"`
}

func (Payment) TableName() string { return "payments" }

type Charge struct {
	model.Model

	ID          int64     `json:"id"`
	PaymentID   int64     `json:"payment_id" db:"payment_id"`
	DueDate     date.Date `json:"due_date" db:"due_date"`
	Status      string    `json:"status" db:",default"`
	AmountCents int64     `json:"amount_cents" db:"amount_cents"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Payment *Payment `json:"payment,omitzero" model:"belongs_to"`
}

func (Charge) TableName() string { return "charges" }
