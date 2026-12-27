package backup

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/pricing"
	"app/models"
	"app/paymentmethods"
	"app/payments"
	"app/taxes"
)

var ErrNotEmpty = errors.New("no se puede restaurar: ya hay pagos o medios de pago cargados")

type Stats struct {
	PaymentMethods int
	Payments       int
	Charges        int
	Rates          int
}

func ImportFile(ctx context.Context, path string) (Stats, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Stats{}, fmt.Errorf("leer el archivo %q: %w", path, err)
	}

	return importJSON(ctx, raw)
}

func importJSON(ctx context.Context, raw []byte) (Stats, error) {
	doc, err := decode(raw)
	if err != nil {
		return Stats{}, err
	}
	if err := validate(doc); err != nil {
		return Stats{}, fmt.Errorf("el archivo de datos no es válido: %w", err)
	}

	stats := Stats{
		PaymentMethods: len(doc.PaymentMethods),
		Payments:       len(doc.Payments),
		Charges:        len(doc.Charges),
		Rates:          len(doc.Rates),
	}

	methodRows := paymentMethodRows(doc.PaymentMethods)
	paymentRows := paymentRows(doc.Payments)
	chargeRows := chargeRows(doc.Charges)
	rateRows := rateRows(doc.Rates)

	err = db.Transaction(ctx, func(txCtx context.Context) error {
		paymentCount, err := model.Query[models.Payment]().Count(txCtx)
		if err != nil {
			return err
		}
		methodCount, err := model.Query[models.PaymentMethod]().Count(txCtx)
		if err != nil {
			return err
		}
		if paymentCount > 0 || methodCount > 0 {
			return ErrNotEmpty
		}

		if _, err := db.Table("settings").Delete(txCtx); err != nil {
			return err
		}
		now := date.Now(txCtx).UTC()
		notifyDays := models.DefaultNotifyDays
		if doc.Settings.NotifyDays != nil {
			notifyDays = *doc.Settings.NotifyDays
		}
		notifyHour := models.DefaultNotifyHour
		if doc.Settings.NotifyHour != nil {
			notifyHour = *doc.Settings.NotifyHour
		}
		notifyMinute := models.DefaultNotifyMinute
		if doc.Settings.NotifyMinute != nil {
			notifyMinute = *doc.Settings.NotifyMinute
		}
		if err := db.Table("settings").Insert(txCtx, db.Values{
			"iva_bps":       doc.Settings.IVABps,
			"iibb_bps":      doc.Settings.IIBBBps,
			"ganancias_bps": doc.Settings.GananciasBps,
			"notify_days":   notifyDays,
			"notify_hour":   notifyHour,
			"notify_minute": notifyMinute,
			"created_at":    now,
			"updated_at":    now,
		}); err != nil {
			return err
		}

		if len(methodRows) > 0 {
			if err := db.Table("payment_methods").Insert(txCtx, methodRows...); err != nil {
				return err
			}
		}
		if len(paymentRows) > 0 {
			if err := db.Table("payments").Insert(txCtx, paymentRows...); err != nil {
				return err
			}
		}
		if len(chargeRows) > 0 {
			if err := db.Table("charges").Insert(txCtx, chargeRows...); err != nil {
				return err
			}
		}
		if len(rateRows) > 0 {
			if err := db.Table("rates").Insert(txCtx, rateRows...); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return Stats{}, err
	}

	return stats, nil
}

func decode(raw []byte) (Document, error) {
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Document{}, fmt.Errorf("el archivo de datos no es un JSON válido: %w", err)
	}
	if doc.FormatVersion != FormatVersion {
		if doc.FormatVersion == 0 {
			return Document{}, fmt.Errorf("falta la versión del formato; se espera %d", FormatVersion)
		}
		return Document{}, fmt.Errorf("versión de formato desconocida: %d; se espera %d", doc.FormatVersion, FormatVersion)
	}

	return doc, nil
}

func validate(doc Document) error {
	if doc.ExportedAt.IsZero() {
		return errors.New("falta la fecha de exportación")
	}
	if doc.Settings == nil {
		return errors.New("falta la sección de ajustes")
	}
	if err := validateSettings(*doc.Settings); err != nil {
		return err
	}
	if doc.PaymentMethods == nil {
		return errors.New("falta la lista de medios de pago")
	}
	if doc.Payments == nil {
		return errors.New("falta la lista de pagos")
	}
	if doc.Charges == nil {
		return errors.New("falta la lista de cobros")
	}
	if doc.Rates == nil {
		return errors.New("falta la lista de cotizaciones")
	}

	methods, err := validatePaymentMethods(doc.PaymentMethods)
	if err != nil {
		return err
	}
	payments, err := validatePayments(doc.Payments, methods)
	if err != nil {
		return err
	}
	if err := validateCharges(doc.Charges, methods, payments); err != nil {
		return err
	}
	if err := validateRates(doc.Rates); err != nil {
		return err
	}

	return nil
}

func validateSettings(settings Settings) error {
	values := []struct {
		name  string
		value int64
	}{
		{"iva_bps", settings.IVABps},
		{"iibb_bps", settings.IIBBBps},
		{"ganancias_bps", settings.GananciasBps},
	}
	for _, field := range values {
		if field.value < 0 || field.value > taxes.MaxBps {
			return fmt.Errorf("%s fuera de rango: %d", field.name, field.value)
		}
	}
	if settings.NotifyDays != nil && (*settings.NotifyDays < 0 || *settings.NotifyDays > models.MaxNotifyDays) {
		return fmt.Errorf("notify_days fuera de rango: %d", *settings.NotifyDays)
	}
	if settings.NotifyHour != nil && (*settings.NotifyHour < 0 || *settings.NotifyHour > 23) {
		return fmt.Errorf("notify_hour fuera de rango: %d", *settings.NotifyHour)
	}
	if settings.NotifyMinute != nil && (*settings.NotifyMinute < 0 || *settings.NotifyMinute > 59) {
		return fmt.Errorf("notify_minute fuera de rango: %d", *settings.NotifyMinute)
	}
	if settings.NotifyHour != nil || settings.NotifyMinute != nil {
		hour := models.DefaultNotifyHour
		if settings.NotifyHour != nil {
			hour = *settings.NotifyHour
		}
		minute := models.DefaultNotifyMinute
		if settings.NotifyMinute != nil {
			minute = *settings.NotifyMinute
		}
		if hour*60+minute > models.MaxNotifyTimeMinute {
			return fmt.Errorf("hora de aviso fuera de rango")
		}
	}

	return nil
}

func validatePaymentMethods(methods []PaymentMethod) (map[int64]bool, error) {
	seen := make(map[int64]bool, len(methods))
	for i, method := range methods {
		where := fmt.Sprintf("medio de pago %d", i+1)
		if method.ID <= 0 {
			return nil, fmt.Errorf("%s: id inválido", where)
		}
		if seen[method.ID] {
			return nil, fmt.Errorf("%s: id repetido %d", where, method.ID)
		}
		seen[method.ID] = true
		if strings.TrimSpace(method.Name) == "" || utf8.RuneCountInString(method.Name) > paymentmethods.MaxNameRunes {
			return nil, fmt.Errorf("%s: nombre inválido", where)
		}
		switch method.Type {
		case paymentmethods.TypeLocal, paymentmethods.TypeGlobal, paymentmethods.TypeOther:
		default:
			return nil, fmt.Errorf("%s: tipo desconocido %q", where, method.Type)
		}
		if method.USDMode != nil && !validUSDMode(*method.USDMode) {
			return nil, fmt.Errorf("%s: modo de dólares desconocido %q", where, *method.USDMode)
		}
		if method.Type == paymentmethods.TypeLocal && method.USDMode == nil {
			return nil, fmt.Errorf("%s: falta el modo de dólares", where)
		}
		if method.ClosingDay != nil && (*method.ClosingDay < 1 || *method.ClosingDay > 31) {
			return nil, fmt.Errorf("%s: día de cierre fuera de rango", where)
		}
		if method.DueDay != nil && (*method.DueDay < 1 || *method.DueDay > 31) {
			return nil, fmt.Errorf("%s: día de vencimiento fuera de rango", where)
		}
		if !validTimestamp(method.CreatedAt) || !validTimestamp(method.UpdatedAt) ||
			(method.ArchivedAt != nil && !validTimestamp(*method.ArchivedAt)) {
			return nil, fmt.Errorf("%s: fecha inválida", where)
		}
	}

	return seen, nil
}

func validatePayments(list []Payment, methods map[int64]bool) (map[int64]bool, error) {
	seen := make(map[int64]bool, len(list))
	for i, payment := range list {
		where := fmt.Sprintf("pago %d", i+1)
		if payment.ID <= 0 {
			return nil, fmt.Errorf("%s: id inválido", where)
		}
		if seen[payment.ID] {
			return nil, fmt.Errorf("%s: id repetido %d", where, payment.ID)
		}
		seen[payment.ID] = true
		if strings.TrimSpace(payment.Name) == "" || utf8.RuneCountInString(payment.Name) > payments.MaxNameRunes {
			return nil, fmt.Errorf("%s: nombre inválido", where)
		}
		if payment.AmountCents <= 0 || payment.AmountCents > payments.MaxAmountCents {
			return nil, fmt.Errorf("%s: monto inválido", where)
		}
		if payment.Currency != string(pricing.ARS) && payment.Currency != string(pricing.USD) {
			return nil, fmt.Errorf("%s: moneda desconocida %q", where, payment.Currency)
		}
		if payment.NextDate.IsZero() {
			return nil, fmt.Errorf("%s: falta la próxima fecha", where)
		}
		if payment.EveryMonths < 1 || payment.EveryMonths > 24 {
			return nil, fmt.Errorf("%s: frecuencia fuera de rango", where)
		}
		if payment.PaymentMethodID != nil && !methods[*payment.PaymentMethodID] {
			return nil, fmt.Errorf("%s: el medio de pago %d no existe", where, *payment.PaymentMethodID)
		}
		if !validTaxType(payment.TaxType) {
			return nil, fmt.Errorf("%s: tipo de impuesto desconocido %q", where, payment.TaxType)
		}
		if err := validateShare(payment.ShareNumerator, payment.ShareDenominator); err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		if payment.NotifyMode != "" &&
			payment.NotifyMode != models.NotifyModeDefault &&
			payment.NotifyMode != models.NotifyModeCustom &&
			payment.NotifyMode != models.NotifyModeNone {
			return nil, fmt.Errorf("%s: modo de aviso desconocido %q", where, payment.NotifyMode)
		}
		if payment.NotifyMode == models.NotifyModeCustom {
			if payment.NotifyDays == nil || *payment.NotifyDays < 0 || *payment.NotifyDays > models.MaxNotifyDays {
				return nil, fmt.Errorf("%s: días de aviso inválidos", where)
			}
		} else if payment.NotifyDays != nil {
			return nil, fmt.Errorf("%s: días de aviso inesperados", where)
		}
		if payment.Status != models.PaymentStatusActive &&
			payment.Status != models.PaymentStatusPaused &&
			payment.Status != models.PaymentStatusEnded {
			return nil, fmt.Errorf("%s: estado desconocido %q", where, payment.Status)
		}
		if !validTimestamp(payment.CreatedAt) || !validTimestamp(payment.UpdatedAt) ||
			(payment.PausedAt != nil && !validTimestamp(*payment.PausedAt)) ||
			(payment.EndedAt != nil && !validTimestamp(*payment.EndedAt)) {
			return nil, fmt.Errorf("%s: fecha inválida", where)
		}
	}

	return seen, nil
}

func validateCharges(list []Charge, methods map[int64]bool, paymentIDs map[int64]bool) error {
	seen := make(map[int64]bool, len(list))
	seenDue := make(map[string]bool, len(list))
	for i, charge := range list {
		where := fmt.Sprintf("cobro %d", i+1)
		if charge.ID <= 0 {
			return fmt.Errorf("%s: id inválido", where)
		}
		if seen[charge.ID] {
			return fmt.Errorf("%s: id repetido %d", where, charge.ID)
		}
		seen[charge.ID] = true
		if !paymentIDs[charge.PaymentID] {
			return fmt.Errorf("%s: el pago %d no existe", where, charge.PaymentID)
		}
		if charge.DueDate.IsZero() {
			return fmt.Errorf("%s: falta el vencimiento", where)
		}
		if charge.Status != models.ChargeStatusPending &&
			charge.Status != models.ChargeStatusPaid &&
			charge.Status != models.ChargeStatusOmitted {
			return fmt.Errorf("%s: estado desconocido %q", where, charge.Status)
		}
		dueKey := fmt.Sprintf("%d|%s", charge.PaymentID, charge.DueDate.String())
		if seenDue[dueKey] {
			return fmt.Errorf("%s: vencimiento repetido para el pago %d", where, charge.PaymentID)
		}
		seenDue[dueKey] = true
		if charge.AmountCents <= 0 || charge.AmountCents > payments.MaxAmountCents {
			return fmt.Errorf("%s: monto inválido", where)
		}
		if charge.Currency != string(pricing.ARS) && charge.Currency != string(pricing.USD) {
			return fmt.Errorf("%s: moneda desconocida %q", where, charge.Currency)
		}
		if !validTaxType(charge.TaxType) {
			return fmt.Errorf("%s: tipo de impuesto desconocido %q", where, charge.TaxType)
		}
		if err := validateShare(charge.ShareNumerator, charge.ShareDenominator); err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if charge.PaymentMethodID != nil && !methods[*charge.PaymentMethodID] {
			return fmt.Errorf("%s: el medio de pago %d no existe", where, *charge.PaymentMethodID)
		}
		if utf8.RuneCountInString(charge.PaymentMethodName) > paymentmethods.MaxNameRunes {
			return fmt.Errorf("%s: nombre de medio de pago inválido", where)
		}
		if charge.PaymentMethodType != nil && !validMethodType(*charge.PaymentMethodType) {
			return fmt.Errorf("%s: tipo de medio de pago desconocido %q", where, *charge.PaymentMethodType)
		}
		if charge.PaymentMethodUSDMode != nil && !validUSDMode(*charge.PaymentMethodUSDMode) {
			return fmt.Errorf("%s: modo de dólares desconocido %q", where, *charge.PaymentMethodUSDMode)
		}
		if charge.EstimatedTotalCents < 0 ||
			(charge.PaidTotalCents != nil && *charge.PaidTotalCents < 0) ||
			(charge.PaidUSDCents != nil && *charge.PaidUSDCents < 0) ||
			(charge.PaidTaxesCents != nil && *charge.PaidTaxesCents < 0) {
			return fmt.Errorf("%s: importe negativo", where)
		}
		if charge.Breakdown != nil {
			if err := validateBreakdown(*charge.Breakdown); err != nil {
				return fmt.Errorf("%s: %w", where, err)
			}
		}
		if charge.Quotes != nil {
			if charge.Quotes.Oficial < 0 || charge.Quotes.MEP < 0 || charge.Quotes.Cripto < 0 {
				return fmt.Errorf("%s: cotización negativa", where)
			}
		}
		if charge.Rates != nil {
			if !validBps(charge.Rates.IVA) || !validBps(charge.Rates.IIBB) || !validBps(charge.Rates.Ganancias) {
				return fmt.Errorf("%s: porcentaje fuera de rango", where)
			}
		}
		if !validTimestamp(charge.CreatedAt) || !validTimestamp(charge.UpdatedAt) {
			return fmt.Errorf("%s: fecha inválida", where)
		}
	}

	return nil
}

func validateRates(list []Rate) error {
	seen := make(map[int64]bool, len(list))
	for i, rate := range list {
		where := fmt.Sprintf("cotización %d", i+1)
		if rate.ID <= 0 {
			return fmt.Errorf("%s: id inválido", where)
		}
		if seen[rate.ID] {
			return fmt.Errorf("%s: id repetido %d", where, rate.ID)
		}
		seen[rate.ID] = true
		if rate.House != "oficial" && rate.House != "bolsa" && rate.House != "cripto" {
			return fmt.Errorf("%s: casa desconocida %q", where, rate.House)
		}
		if rate.Cents <= 0 {
			return fmt.Errorf("%s: cotización inválida", where)
		}
		if !validTimestamp(rate.SourceUpdatedAt) || !validTimestamp(rate.CreatedAt) || !validTimestamp(rate.UpdatedAt) {
			return fmt.Errorf("%s: fecha inválida", where)
		}
	}

	return nil
}

func validateBreakdown(breakdown models.ChargeBreakdown) error {
	if breakdown.BaseARS < 0 || breakdown.IVA < 0 || breakdown.IIBB < 0 ||
		breakdown.Ganancias < 0 || breakdown.Taxes < 0 || breakdown.TotalARS < 0 ||
		breakdown.USDPaid < 0 {
		return errors.New("desglose con importe negativo")
	}

	return nil
}

func validateShare(numerator, denominator int64) error {
	if denominator < 1 || denominator > payments.MaxShareParts || numerator < 1 || numerator > denominator {
		return errors.New("partes fuera de rango")
	}

	return nil
}

func validTimestamp(t time.Time) bool {
	return !t.IsZero()
}

func validMethodType(value string) bool {
	switch value {
	case paymentmethods.TypeLocal, paymentmethods.TypeGlobal, paymentmethods.TypeOther:
		return true
	}

	return false
}

func validUSDMode(value string) bool {
	switch value {
	case paymentmethods.USDModeARS, paymentmethods.USDModeUSD, paymentmethods.USDModeUnknown:
		return true
	}

	return false
}

func validTaxType(value string) bool {
	switch pricing.TaxType(value) {
	case pricing.TaxLocal, pricing.TaxExterior, pricing.TaxCustom:
		return true
	}

	return false
}

func validBps(value int64) bool {
	return value >= 0 && value <= taxes.MaxBps
}

func paymentMethodRows(methods []PaymentMethod) []db.Values {
	rows := make([]db.Values, 0, len(methods))
	for _, method := range methods {
		rows = append(rows, db.Values{
			"id":          method.ID,
			"name":        method.Name,
			"type":        method.Type,
			"usd_mode":    nullableStringValue(method.USDMode),
			"closing_day": nullableIntValue(method.ClosingDay),
			"due_day":     nullableIntValue(method.DueDay),
			"archived_at": nullableTimeValue(method.ArchivedAt),
			"created_at":  method.CreatedAt.UTC(),
			"updated_at":  method.UpdatedAt.UTC(),
		})
	}

	return rows
}

func paymentRows(list []Payment) []db.Values {
	rows := make([]db.Values, 0, len(list))
	for _, payment := range list {
		notifyMode := payment.NotifyMode
		if notifyMode == "" {
			notifyMode = models.NotifyModeDefault
		}
		rows = append(rows, db.Values{
			"id":                  payment.ID,
			"name":                payment.Name,
			"amount_cents":        payment.AmountCents,
			"currency":            payment.Currency,
			"next_date":           payment.NextDate,
			"every_months":        payment.EveryMonths,
			"payment_method_id":   nullableInt64Value(payment.PaymentMethodID),
			"tax_type":            payment.TaxType,
			"variable_amount":     payment.VariableAmount,
			"trial_end_date":      nullableDateValue(payment.TrialEndDate),
			"end_date":            nullableDateValue(payment.EndDate),
			"share_numerator":     payment.ShareNumerator,
			"share_denominator":   payment.ShareDenominator,
			"accepts_global_card": payment.AcceptsGlobalCard,
			"global_charges_iva":  payment.GlobalChargesIVA,
			"notify_mode":         notifyMode,
			"notify_days":         nullableInt64Value(payment.NotifyDays),
			"status":              payment.Status,
			"paused_at":           nullableTimeValue(payment.PausedAt),
			"ended_at":            nullableTimeValue(payment.EndedAt),
			"created_at":          payment.CreatedAt.UTC(),
			"updated_at":          payment.UpdatedAt.UTC(),
		})
	}

	return rows
}

func chargeRows(list []Charge) []db.Values {
	rows := make([]db.Values, 0, len(list))
	for _, charge := range list {
		rows = append(rows, db.Values{
			"id":                      charge.ID,
			"payment_id":              charge.PaymentID,
			"due_date":                charge.DueDate,
			"status":                  charge.Status,
			"amount_cents":            charge.AmountCents,
			"currency":                charge.Currency,
			"share_numerator":         charge.ShareNumerator,
			"share_denominator":       charge.ShareDenominator,
			"tax_type":                charge.TaxType,
			"global_charges_iva":      charge.GlobalChargesIVA,
			"variable_amount":         charge.VariableAmount,
			"payment_method_id":       nullableInt64Value(charge.PaymentMethodID),
			"payment_method_name":     charge.PaymentMethodName,
			"payment_method_type":     nullableStringValue(charge.PaymentMethodType),
			"payment_method_usd_mode": nullableStringValue(charge.PaymentMethodUSDMode),
			"estimated_total_cents":   charge.EstimatedTotalCents,
			"paid_total_cents":        nullableInt64Value(charge.PaidTotalCents),
			"paid_usd_cents":          nullableInt64Value(charge.PaidUSDCents),
			"paid_taxes_cents":        nullableInt64Value(charge.PaidTaxesCents),
			"paid_on":                 nullableDateValue(charge.PaidOn),
			"omitted_on":              nullableDateValue(charge.OmittedOn),
			"breakdown":               nullableJSONValue(charge.Breakdown),
			"quotes":                  nullableJSONValue(charge.Quotes),
			"rates":                   nullableJSONValue(charge.Rates),
			"created_at":              charge.CreatedAt.UTC(),
			"updated_at":              charge.UpdatedAt.UTC(),
		})
	}

	return rows
}

func rateRows(list []Rate) []db.Values {
	rows := make([]db.Values, 0, len(list))
	for _, rate := range list {
		rows = append(rows, db.Values{
			"id":                rate.ID,
			"house":             rate.House,
			"cents":             rate.Cents,
			"source_updated_at": rate.SourceUpdatedAt.UTC(),
			"created_at":        rate.CreatedAt.UTC(),
			"updated_at":        rate.UpdatedAt.UTC(),
		})
	}

	return rows
}

func nullableStringValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableIntValue(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableInt64Value(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableTimeValue(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC()
}

func nullableDateValue(value *date.Date) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableJSONValue[T any](value *T) any {
	if value == nil {
		return nil
	}
	return db.NewJSON(*value)
}
