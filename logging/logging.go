package logging

import (
	"context"
	"log/slog"
	"regexp"
	"strings"

	"go.laravel.com/config"
)

var (
	invitePath      = regexp.MustCompile(`(?i)(/invitacion/)[A-Za-z0-9_-]+`)
	recoveryCodeFmt = regexp.MustCompile(`\b[A-Z2-7]{4}(?:-[A-Z2-7]{4}){5}\b`)
	cardNumberFmt   = regexp.MustCompile(`[0-9](?:[ -]?[0-9]){11,}`)
)

func Redact(next slog.Handler, _ *config.Env) (slog.Handler, error) {
	return &redactor{next: next}, nil
}

type redactor struct {
	next slog.Handler
}

func (h *redactor) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *redactor) Handle(ctx context.Context, record slog.Record) error {
	clean := slog.NewRecord(record.Time, record.Level, redactValue(record.Message), record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		clean.AddAttrs(h.cleanAttr(attr))
		return true
	})

	return h.next.Handle(ctx, clean)
}

func (h *redactor) WithAttrs(attrs []slog.Attr) slog.Handler {
	cleaned := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		cleaned[i] = h.cleanAttr(attr)
	}

	return &redactor{next: h.next.WithAttrs(cleaned)}
}

func (h *redactor) WithGroup(name string) slog.Handler {
	return &redactor{next: h.next.WithGroup(name)}
}

func (h *redactor) cleanAttr(attr slog.Attr) slog.Attr {
	attr.Value = attr.Value.Resolve()
	key := strings.ToLower(attr.Key)
	if isSecretKey(key) {
		return slog.String(attr.Key, "[oculto]")
	}
	switch attr.Value.Kind() {
	case slog.KindString:
		return slog.String(attr.Key, redactValue(attr.Value.String()))
	case slog.KindGroup:
		group := attr.Value.Group()
		cleaned := make([]slog.Attr, len(group))
		for i, item := range group {
			cleaned[i] = h.cleanAttr(item)
		}
		return slog.Attr{Key: attr.Key, Value: slog.GroupValue(cleaned...)}
	default:
		return attr
	}
}

func isSecretKey(key string) bool {
	for _, part := range []string{"token", "code", "secret", "credential", "password", "cookie", "authorization"} {
		if strings.Contains(key, part) {
			return true
		}
	}

	return false
}

func redactValue(value string) string {
	value = invitePath.ReplaceAllString(value, "${1}[oculto]")
	value = recoveryCodeFmt.ReplaceAllString(value, "[oculto]")

	return cardNumberFmt.ReplaceAllString(value, "[oculto]")
}
