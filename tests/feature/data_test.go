package feature_test

import (
	"encoding/json/v2"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/backup"
	"app/database/factories"
	"app/models"
	"app/paymentmethods"
	"app/tests"
)

func exportData(t *testing.T, client *laraveltest.Client, owner *models.User) ([]byte, backup.Document) {
	t.Helper()

	resp := client.ActingAs(owner).Get("/ajustes/datos").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertHeaderContains("Content-Type", "application/json").
		AssertDownload("hornero-datos.json")

	var doc backup.Document
	if err := json.Unmarshal([]byte(resp.Body), &doc); err != nil {
		t.Fatalf("export is not valid JSON: %v\n%s", err, resp.Body)
	}
	if doc.FormatVersion != backup.FormatVersion {
		t.Fatalf("exported format_version = %d, want %d", doc.FormatVersion, backup.FormatVersion)
	}
	if doc.ExportedAt.IsZero() {
		t.Fatal("exported_at is zero")
	}
	if doc.Settings == nil || doc.PaymentMethods == nil || doc.Payments == nil || doc.Charges == nil || doc.Rates == nil {
		t.Fatalf("export is missing a section: %+v", doc)
	}

	return []byte(resp.Body), doc
}

func writeBackupFile(t *testing.T, raw []byte) string {
	t.Helper()
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(cacheDir, "hornero-tests")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(base, "copia-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "copia.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func seedRichData(t *testing.T, client *laraveltest.Client, owner *models.User) []int64 {
	t.Helper()

	older := models.Rate{
		House:           "oficial",
		Cents:           160000,
		SourceUpdatedAt: time.Date(2026, time.December, 25, 12, 0, 0, 0, time.UTC),
	}
	if err := model.Create(client.Context(), &older); err != nil {
		t.Fatal(err)
	}
	seedTestRates(t, client)

	visa, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:       "Visa",
		Type:       paymentmethods.TypeLocal,
		USDMode:    stringPtr("ars"),
		ClosingDay: intPtr(25),
		DueDay:     intPtr(5),
	})
	if err != nil {
		t.Fatal(err)
	}
	dollars, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name:    "Cuenta dólares",
		Type:    paymentmethods.TypeLocal,
		USDMode: stringPtr("usd"),
	})
	if err != nil {
		t.Fatal(err)
	}
	cash, err := paymentmethods.Create(client.Context(), paymentmethods.New{
		Name: "Efectivo",
		Type: paymentmethods.TypeOther,
	})
	if err != nil {
		t.Fatal(err)
	}

	streaming := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Streaming",
		"monto":         "10",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(visa.ID, 10),
	}))
	streamingPath := "/pagos/" + strconv.FormatInt(streaming.ID, 10)
	client.ActingAs(owner).Get(streamingPath).AssertOK()
	streamingCharge := chargeForPayment(t, client, streaming.ID)
	client.ActingAs(owner).Post(
		streamingPath+"/cobros/"+strconv.FormatInt(streamingCharge.ID, 10)+"/pagado",
		nil,
	).AssertRedirect(streamingPath)

	nube := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Nube",
		"monto":         "5",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(dollars.ID, 10),
	}))
	nubePath := "/pagos/" + strconv.FormatInt(nube.ID, 10)
	client.ActingAs(owner).Get(nubePath).AssertOK()
	nubeCharge := chargeForPayment(t, client, nube.ID)
	client.ActingAs(owner).Post(
		nubePath+"/cobros/"+strconv.FormatInt(nubeCharge.ID, 10)+"/pagado",
		url.Values{"usd": {"5"}, "impuestos": {"2000"}},
	).AssertRedirect(nubePath)

	alquiler := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "600.000",
		"moneda":        "ARS",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(cash.ID, 10),
	}))
	alquilerPath := "/pagos/" + strconv.FormatInt(alquiler.ID, 10)
	client.ActingAs(owner).Get(alquilerPath).AssertOK()
	alquilerCharge := chargeForPayment(t, client, alquiler.ID)
	client.ActingAs(owner).Post(
		alquilerPath+"/cobros/"+strconv.FormatInt(alquilerCharge.ID, 10)+"/omitido",
		nil,
	).AssertRedirect(alquilerPath)

	internet := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Internet",
		"monto":         "45.000",
		"moneda":        "ARS",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(cash.ID, 10),
	}))
	client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(internet.ID, 10)).AssertOK()

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":                   "Música",
		"monto":                    "2,99",
		"moneda":                   "USD",
		"proxima_fecha":            "2027-01-15",
		"frecuencia":               "12",
		"medio":                    strconv.FormatInt(visa.ID, 10),
		"variable":                 "1",
		"fin_prueba":               "2027-01-08",
		"fecha_fin":                "2027-12-31",
		"partes":                   "3",
		"propias":                  "2",
		"acepta_tarjeta_global":    "1",
		"cobra_iva_tarjeta_global": "1",
	}))

	paused := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Pausado",
		"monto":         "1.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-01-05",
	}))
	client.ActingAs(owner).Post("/pagos/"+strconv.FormatInt(paused.ID, 10)+"/pausa", nil).AssertRedirect("/pagos")

	ended := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Terminado",
		"monto":         "1.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-01-06",
	}))
	client.ActingAs(owner).Post("/pagos/"+strconv.FormatInt(ended.ID, 10)+"/fin", nil).AssertRedirect("/pagos")

	if err := paymentmethods.Archive(client.Context(), cash.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(owner).Put(streamingPath, paymentForm(map[string]string{
		"nombre":        "Streaming",
		"monto":         "20",
		"moneda":        "USD",
		"proxima_fecha": "2026-12-27",
		"medio":         strconv.FormatInt(visa.ID, 10),
	})).AssertRedirect("/pagos")

	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"50"},
		"iibb":      {"5"},
		"ganancias": {"40"},
	}).AssertRedirect("/ajustes")

	newer := []models.Rate{
		{House: "oficial", Cents: 300000, SourceUpdatedAt: time.Date(2026, time.December, 27, 14, 0, 0, 0, time.UTC)},
		{House: "bolsa", Cents: 310000, SourceUpdatedAt: time.Date(2026, time.December, 27, 14, 0, 0, 0, time.UTC)},
		{House: "cripto", Cents: 320000, SourceUpdatedAt: time.Date(2026, time.December, 27, 14, 0, 0, 0, time.UTC)},
	}
	for i := range newer {
		if err := model.Create(client.Context(), &newer[i]); err != nil {
			t.Fatal(err)
		}
	}

	list, err := model.Query[models.Payment]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, len(list))
	for _, payment := range list {
		ids = append(ids, payment.ID)
	}

	return ids
}

