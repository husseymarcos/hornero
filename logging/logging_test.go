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
	logger.Error("GET /invitacion/"+token+" 200",
		"path", "/invitacion/"+token,
		"token", token,
		"recovery_code", code,
		slog.Group("credentials", "credential", "passkey-secret", "code", code),
	)

	output := buffer.String()
	for _, secret := range []string{token, code, "passkey-secret"} {
		if strings.Contains(output, secret) {
			t.Errorf("log output contains secret %q:\n%s", secret, output)
		}
	}
	if !strings.Contains(output, "/invitacion/[oculto]") || !strings.Contains(output, "[oculto]") {
		t.Errorf("log output does not show redaction:\n%s", output)
	}
}
