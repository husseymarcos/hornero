package payments

import (
	"errors"
	"strconv"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/payments"
)

type paymentForm struct {
	ID                int64  `json:"id,omitempty"`
	Name              string `json:"nombre"`
	Amount            string `json:"monto"`
	Currency          string `json:"moneda"`
	NextDate          string `json:"proxima_fecha"`
	Frequency         string `json:"frecuencia"`
	PaymentMethod     string `json:"medio"`
	TaxType           string `json:"tipo_impuesto"`
	VariableAmount    bool   `json:"variable"`
	TrialEnd          string `json:"fin_prueba"`
	EndDate           string `json:"fecha_fin"`
	ShareDenominator  string `json:"partes"`
	ShareNumerator    string `json:"propias"`
	AcceptsGlobalCard bool   `json:"acepta_tarjeta_global"`
	GlobalChargesIVA  bool   `json:"cobra_iva_tarjeta_global"`
	NotifyMode        string `json:"aviso"`
	NotifyDays        string `json:"dias_aviso"`
}

type paymentItem struct {
	ID                    int64  `json:"id"`
	Name                  string `json:"name"`
	Amount                string `json:"amount"`
	AmountCents           int64  `json:"amount_cents"`
	Currency              string `json:"currency"`
	NextDate              string `json:"next_date"`
	EveryMonths           int64  `json:"every_months"`
	Frequency             string `json:"frequency"`
	Status                string `json:"status"`
	StatusLabel           string `json:"status_label"`
	TaxType               string `json:"tax_type"`
	VariableAmount        bool   `json:"variable_amount"`
	PaymentMethodName     string `json:"payment_method_name"`
	PaymentMethodArchived bool   `json:"payment_method_archived"`
	Shared                bool   `json:"shared"`
	ShareNumerator        int64  `json:"share_numerator"`
	ShareDenominator      int64  `json:"share_denominator"`
	TrialEndDate          string `json:"trial_end_date"`
	EndDate               string `json:"end_date"`
	ChargesCount          int    `json:"charges_count"`
	CanDelete             bool   `json:"can_delete"`
	CanPause              bool   `json:"can_pause"`
	CanResume             bool   `json:"can_resume"`
	CanEnd                bool   `json:"can_end"`
}

func Index(r *web.Request) *web.Response {
	if _, err := payments.PersistDue(r); err != nil {
		return web.Fail(err)
	}
	list, err := payments.List(r)
	if err != nil {
		return web.Fail(err)
	}
	methods, err := paymentmethods.List(r)
	if err != nil {
		return web.Fail(err)
	}
	pendingCharges, err := payments.PendingCharges(r)
	if err != nil {
		return web.Fail(err)
	}
	methodByID := make(map[int64]models.PaymentMethod, len(methods))
	for _, method := range methods {
		methodByID[method.ID] = method
	}

	items := make([]paymentItem, 0, len(list))
	for _, payment := range list {
		count, err := payments.ChargesCount(r, payment.ID)
		if err != nil {
			return web.Fail(err)
		}
		item := paymentItem{
			ID:               payment.ID,
			Name:             payment.Name,
			Amount:           payments.FormatAmount(payment.AmountCents, pricing.Currency(payment.Currency)),
			AmountCents:      payment.AmountCents,
			Currency:         payment.Currency,
			NextDate:         payment.NextDate.String(),
			EveryMonths:      payment.EveryMonths,
			Frequency:        payments.FrequencyLabel(payment.EveryMonths),
			Status:           payment.Status,
			StatusLabel:      payments.StatusLabel(payment.Status),
			TaxType:          payment.TaxType,
			VariableAmount:   payment.VariableAmount,
			Shared:           payment.ShareDenominator > 1,
			ShareNumerator:   payment.ShareNumerator,
			ShareDenominator: payment.ShareDenominator,
			ChargesCount:     count,
			CanDelete:        count == 0,
			CanPause:         payment.Status == models.PaymentStatusActive,
			CanResume:        payment.Status == models.PaymentStatusPaused,
			CanEnd:           payment.Status != models.PaymentStatusEnded,
		}
		if payment.TrialEndDate != nil {
			item.TrialEndDate = payment.TrialEndDate.String()
		}
		if payment.EndDate != nil {
			item.EndDate = payment.EndDate.String()
		}
		if payment.PaymentMethodID != nil {
			if method, ok := methodByID[*payment.PaymentMethodID]; ok {
				item.PaymentMethodName = method.Name
				item.PaymentMethodArchived = method.Archived()
			}
		}
		items = append(items, item)
	}

	head.Merge(r, head.Head{Title: "Pagos"})
	return inertia.Render("Payments", inertia.Props{"payments": items, "pendingCharges": pendingCharges})
}