func paymentDetailSnapshots(t *testing.T, client *laraveltest.Client, owner *models.User, paymentIDs []int64) map[int64]map[string]any {
	t.Helper()

	snapshots := make(map[int64]map[string]any, len(paymentIDs))
	for _, id := range paymentIDs {
		page := client.ActingAs(owner).Get("/pagos/" + strconv.FormatInt(id, 10)).AssertOK()
		snapshots[id] = map[string]any{
			"payment":     page.Prop[any]("payment"),
			"price":       page.Prop[any]("price"),
			"nextDate":    page.Prop[any]("nextDate"),
			"cardDueDate": page.Prop[any]("cardDueDate"),
			"pending":     page.Prop[any]("pending"),
			"advance":     page.Prop[any]("advance"),
			"history":     page.Prop[any]("history"),
			"today":       page.Prop[any]("today"),
		}
	}

	return snapshots
}

func deleteDomainData(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	for _, table := range []string{"charges", "payments", "payment_methods", "rates"} {
		if _, err := db.Table(table).Delete(client.Context()); err != nil {
			t.Fatalf("delete %s: %v", table, err)
		}
	}
}

func assertEmptyDomainWithSettings(t *testing.T, client *laraveltest.Client, owner *models.User, iva, iibb, ganancias string) {
	t.Helper()
	client.AssertDatabaseCount("charges", 0)
	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseCount("payment_methods", 0)
	client.AssertDatabaseCount("rates", 0)
	client.AssertDatabaseHas("settings", db.Values{"iva_bps": parsePercentBps(t, iva), "iibb_bps": parsePercentBps(t, iibb), "ganancias_bps": parsePercentBps(t, ganancias)})
	client.AssertDatabaseCount("users", 1)
	if owner.ID == 0 {
		t.Fatal("owner missing")
	}
}

