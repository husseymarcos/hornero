package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactHidesInviteLinksRecoveryCodesAndSecretFields(t *testing.T) {
	var buffer bytes.Buffer
	handler, err := Redact(slog.NewTextHandler(&buffer, &slog.HandlerOptions{Level: slog.LevelDebug}), nil)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(handler)

	const token = "secreto-del-enlace-123"
	const code = "ABCD-EFGH-JKLM-NPQR-STUV-WXYZ"
	const card = "4111 1111 1111 1111"
	const compactCard = "4111111111111111"
	logger.Error("GET /invitacion/"+token+" 200",
		"path", "/invitacion/"+token,
		"token", token,
		"recovery_code", code,
		slog.Group("credentials", "credential", "passkey-secret", "code", code),
		"apodo", card,
	)
	logger.Error("tarjeta " + card + " y " + compactCard)

	output := buffer.String()
	for _, secret := range []string{token, code, "passkey-secret", card, compactCard} {
		if strings.Contains(output, secret) {
			t.Errorf("log output contains secret %q:\n%s", secret, output)
		}
	}
	if !strings.Contains(output, "/invitacion/[oculto]") || !strings.Contains(output, "[oculto]") {
		t.Errorf("log output does not show redaction:\n%s", output)
	}
}
