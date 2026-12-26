package feature_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/rates"
	"app/tests"
)

var rateNow = time.Date(2026, time.December, 26, 15, 0, 0, 0, time.UTC)

func rateResponse(oficialVenta, mepVenta, criptoVenta string) string {
	return fmt.Sprintf(`[
		{"casa":"oficial","compra":1600,"venta":%s,"fechaActualizacion":"2026-12-26T14:00:00.000Z"},
		{"casa":"blue","compra":1500,"venta":1550,"fechaActualizacion":"2026-12-26T14:00:00.000Z"},
		{"casa":"bolsa","compra":1500,"venta":%s,"fechaActualizacion":"2026-12-26T14:05:00.000Z"},
		{"casa":"cripto","compra":1600,"venta":%s,"fechaActualizacion":"2026-12-26T14:10:00.000Z"}
	]`, oficialVenta, mepVenta, criptoVenta)
}

func captureLogs(t *testing.T, logs *bytes.Buffer) {
	t.Helper()
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
}

func TestRatesRefreshStoresQuotesInCents(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(rateNow)
	fake := httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.Text(rateResponse("1663.1", "1500.25", "1700"))).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertSuccessful()

	fake.AssertSentCount(1)
	client.AssertDatabaseCount("rates", 3)
	client.AssertDatabaseHas("rates", db.Values{"house": "oficial", "cents": int64(166310)})
	client.AssertDatabaseHas("rates", db.Values{"house": "bolsa", "cents": int64(150025)})
	client.AssertDatabaseHas("rates", db.Values{"house": "cripto", "cents": int64(170000)})

	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 3 {
		t.Fatalf("got %d quotes, want 3", len(quotes))
	}
	oficial := quotes[rates.Oficial]
	if oficial.Cents != 166310 {
		t.Errorf("oficial cents = %d, want 166310", oficial.Cents)
	}
	if want := time.Date(2026, time.December, 26, 14, 0, 0, 0, time.UTC); !oficial.SourceUpdatedAt.Equal(want) {
		t.Errorf("oficial source updated at = %s, want %s", oficial.SourceUpdatedAt, want)
	}
	if oficial.Stale {
		t.Error("fresh oficial quote is stale")
	}
	if quotes[rates.MEP].Cents != 150025 {
		t.Errorf("MEP cents = %d, want 150025", quotes[rates.MEP].Cents)
	}
	if quotes[rates.Cripto].Cents != 170000 {
		t.Errorf("cripto cents = %d, want 170000", quotes[rates.Cripto].Cents)
	}
}

func TestRatesRefreshRepeatsKeepHistoryOnlyOnChanges(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(rateNow)
	payload := rateResponse("1663.1", "1500.25", "1700")
	fake := httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.Text(payload)
		})).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertSuccessful()
	client.Command("rates:refresh").AssertSuccessful()
	client.AssertDatabaseCount("rates", 3)

	payload = `[
		{"casa":"oficial","venta":1663.1,"fechaActualizacion":"2026-12-26T14:00:00.000Z"},
		{"casa":"bolsa","venta":1500.25,"fechaActualizacion":"2026-12-26T14:15:00.000Z"},
		{"casa":"cripto","venta":1700,"fechaActualizacion":"2026-12-26T14:10:00.000Z"}
	]`
	client.Command("rates:refresh").AssertSuccessful()
	client.AssertDatabaseCount("rates", 4)

	payload = `[
		{"casa":"oficial","venta":1663.1,"fechaActualizacion":"2026-12-26T14:00:00.000Z"},
		{"casa":"bolsa","venta":1500.5,"fechaActualizacion":"2026-12-26T14:15:00.000Z"},
		{"casa":"cripto","venta":1700,"fechaActualizacion":"2026-12-26T14:10:00.000Z"}
	]`
	client.Command("rates:refresh").AssertSuccessful()
	client.AssertDatabaseCount("rates", 5)

	client.Command("rates:refresh").AssertSuccessful()
	client.AssertDatabaseCount("rates", 5)
	fake.AssertSentCount(5)
}

func TestRatesRefreshServerErrorKeepsPreviousQuotes(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(rateNow)
	var calls atomic.Int32
	fake := httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			if calls.Add(1) == 1 {
				return httpclienttest.Text(rateResponse("1663.1", "1500.25", "1700"))
			}

			return httpclienttest.Status(http.StatusInternalServerError)
		})).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertSuccessful()
	client.Command("rates:refresh").AssertFailed().AssertErrorOutputContains("DolarApi")

	fake.AssertSentCount(4)
	client.AssertDatabaseCount("rates", 3)
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	oficial := quotes[rates.Oficial]
	if oficial.Cents != 166310 {
		t.Errorf("oficial cents = %d, want previous 166310", oficial.Cents)
	}
	if want := time.Date(2026, time.December, 26, 14, 0, 0, 0, time.UTC); !oficial.SourceUpdatedAt.Equal(want) {
		t.Errorf("oficial date = %s, want previous %s", oficial.SourceUpdatedAt, want)
	}
}