func Create(r *web.Request) *web.Response {
	methods, err := paymentmethods.Available(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Agregar"})
	return inertia.Render("Add", inertia.Props{
		"paymentMethods": methods,
		"today":          payments.Today(r).String(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[payments.Form]()
	if err != nil {
		return web.Fail(err)
	}
	input, err := form.ToNew()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := payments.Create(r, input); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago agregado.")
}

func Show(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := payments.PersistDue(r); err != nil {
		return web.Fail(err)
	}
	detail, err := payments.Detail(r, &payment)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Detalle del pago"})
	return inertia.Render("PaymentDetail", inertia.Props{
		"payment":     detail.Payment,
		"price":       detail.Price,
		"nextDate":    detail.NextDate,
		"cardDueDate": detail.CardDueDate,
		"pending":     detail.Pending,
		"advance":     detail.Advance,
		"history":     detail.History,
		"today":       detail.Today,
		"comparison":  detail.Comparison,
	})
}

func Edit(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := payments.PersistDue(r); err != nil {
		return web.Fail(err)
	}
	methods, err := editMethods(r, &payment)
	if err != nil {
		return web.Fail(err)
	}
	preview, err := payments.PreviewForFormPayment(r, &payment)
	if err != nil {
		return web.Fail(err)
	}
	canDelete, err := canDelete(r, payment.ID)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Editar pago"})
	return inertia.Render("EditPayment", inertia.Props{
		"payment":        formOf(payment),
		"paymentMethods": methods,
		"today":          payments.Today(r).String(),
		"preview":        preview,
		"canDelete":      canDelete,
	})
}

func Update(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[payments.Form]()
	if err != nil {
		return web.Fail(err)
	}
	input, err := form.ToNew()
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.Update(r, &payment, input); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago actualizado.")
}

func Destroy(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "pago")
	if err != nil {
		return web.Fail(err)
	}
	if err := payments.Delete(r, &payment); err != nil {
		if errors.Is(err, payments.ErrHasCharges) {
			return web.Invalid("pago", "No se puede borrar un pago con cobros.")
		}
		return web.Fail(err)
	}
	return web.Redirect("/pagos").With("status", "Pago borrado.")
}

func editMethods(r *web.Request, payment *models.Payment) ([]models.PaymentMethod, error) {
	methods, err := paymentmethods.Available(r)
	if err != nil {
		return nil, err
	}
	if payment.PaymentMethodID == nil {
		return methods, nil
	}
	for _, method := range methods {
		if method.ID == *payment.PaymentMethodID {
			return methods, nil
		}
	}
	current, err := model.Find[models.PaymentMethod](r, *payment.PaymentMethodID)
	if err != nil {
		return methods, nil
	}
	return append(methods, current), nil
}

func canDelete(r *web.Request, paymentID int64) (bool, error) {
	count, err := payments.ChargesCount(r, paymentID)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func formOf(payment models.Payment) paymentForm {
	form := paymentForm{
		ID:                payment.ID,
		Name:              payment.Name,
		Amount:            payments.FormatAmountInput(payment.AmountCents),
		Currency:          payment.Currency,
		NextDate:          payment.NextDate.String(),
		Frequency:         strconv.FormatInt(payment.EveryMonths, 10),
		TaxType:           payment.TaxType,
		VariableAmount:    payment.VariableAmount,
		ShareDenominator:  strconv.FormatInt(payment.ShareDenominator, 10),
		ShareNumerator:    strconv.FormatInt(payment.ShareNumerator, 10),
		AcceptsGlobalCard: payment.AcceptsGlobalCard,
		GlobalChargesIVA:  payment.GlobalChargesIVA,
		NotifyMode:        payment.NotifyMode,
	}
	if form.NotifyMode == "" {
		form.NotifyMode = models.NotifyModeDefault
	}
	if payment.NotifyDays != nil {
		form.NotifyDays = strconv.FormatInt(*payment.NotifyDays, 10)
	}
	if payment.PaymentMethodID != nil {
		form.PaymentMethod = strconv.FormatInt(*payment.PaymentMethodID, 10)
	}
	if payment.TrialEndDate != nil {
		form.TrialEnd = payment.TrialEndDate.String()
	}
	if payment.EndDate != nil {
		form.EndDate = payment.EndDate.String()
	}
	return form
}