func parsePercentBps(t *testing.T, raw string) int64 {
	t.Helper()
	parts := strings.Split(raw, ",")
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	fraction := int64(0)
	if len(parts) == 2 {
		text := parts[1]
		if len(text) == 1 {
			text += "0"
		}
		fraction, err = strconv.ParseInt(text, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	return whole*100 + fraction
}

func TestExportRequiresSessionAndSendsNoStoreJSON(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	client.Get("/ajustes/datos").AssertRedirect("/entrar")

	_, doc := exportData(t, client, owner)
	if doc.Settings.IVABps != 2100 || doc.Settings.IIBBBps != 200 || doc.Settings.GananciasBps != 3000 {
		t.Errorf("default settings = %+v, want 2100/200/3000", *doc.Settings)
	}
	if len(doc.PaymentMethods) != 0 || len(doc.Payments) != 0 || len(doc.Charges) != 0 || len(doc.Rates) != 0 {
		t.Errorf("empty export has data: %+v", doc)
	}
}

func TestExportImportRoundTripKeepsAllDataAndHistory(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	paymentIDs := seedRichData(t, client, owner)

	raw, exported := exportData(t, client, owner)
	before := paymentDetailSnapshots(t, client, owner, paymentIDs)

	deleteDomainData(t, client)
	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"1"},
		"iibb":      {"1"},
		"ganancias": {"1"},
	}).AssertRedirect("/ajustes")

	path := writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).
		AssertSuccessful().
		AssertErrorOutputContains("Datos restaurados")

	rawAgain, reimported := exportData(t, client, owner)
	exported.ExportedAt = time.Time{}
	reimported.ExportedAt = time.Time{}
	if !reflect.DeepEqual(exported, reimported) {
		t.Fatalf("round-trip export differs\nbefore: %s\nafter:  %s", raw, rawAgain)
	}

	after := paymentDetailSnapshots(t, client, owner, paymentIDs)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("pending charges and history changed after restore\nbefore: %#v\nafter:  %#v", before, after)
	}

	paid := chargeForPayment(t, client, exported.Payments[0].ID)
	if paid.Status != models.ChargeStatusPaid || paid.PaidTotalCents == nil || *paid.PaidTotalCents != 2532150 {
		t.Fatalf("frozen paid charge changed: %+v", paid)
	}
}

func TestImportRejectsTruncatedFileWithoutPartialWrites(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedRichData(t, client, owner)
	raw, _ := exportData(t, client, owner)

	deleteDomainData(t, client)
	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"11"},
		"iibb":      {"2"},
		"ganancias": {"3"},
	}).AssertRedirect("/ajustes")

	path := writeBackupFile(t, raw[:len(raw)/2])
	client.CommandArgs([]string{"data:import", path}).
		AssertFailed().
		AssertErrorOutputContains("JSON")

	assertEmptyDomainWithSettings(t, client, owner, "11", "2", "3")
}

func TestImportRejectsMissingReferencesWithoutPartialWrites(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedRichData(t, client, owner)
	_, doc := exportData(t, client, owner)

	deleteDomainData(t, client)
	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"12"},
		"iibb":      {"2"},
		"ganancias": {"3"},
	}).AssertRedirect("/ajustes")

	originalMethodID := doc.Payments[0].PaymentMethodID
	missingID := int64(999999)
	doc.Payments[0].PaymentMethodID = &missingID
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).
		AssertFailed().
		AssertErrorOutputContains("no existe")
	assertEmptyDomainWithSettings(t, client, owner, "12", "2", "3")

	doc.Payments[0].PaymentMethodID = originalMethodID
	doc.Charges[0].PaymentID = missingID
	raw, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path = writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).
		AssertFailed().
		AssertErrorOutputContains("no existe")
	assertEmptyDomainWithSettings(t, client, owner, "12", "2", "3")
}

func TestImportRejectsUnknownFormatVersion(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)
	seedRichData(t, client, owner)
	_, doc := exportData(t, client, owner)

	deleteDomainData(t, client)
	client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
		"iva":       {"13"},
		"iibb":      {"2"},
		"ganancias": {"3"},
	}).AssertRedirect("/ajustes")

	doc.FormatVersion = 99
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).
		AssertFailed().
		AssertErrorOutputContains("versión de formato desconocida").
		AssertErrorOutputContains("99")

	assertEmptyDomainWithSettings(t, client, owner, "13", "2", "3")
}