func TestRatesRefreshBrokenJSONKeepsPreviousQuotes(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(rateNow)
	sourceTime := time.Date(2026, time.December, 26, 14, 0, 0, 0, time.UTC)
	previous := models.Rate{House: string(rates.Oficial), Cents: 166310, SourceUpdatedAt: sourceTime}
	if err := model.Create(client.Context(), &previous); err != nil {
		t.Fatal(err)
	}
	fake := httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.Text(`{"roto": [`)).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertFailed().AssertErrorOutputContains("DolarApi")

	fake.AssertSentCount(1)
	client.AssertDatabaseCount("rates", 1)
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	oficial := quotes[rates.Oficial]
	if oficial.Cents != 166310 || !oficial.SourceUpdatedAt.Equal(sourceTime) {
		t.Errorf("previous quote changed: %+v", oficial)
	}
}

type timeoutTransport struct {
	attempts atomic.Int32
}

func (t *timeoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.attempts.Add(1)
	<-req.Context().Done()

	return nil, context.Cause(req.Context())
}

func TestRatesRefreshTimeoutKeepsPreviousQuotes(t *testing.T) {
	transport := &timeoutTransport{}
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.HTTP = func(c *httpclient.Client) *httpclient.Client {
			return c.Timeout(50 * time.Millisecond).
				TotalTimeout(50 * time.Millisecond).
				Transport(transport)
		}
	}))
	client.TravelTo(rateNow)
	sourceTime := time.Date(2026, time.December, 26, 14, 0, 0, 0, time.UTC)
	previous := models.Rate{House: string(rates.Oficial), Cents: 166310, SourceUpdatedAt: sourceTime}
	if err := model.Create(client.Context(), &previous); err != nil {
		t.Fatal(err)
	}

	started := time.Now()
	client.Command("rates:refresh").AssertFailed().AssertErrorOutputContains("DolarApi")
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("refresh took %s, want the configured timeout", elapsed)
	}
	if got := transport.attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1 cut by the total timeout", got)
	}
	client.AssertDatabaseCount("rates", 1)
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	oficial := quotes[rates.Oficial]
	if oficial.Cents != 166310 || !oficial.SourceUpdatedAt.Equal(sourceTime) {
		t.Errorf("previous quote changed: %+v", oficial)
	}
}

func TestRatesRefreshSkipsInvalidHousesAndLogsWarnings(t *testing.T) {
	var logs bytes.Buffer
	captureLogs(t, &logs)
	client := tests.New(t)
	client.TravelTo(rateNow)
	httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.Text(rateResponse("0", "-10.5", "1700.5"))).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertSuccessful()

	client.AssertDatabaseCount("rates", 1)
	client.AssertDatabaseHas("rates", db.Values{"house": "cripto", "cents": int64(170050)})
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 1 || quotes[rates.Cripto].Cents != 170050 {
		t.Errorf("quotes = %+v, want only cripto 170050", quotes)
	}
	log := logs.String()
	for _, want := range []string{"cotización inválida", "oficial", "bolsa"} {
		if !bytes.Contains(logs.Bytes(), []byte(want)) {
			t.Errorf("log = %q, want it to contain %q", log, want)
		}
	}
}

func TestRatesRefreshSavesPresentHousesWhenOneIsMissing(t *testing.T) {
	var logs bytes.Buffer
	captureLogs(t, &logs)
	client := tests.New(t)
	client.TravelTo(rateNow)
	httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.Text(`[
			{"casa":"oficial","venta":1663.1,"fechaActualizacion":"2026-12-26T14:00:00.000Z"},
			{"casa":"bolsa","venta":1500.25,"fechaActualizacion":"2026-12-26T14:05:00.000Z"}
		]`)).
		PreventStrayRequests()

	client.Command("rates:refresh").AssertSuccessful()

	client.AssertDatabaseCount("rates", 2)
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := quotes[rates.Cripto]; ok {
		t.Error("missing cripto quote should not be stored")
	}
	if quotes[rates.Oficial].Cents != 166310 || quotes[rates.MEP].Cents != 150025 {
		t.Errorf("quotes = %+v, want oficial and bolsa", quotes)
	}
	if !bytes.Contains(logs.Bytes(), []byte("casa ausente")) || !bytes.Contains(logs.Bytes(), []byte("cripto")) {
		t.Errorf("log = %q, want an absent house warning for cripto", logs.String())
	}
}

func TestRatesLatestMarksQuotesStaleAfter72Hours(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(rateNow)
	fake := httpclienttest.New(client).
		Respond("dolarapi.com/v1/dolares", httpclienttest.Text(rateResponse("1663.1", "1500.25", "1700"))).
		PreventStrayRequests()
	client.Command("rates:refresh").AssertSuccessful()

	client.Travel(71 * time.Hour)
	quotes, err := rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if quotes[rates.Oficial].Stale {
		t.Error("quote exactly 72 hours old should not be stale")
	}

	client.Travel(time.Second)
	quotes, err = rates.Latest(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !quotes[rates.Oficial].Stale {
		t.Error("quote older than 72 hours should be stale")
	}
	fake.AssertSentCount(1)
}

func TestRatesRefreshIsScheduledHourly(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("rates:refresh")
}
