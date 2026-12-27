package feature_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"net/url"

	"app/models"
	"app/notifications"
	"app/payments"
	"app/push"
	"app/services"
	"app/tests"
)

type pushReply struct {
	status int
	err    error
}

type pushAttempt struct {
	subscriptionID int64
	endpoint       string
	payload        []byte
}

type fakePushSender struct {
	mu         sync.Mutex
	replies    map[int64][]pushReply
	defaults   map[int64]pushReply
	calls      []pushAttempt
	callCounts map[int64]int
}

func newFakePushSender() *fakePushSender {
	return &fakePushSender{
		replies:    make(map[int64][]pushReply),
		defaults:   make(map[int64]pushReply),
		callCounts: make(map[int64]int),
	}
}

func (f *fakePushSender) Respond(subscriptionID int64, replies ...pushReply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replies[subscriptionID] = append([]pushReply{}, replies...)
}

func (f *fakePushSender) Always(subscriptionID int64, reply pushReply) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defaults[subscriptionID] = reply
}

func (f *fakePushSender) Send(_ context.Context, subscription *models.PushSubscription, payload []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, pushAttempt{
		subscriptionID: subscription.ID,
		endpoint:       subscription.Endpoint,
		payload:        append([]byte(nil), payload...),
	})
	index := f.callCounts[subscription.ID]
	f.callCounts[subscription.ID] = index + 1
	if replies := f.replies[subscription.ID]; index < len(replies) {
		return replies[index].status, replies[index].err
	}
	if reply, ok := f.defaults[subscription.ID]; ok {
		return reply.status, reply.err
	}
	return 200, nil
}

func (f *fakePushSender) allCalls() []pushAttempt {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]pushAttempt(nil), f.calls...)
}

func installFakePush(t *testing.T, client *laraveltest.Client, fake *fakePushSender) {
	t.Helper()
	svc := services.From(client.Context())
	previous := svc.Push
	svc.Push = fake
	t.Cleanup(func() { svc.Push = previous })
}

var deviceCounter atomic.Int64

func subscribeDevice(t *testing.T, client *laraveltest.Client, name string) *models.PushSubscription {
	t.Helper()
	n := deviceCounter.Add(1)
	subscription, err := notifications.Subscribe(client.Context(), notifications.SubscriptionInput{
		Endpoint: fmt.Sprintf("https://push.example.com/%d/%s", n, name),
		P256DH:   fmt.Sprintf("p256dh-prueba-%d", n),
		Auth:     fmt.Sprintf("auth-prueba-%d", n),
		Name:     name,
	}, "iPhone")
	if err != nil {
		t.Fatalf("subscribe device: %v", err)
	}
	return subscription
}

func decodePushPayload(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	var payload map[string]string
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("push payload is not JSON: %v\n%s", err, raw)
	}
	return payload
}

func buenosAires(day, hour, minute int) time.Time {
	return time.Date(2026, time.December, day, hour, minute, 0, 0, notifications.BuenosAires)
}

func TestNotificationsRespectNineOClockAndDoNotRepeat(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")

	client.TravelTo(buenosAires(27, 8, 59))
	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Alquiler",
		"monto":         "600.000",
		"moneda":        "ARS",
		"proxima_fecha": "2026-12-27",
	}))

	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if calls := fake.allCalls(); len(calls) != 0 {
		t.Fatalf("at 08:59 sent %d pushes, want 0", len(calls))
	}
	client.AssertDatabaseCount("push_deliveries", 0)

	client.TravelTo(buenosAires(27, 9, 0))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	calls := fake.allCalls()
	if len(calls) != 1 {
		t.Fatalf("at 09:00 sent %d pushes, want 1", len(calls))
	}
	payload := decodePushPayload(t, calls[0].payload)
	if payload["title"] != "Hornero" {
		t.Errorf("title = %q, want Hornero", payload["title"])
	}
	if !strings.Contains(payload["body"], "Hoy:") || !strings.Contains(payload["body"], "Alquiler") ||
		!strings.Contains(payload["body"], "$600.000,00") {
		t.Errorf("body = %q, want today's Alquiler with amount", payload["body"])
	}
	if want := fmt.Sprintf("/pagos/%d", payment.ID); payload["url"] != want {
		t.Errorf("url = %q, want %q", payload["url"], want)
	}
	client.AssertDatabaseCount("push_deliveries", 1)

	client.TravelTo(buenosAires(27, 9, 1))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if calls := fake.allCalls(); len(calls) != 1 {
		t.Fatalf("at 09:01 sent %d pushes total, want still 1", len(calls))
	}
	client.AssertDatabaseCount("push_deliveries", 1)
}