func TestImportRefusesWhenDataAlreadyExistsWithoutTouchingIt(t *testing.T) {
	t.Run("con medio de pago", func(t *testing.T) {
		client := tests.New(t)
		client.TravelTo(paymentNow)
		owner := paymentOwner(t, client)
		method, err := paymentmethods.Create(client.Context(), paymentmethods.New{
			Name: "Visa", Type: paymentmethods.TypeLocal, USDMode: stringPtr("ars"),
		})
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := exportData(t, client, owner)

		client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
			"iva":       {"14"},
			"iibb":      {"2"},
			"ganancias": {"3"},
		}).AssertRedirect("/ajustes")

		path := writeBackupFile(t, raw)
		client.CommandArgs([]string{"data:import", path}).
			AssertFailed().
			AssertErrorOutputContains("ya hay pagos o medios de pago")

		client.AssertDatabaseCount("payment_methods", 1)
		client.AssertDatabaseHas("payment_methods", db.Values{"id": method.ID, "name": "Visa"})
		client.AssertDatabaseHas("settings", db.Values{"iva_bps": int64(1400), "iibb_bps": int64(200), "ganancias_bps": int64(300)})
	})

	t.Run("con pago", func(t *testing.T) {
		client := tests.New(t)
		client.TravelTo(paymentNow)
		owner := paymentOwner(t, client)
		payment := createPayment(t, client, owner, paymentForm(map[string]string{
			"nombre": "Alquiler", "proxima_fecha": "2027-01-10",
		}))
		raw, _ := exportData(t, client, owner)

		client.ActingAs(owner).Put("/ajustes/impuestos", url.Values{
			"iva":       {"15"},
			"iibb":      {"2"},
			"ganancias": {"3"},
		}).AssertRedirect("/ajustes")

		path := writeBackupFile(t, raw)
		client.CommandArgs([]string{"data:import", path}).
			AssertFailed().
			AssertErrorOutputContains("ya hay pagos o medios de pago")

		client.AssertDatabaseCount("payments", 1)
		client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "name": "Alquiler"})
		client.AssertDatabaseHas("settings", db.Values{"iva_bps": int64(1500), "iibb_bps": int64(200), "ganancias_bps": int64(300)})
	})
}

func TestExportContainsNoSecretsAndImportKeepsOwnerAccess(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := client.Create(factories.User)
	if err := model.Update(client.Context(), &owner, db.Values{
		"name":            "Persona Secreta",
		"webauthn_handle": "handle-secreto-123",
	}); err != nil {
		t.Fatal(err)
	}
	code, err := access.InitializeRecoveryCode(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := model.Find[models.User](client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.RecoveryCodeHash == nil {
		t.Fatal("recovery code hash not stored")
	}
	passkey, err := access.AddPasskey(client.Context(), owner.ID, "iPhone", &webauthn.Credential{
		ID: []byte("credential-secreta-123"),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, inviteToken, err := access.InviteOwner(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	invite, err := model.Query[models.OwnerInvite]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	challengeToken, err := access.StartChallenge(
		client.Context(),
		access.PurposeLogin,
		&owner.ID,
		nil,
		webauthn.SessionData{Challenge: "desafio-secreto-1234567890"},
	)
	if err != nil {
		t.Fatal(err)
	}
	challenge, err := model.Query[models.WebAuthnChallenge]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	raw, _ := exportData(t, client, &owner)
	body := string(raw)
	secrets := map[string]string{
		"owner name":            "Persona Secreta",
		"webauthn handle":       "handle-secreto-123",
		"recovery code":         code,
		"recovery hash":         *reloaded.RecoveryCodeHash,
		"passkey credential id": passkey.CredentialID,
		"invite token":          inviteToken,
		"invite hash":           invite.TokenHash,
		"challenge token":       challengeToken,
		"challenge hash":        challenge.TokenHash,
		"challenge data":        challenge.Data,
		"app key":               config.From(client.Context()).App.Key,
	}
	for name, secret := range secrets {
		if secret != "" && strings.Contains(body, secret) {
			t.Errorf("export contains secret %s: %q", name, secret)
		}
	}
	for _, forbidden := range []string{
		`"passkeys"`, `"passkey"`, `"credential"`, `"recovery"`, `"token"`,
		`"session"`, `"webauthn"`, `"password"`, `"remember"`, `"secret"`,
	} {
		if strings.Contains(strings.ToLower(body), forbidden) {
			t.Errorf("export contains forbidden key %s", forbidden)
		}
	}

	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"format_version", "exported_at", "settings", "payment_methods", "payments", "charges", "rates"} {
		if _, ok := top[key]; !ok {
			t.Errorf("export is missing %q", key)
		}
	}
	if len(top) != 7 {
		t.Errorf("export top-level keys = %v, want exactly 7", top)
	}

	deleteDomainData(t, client)
	path := writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).AssertSuccessful()

	client.AssertDatabaseCount("users", 1)
	after, err := model.Find[models.User](client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.ID != owner.ID || after.Name != "Persona Secreta" || after.WebAuthnHandle != "handle-secreto-123" ||
		after.RecoveryCodeHash == nil || *after.RecoveryCodeHash != *reloaded.RecoveryCodeHash {
		t.Errorf("import changed the owner: %+v", after)
	}
	client.AssertDatabaseCount("passkeys", 1)
	client.AssertDatabaseHas("passkeys", db.Values{"id": passkey.ID, "name": "iPhone", "credential_id": passkey.CredentialID})
	client.AssertDatabaseCount("owner_invites", 1)
	client.AssertDatabaseCount("webauthn_challenges", 1)
}
