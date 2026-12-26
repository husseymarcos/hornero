package rates

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

type House string

const (
	Oficial House = "oficial"
	MEP     House = "bolsa"
	Cripto  House = "cripto"
)

var Houses = []House{Oficial, MEP, Cripto}

const (
	Endpoint   = "https://dolarapi.com/v1/dolares"
	StaleAfter = 72 * time.Hour
)

type Quote struct {
	House           House     `json:"house"`
	Cents           int64     `json:"cents"`
	SourceUpdatedAt time.Time `json:"source_updated_at"`
	Stale           bool      `json:"stale"`
}

type dolarResponse struct {
	Casa      string         `json:"casa"`
	Venta     jsontext.Value `json:"venta"`
	UpdatedAt string         `json:"fechaActualizacion"`
}

func Refresh(ctx context.Context) error {
	body, err := fetch(ctx)
	if err != nil {
		return err
	}

	var payload []dolarResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("decodificar respuesta de DolarApi: %w", err)
	}

	present := make(map[House]bool, len(Houses))
	quotes := make(map[House]Quote, len(Houses))
	for _, entry := range payload {
		house := House(entry.Casa)
		if !isKnownHouse(house) {
			continue
		}
		present[house] = true

		quote, err := quoteFrom(house, entry)
		if err != nil {
			slog.WarnContext(ctx, "cotización inválida, se omite", "house", entry.Casa, "error", err)
			continue
		}
		if _, duplicate := quotes[house]; duplicate {
			slog.WarnContext(ctx, "cotización duplicada, se usa la última", "house", entry.Casa)
		}
		quotes[house] = quote
	}

	for _, house := range Houses {
		if !present[house] {
			slog.WarnContext(ctx, "casa ausente en la respuesta", "house", string(house))
		}
	}
	if len(quotes) == 0 {
		return errors.New("DolarApi no devolvió ninguna cotización válida")
	}

	return store(ctx, quotes)
}

func Latest(ctx context.Context) (map[House]Quote, error) {
	now := date.Now(ctx)
	quotes := make(map[House]Quote, len(Houses))
	for _, house := range Houses {
		rate, err := latestForHouse(ctx, house)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("leer cotización de %s: %w", house, err)
		}
		quotes[house] = Quote{
			House:           house,
			Cents:           rate.Cents,
			SourceUpdatedAt: rate.SourceUpdatedAt,
			Stale:           now.Sub(rate.SourceUpdatedAt) > StaleAfter,
		}
	}

	return quotes, nil
}

func fetch(ctx context.Context) ([]byte, error) {
	res, err := httpclient.Retry(3, 500*time.Millisecond).
		AcceptJSON().
		Get(ctx, Endpoint)
	if err != nil {
		return nil, fmt.Errorf("consultar DolarApi: %w", err)
	}

	return res.Body, nil
}

func quoteFrom(house House, entry dolarResponse) (Quote, error) {
	cents, err := parseCents(string(entry.Venta))
	if err != nil {
		return Quote{}, err
	}
	if cents <= 0 {
		return Quote{}, fmt.Errorf("la venta debe ser positiva: %d centavos", cents)
	}

	updatedAt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(entry.UpdatedAt))
	if err != nil {
		return Quote{}, fmt.Errorf("fechaActualizacion inválida: %w", err)
	}

	return Quote{
		House:           house,
		Cents:           cents,
		SourceUpdatedAt: updatedAt.UTC(),
	}, nil
}

func store(ctx context.Context, quotes map[House]Quote) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, house := range Houses {
			quote, ok := quotes[house]
			if !ok {
				continue
			}

			latest, err := latestForHouse(ctx, house)
			if err != nil && !db.IsNotFound(err) {
				return fmt.Errorf("leer última cotización de %s: %w", house, err)
			}
			if err == nil && latest.Cents == quote.Cents && latest.SourceUpdatedAt.Equal(quote.SourceUpdatedAt) {
				continue
			}

			rate := models.Rate{
				House:           string(house),
				Cents:           quote.Cents,
				SourceUpdatedAt: quote.SourceUpdatedAt,
			}
			if err := model.Create(ctx, &rate); err != nil {
				return fmt.Errorf("guardar cotización de %s: %w", house, err)
			}
		}

		return nil
	})
}

func latestForHouse(ctx context.Context, house House) (models.Rate, error) {
	return model.Query[models.Rate]().
		WhereEq("house", string(house)).
		OrderByDesc("source_updated_at").
		OrderByDesc("id").
		First(ctx)
}

func isKnownHouse(house House) bool {
	for _, known := range Houses {
		if house == known {
			return true
		}
	}

	return false
}