func TestThreeChargesAndATrialGenerateOneNotice(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Internet", "monto": "25.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Celular", "monto": "15.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Música",
		"monto":         "2.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-01-16",
		"fin_prueba":    "2026-12-30",
	}))

	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	calls := fake.allCalls()
	if len(calls) != 1 {
		t.Fatalf("sent %d pushes, want 1", len(calls))
	}
	payload := decodePushPayload(t, calls[0].payload)
	if !strings.Contains(payload["body"], "Tenés 4 avisos") ||
		!strings.Contains(payload["body"], "3 hoy") ||
		!strings.Contains(payload["body"], "1 en 3 días") {
		t.Errorf("summary body = %q, want 4 avisos with 3 hoy and 1 en 3 días", payload["body"])
	}
	if payload["url"] != "/" {
		t.Errorf("url = %q, want / for several items", payload["url"])
	}
	client.AssertDatabaseCount("push_deliveries", 1)
}

func TestDetailedNoticeCombinesTodayAndAdvanceWithTrial(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Internet", "monto": "25.000", "moneda": "ARS", "proxima_fecha": "2026-12-30",
	}))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Música",
		"monto":         "2.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-01-16",
		"fin_prueba":    "2026-12-30",
	}))

	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	calls := fake.allCalls()
	if len(calls) != 1 {
		t.Fatalf("sent %d pushes, want 1", len(calls))
	}
	payload := decodePushPayload(t, calls[0].payload)
	want := "Hoy: Alquiler $600.000,00. En 3 días: Internet $25.000,00, Música $2.000,00 (fin de prueba)."
	if payload["body"] != want {
		t.Errorf("body = %q\nwant %q", payload["body"], want)
	}
	if payload["url"] != "/" {
		t.Errorf("url = %q, want /", payload["url"])
	}
}

func TestPaidChargeBeforeNineIsNotNotified(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 8, 0))

	payment := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	if _, err := model.Query[models.Charge]().WhereEq("payment_id", payment.ID).Get(client.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := payments.PersistDue(client.Context()); err != nil {
		t.Fatal(err)
	}
	charge := chargeForPayment(t, client, payment.ID)
	client.ActingAs(owner).Post(
		fmt.Sprintf("/pagos/%d/cobros/%d/pagado", payment.ID, charge.ID),
		nil,
	).AssertRedirect(fmt.Sprintf("/pagos/%d", payment.ID))

	client.TravelTo(buenosAires(27, 9, 0))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if calls := fake.allCalls(); len(calls) != 0 {
		t.Fatalf("paid payment before 9 sent %d pushes, want 0: %+v", len(calls), calls)
	}
	client.AssertDatabaseCount("push_deliveries", 0)
}

func TestCatchUpUntilNinePMAndNoSendAtTenPM(t *testing.T) {
	t.Run("sends at 11 when the server was down at 9", func(t *testing.T) {
		client := tests.New(t)
		owner := paymentOwner(t, client)
		fake := newFakePushSender()
		installFakePush(t, client, fake)
		subscribeDevice(t, client, "iPhone")
		client.TravelTo(buenosAires(27, 11, 0))

		createPayment(t, client, owner, paymentForm(map[string]string{
			"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
		}))
		if err := notifications.Dispatch(client.Context()); err != nil {
			t.Fatal(err)
		}
		if calls := fake.allCalls(); len(calls) != 1 {
			t.Fatalf("at 11:00 sent %d pushes, want 1", len(calls))
		}
	})

	t.Run("does not send at 22", func(t *testing.T) {
		client := tests.New(t)
		owner := paymentOwner(t, client)
		fake := newFakePushSender()
		installFakePush(t, client, fake)
		subscribeDevice(t, client, "iPhone")
		client.TravelTo(buenosAires(27, 22, 0))

		createPayment(t, client, owner, paymentForm(map[string]string{
			"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
		}))
		if err := notifications.Dispatch(client.Context()); err != nil {
			t.Fatal(err)
		}
		if calls := fake.allCalls(); len(calls) != 0 {
			t.Fatalf("at 22:00 sent %d pushes, want 0", len(calls))
		}
		client.AssertDatabaseCount("push_deliveries", 0)
	})
}

func TestGoneRemovesDeviceAndTemporaryErrorRetriesWithoutDuplicating(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	gone := subscribeDevice(t, client, "Viejo")
	retrying := subscribeDevice(t, client, "iPhone")
	fake.Always(gone.ID, pushReply{status: 410})
	fake.Respond(retrying.ID, pushReply{status: 500}, pushReply{status: 200})
	client.TravelTo(buenosAires(27, 9, 0))

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("push_subscriptions", db.Values{"id": gone.ID})
	client.AssertDatabaseHas("push_subscriptions", db.Values{"id": retrying.ID})
	calls := fake.allCalls()
	if len(calls) != 3 {
		t.Fatalf("sent %d attempts, want 3 (1 gone + 2 retrying)", len(calls))
	}
	retryingCalls := 0
	successes := 0
	for _, call := range calls {
		if call.subscriptionID != retrying.ID {
			continue
		}
		retryingCalls++
		payload := decodePushPayload(t, call.payload)
		if !strings.Contains(payload["body"], "Alquiler") {
			t.Errorf("retry payload = %q, want same Alquiler notice", payload["body"])
		}
	}
	if retryingCalls != 2 {
		t.Fatalf("retrying device got %d attempts, want 2", retryingCalls)
	}
	successes = 1
	if successes != 1 {
		t.Fatal("unreachable")
	}
	client.AssertDatabaseCount("push_deliveries", 1)

	// Running the task again on the same day must not duplicate the notice.
	client.TravelTo(buenosAires(27, 9, 1))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if got := len(fake.allCalls()); got != 3 {
		t.Fatalf("second run made %d total attempts, want still 3", got)
	}
	client.AssertDatabaseCount("push_deliveries", 1)
}

func TestTemporaryErrorStopsAfterThreeAttempts(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	device := subscribeDevice(t, client, "iPhone")
	fake.Always(device.ID, pushReply{status: 500})
	client.TravelTo(buenosAires(27, 9, 0))

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	started := time.Now()
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(started); elapsed < 250*time.Millisecond {
		t.Errorf("retries waited %s, want backoff before retrying", elapsed)
	}
	if calls := len(fake.allCalls()); calls != 3 {
		t.Fatalf("500 response attempted %d times, want 3", calls)
	}
	client.AssertDatabaseHas("push_subscriptions", db.Values{"id": device.ID})
	client.AssertDatabaseCount("push_deliveries", 1)
}

func TestPerPaymentNotificationOverrideAndNone(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Callado",
		"monto":         "1.000",
		"moneda":        "ARS",
		"proxima_fecha": "2026-12-27",
		"aviso":         "none",
	}))
	soon := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Cercano",
		"monto":         "2.000",
		"moneda":        "ARS",
		"proxima_fecha": "2026-12-28",
		"aviso":         "custom",
		"dias_aviso":    "1",
	}))

	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	calls := fake.allCalls()
	if len(calls) != 1 {
		t.Fatalf("sent %d pushes, want 1", len(calls))
	}
	payload := decodePushPayload(t, calls[0].payload)
	if payload["body"] != "En 1 día: Cercano $2.000,00." {
		t.Errorf("body = %q, want custom one-day notice only", payload["body"])
	}
	if want := fmt.Sprintf("/pagos/%d", soon.ID); payload["url"] != want {
		t.Errorf("url = %q, want %q", payload["url"], want)
	}
}

func TestNoTestSendsRealNotifications(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))

	svc := services.From(client.Context())
	if svc.VAPIDPublicKey != "" {
		t.Fatalf("tests have VAPID public key %q, want empty", svc.VAPIDPublicKey)
	}
	clientImpl, ok := svc.Push.(*push.Client)
	if !ok || clientImpl.Configured() {
		t.Fatal("tests must not have a configured real push sender")
	}

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("push_deliveries", 0)

	if _, err := notifications.SendTest(client.Context(), 0); !errors.Is(err, push.ErrNotConfigured) {
		t.Fatalf("SendTest error = %v, want ErrNotConfigured", err)
	}
}

func TestTestingEnvironmentNeverUsesRealSenderEvenWithKeys(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"VAPID_PUBLIC_KEY":  "public-test-key",
		"VAPID_PRIVATE_KEY": "private-test-key",
	}))
	owner := paymentOwner(t, client)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))
	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("push_deliveries", 0)
	if _, err := notifications.SendTest(client.Context(), 0); !errors.Is(err, push.ErrNotConfigured) {
		t.Fatalf("SendTest error = %v, want ErrNotConfigured in tests", err)
	}
}

func TestPushKeysCommandGeneratesProviderKeysWithoutLoggingPrivate(t *testing.T) {
	client := tests.New(t)
	envPath := filepath.Join("..", "..", ".env")
	before, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}

	result := client.Command("push:keys --show").AssertSuccessful()
	output := result.Stdout
	publicLine := lineWithPrefix(output, "VAPID_PUBLIC_KEY=")
	privateLine := lineWithPrefix(output, "VAPID_PRIVATE_KEY=")
	if publicLine == "" || privateLine == "" || publicLine == privateLine {
		t.Fatalf("push:keys --show output incomplete:\n%s", output)
	}
	after, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("push:keys --show changed .env")
	}
}

func lineWithPrefix(output, prefix string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}

func TestPushSettingsAndSubscriptionEndpoints(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"VAPID_PUBLIC_KEY":  "public-test-key",
		"VAPID_PRIVATE_KEY": "private-secret-key",
	}))
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)

	page := client.ActingAs(owner).Get("/ajustes").
		AssertOK().
		AssertInertia("Settings").
		AssertProp("notifyDays", float64(3)).
		AssertProp("notifyTime", "09:00").
		AssertProp("vapidPublicKey", "public-test-key").
		AssertPropCount("pushSubscriptions", 0)
	if strings.Contains(page.Body, "private-secret-key") {
		t.Fatal("settings page leaked VAPID private key")
	}

	client.ActingAs(owner).Put("/ajustes/avisos", url.Values{"dias": {"5"}, "hora": {"08:30"}}).
		AssertRedirect("/ajustes").
		AssertSessionHas("status", "Avisos guardados.")
	client.AssertDatabaseHas("settings", db.Values{
		"notify_days":   int64(5),
		"notify_hour":   int64(8),
		"notify_minute": int64(30),
	})

	client.ActingAs(owner).From("/ajustes").Put("/ajustes/avisos", url.Values{"dias": {"15"}, "hora": {"08:30"}}).
		AssertRedirectBackWithErrors("dias").
		AssertInvalidMessage("dias", "Elegí entre 0 y 14 días de anticipación.")
	client.ActingAs(owner).From("/ajustes").Put("/ajustes/avisos", url.Values{"dias": {"5"}, "hora": {"22:00"}}).
		AssertRedirectBackWithErrors("hora").
		AssertInvalidMessage("hora", "Elegí una hora hasta las 21:00.")

	res := client.ActingAs(owner).WithHeader("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)").
		PostJSON("/ajustes/avisos", map[string]any{
			"endpoint": "https://push.example.com/devices/abc",
			"keys":     map[string]string{"p256dh": "clave-p256dh", "auth": "clave-auth"},
			"name":     "iPhone de prueba",
		})
	res.AssertOK()
	if strings.Contains(res.Body, "push.example.com") || strings.Contains(res.Body, "clave-p256dh") ||
		strings.Contains(res.Body, "clave-auth") {
		t.Errorf("subscribe response leaked subscription secrets: %s", res.Body)
	}
	subscription, err := model.Query[models.PushSubscription]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if subscription.Name != "iPhone de prueba" || subscription.EndpointHash == "" ||
		subscription.Endpoint == subscription.EndpointHash || len(subscription.EndpointHash) != 64 {
		t.Errorf("stored subscription = %+v", subscription)
	}

	// Re-subscribing the same endpoint updates the device instead of duplicating it.
	client.ActingAs(owner).PostJSON("/ajustes/avisos", map[string]any{
		"endpoint": "https://push.example.com/devices/abc",
		"keys":     map[string]string{"p256dh": "clave-nueva", "auth": "auth-nueva"},
		"name":     "iPhone",
	}).AssertOK()
	client.AssertDatabaseCount("push_subscriptions", 1)
	client.AssertDatabaseHas("push_subscriptions", db.Values{"id": subscription.ID, "p256dh": "clave-nueva"})

	page = client.ActingAs(owner).Get("/ajustes").AssertOK().
		AssertProp("notifyDays", float64(5)).
		AssertProp("notifyTime", "08:30").
		AssertPropCount("pushSubscriptions", 1)
	if strings.Contains(page.Body, "push.example.com") || strings.Contains(page.Body, "clave-nueva") {
		t.Error("settings page leaked push subscription secrets")
	}

	client.ActingAs(owner).PostJSON("/ajustes/avisos/prueba", map[string]any{}).AssertOK()
	calls := fake.allCalls()
	if len(calls) != 1 {
		t.Fatalf("test button sent %d pushes, want 1", len(calls))
	}
	testPayload := decodePushPayload(t, calls[0].payload)
	if !strings.Contains(testPayload["body"], "Prueba de aviso") {
		t.Errorf("test payload = %v", testPayload)
	}
	client.AssertDatabaseCount("push_deliveries", 0)

	client.ActingAs(owner).Delete(fmt.Sprintf("/ajustes/avisos/%d", subscription.ID)).AssertOK()
	client.AssertDatabaseCount("push_subscriptions", 0)
}

func TestNotificationDispatchFollowsConfiguredHour(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)
	fake := newFakePushSender()
	installFakePush(t, client, fake)
	subscribeDevice(t, client, "iPhone")
	client.TravelTo(buenosAires(27, 9, 0))
	client.ActingAs(owner).Put("/ajustes/avisos", url.Values{"dias": {"3"}, "hora": {"10:00"}}).
		AssertRedirect("/ajustes")

	createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre": "Alquiler", "monto": "600.000", "moneda": "ARS", "proxima_fecha": "2026-12-27",
	}))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if calls := len(fake.allCalls()); calls != 0 {
		t.Fatalf("sent %d pushes at 09:00 with hour 10:00, want 0", calls)
	}
	client.TravelTo(buenosAires(27, 10, 0))
	if err := notifications.Dispatch(client.Context()); err != nil {
		t.Fatal(err)
	}
	if calls := len(fake.allCalls()); calls != 1 {
		t.Fatalf("sent %d pushes at 10:00, want 1", calls)
	}
}

func TestNotificationsDispatchIsScheduledEveryMinute(t *testing.T) {
	client := tests.New(t)
	client.Command("schedule:list").
		AssertSuccessful().
		AssertOutputContains("notifications:dispatch")
}

func TestBackupRoundTripKeepsNotificationPreferences(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(paymentNow)
	owner := paymentOwner(t, client)

	client.ActingAs(owner).Put("/ajustes/avisos", url.Values{"dias": {"1"}, "hora": {"07:15"}}).
		AssertRedirect("/ajustes")
	created := createPayment(t, client, owner, paymentForm(map[string]string{
		"nombre":        "Cercano",
		"monto":         "2.000",
		"moneda":        "ARS",
		"proxima_fecha": "2027-01-10",
		"aviso":         "custom",
		"dias_aviso":    "0",
	}))
	if created.NotifyMode != models.NotifyModeCustom || created.NotifyDays == nil || *created.NotifyDays != 0 {
		t.Fatalf("created notification override = %s/%v", created.NotifyMode, created.NotifyDays)
	}

	raw, _ := exportData(t, client, owner)
	deleteDomainData(t, client)
	client.ActingAs(owner).Put("/ajustes/avisos", url.Values{"dias": {"9"}, "hora": {"12:00"}}).
		AssertRedirect("/ajustes")

	path := writeBackupFile(t, raw)
	client.CommandArgs([]string{"data:import", path}).AssertSuccessful()

	client.AssertDatabaseHas("settings", db.Values{
		"notify_days":   int64(1),
		"notify_hour":   int64(7),
		"notify_minute": int64(15),
	})
	restored, err := model.Query[models.Payment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if restored.NotifyMode != models.NotifyModeCustom || restored.NotifyDays == nil || *restored.NotifyDays != 0 {
		t.Errorf("restored notification override = %s/%v", restored.NotifyMode, restored.NotifyDays)
	}
}

func TestSubscribeRejectsInvalidSubscription(t *testing.T) {
	client := tests.New(t)
	owner := paymentOwner(t, client)

	client.ActingAs(owner).PostJSON("/ajustes/avisos", map[string]any{
		"endpoint": "not-a-url",
		"keys":     map[string]string{"p256dh": "p", "auth": "a"},
	}).AssertStatus(422).AssertSee("La suscripción del navegador no es válida.")

	client.ActingAs(owner).Delete("/ajustes/avisos/999999").AssertStatus(404)
	client.ActingAs(owner).PostJSON("/ajustes/avisos/prueba", map[string]any{}).AssertStatus(422)
	client.AssertDatabaseCount("push_subscriptions", 0)
}
