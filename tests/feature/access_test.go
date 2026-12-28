package feature_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func ownerInvite(t *testing.T, client *laraveltest.Client) (string, string) {
	t.Helper()
	result := client.Command("owner:invite").AssertSuccessful()
	link := strings.TrimSpace(result.Stdout)
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatalf("invite link %q: %v", link, err)
	}
	token := strings.TrimPrefix(parsed.Path, "/invitacion/")
	if token == "" || token == parsed.Path {
		t.Fatalf("invite link %q has no token path", link)
	}

	return link, token
}

func addDummyPasskey(t *testing.T, client *laraveltest.Client, ownerID int64, name, id string) *models.Passkey {
	t.Helper()
	passkey, err := access.AddPasskey(client.Context(), ownerID, name, &webauthn.Credential{ID: []byte(id)})
	if err != nil {
		t.Fatalf("add passkey: %v", err)
	}

	return passkey
}

func TestOwnerInviteCreatesOneOwnerVoidsOldLinksAndKeepsPasskeys(t *testing.T) {
	client := tests.New(t)

	link1, token1 := ownerInvite(t, client)
	owner, err := access.FindOwner(client.Context())
	if err != nil || owner == nil {
		t.Fatalf("owner after invite: %v, %v", owner, err)
	}
	if owner.Name == "" || owner.RecoveryCodeHash != nil {
		t.Errorf("new owner = %+v, want a name and no recovery code yet", owner)
	}
	if strings.Contains(link1, "?") {
		t.Errorf("invite link %q should not put the token in a query", link1)
	}

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("owner_invites", 1)
	invite, err := model.Query[models.OwnerInvite]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if invite.TokenHash == token1 || len(invite.TokenHash) != 64 {
		t.Errorf("stored token hash %q should be a SHA-256 hash, not the raw token", invite.TokenHash)
	}
	client.Get("/invitacion/" + token1).AssertOK().AssertInertia("Invitation")

	addDummyPasskey(t, client, owner.ID, "iPhone", "cred-1")

	link2, token2 := ownerInvite(t, client)
	if token1 == token2 {
		t.Fatal("second invite printed the same token")
	}
	if link2 == link1 {
		t.Fatal("second invite printed the same link")
	}
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("passkeys", 1)
	client.AssertDatabaseCount("owner_invites", 1)

	client.Get("/invitacion/" + token1).AssertStatus(404)
	client.PostJSON("/invitacion/"+token1+"/opciones", map[string]any{}).AssertStatus(404)
	client.Get("/invitacion/" + token2).AssertOK()

	again, err := access.FindOwner(client.Context())
	if err != nil || again == nil || again.ID != owner.ID {
		t.Fatalf("owner after second invite = %+v, want same owner %d", again, owner.ID)
	}
	if again.RecoveryCodeHash != nil {
		t.Error("running owner:invite again should not touch the recovery code")
	}
}

func TestInvitationExpiresAfterFifteenMinutes(t *testing.T) {
	client := tests.New(t)
	_, token := ownerInvite(t, client)

	client.Travel(14 * time.Minute)
	client.Get("/invitacion/" + token).AssertOK()

	client.Travel(61 * time.Second)
	client.Get("/invitacion/" + token).AssertStatus(404)
	client.PostJSON("/invitacion/"+token+"/opciones", map[string]any{}).AssertStatus(404)
	client.PostJSON("/invitacion/"+token, map[string]any{"token": "x", "credential": map[string]any{}}).AssertStatus(404)
}

func TestInvitationWorksOnlyOnce(t *testing.T) {
	client := tests.New(t)
	_, token := ownerInvite(t, client)
	invite, err := access.FindValidInvite(client.Context(), token)
	if err != nil {
		t.Fatal(err)
	}
	if err := access.UseInvite(client.Context(), invite); err != nil {
		t.Fatal(err)
	}

	client.Get("/invitacion/" + token).AssertStatus(404)
	client.PostJSON("/invitacion/"+token+"/opciones", map[string]any{}).AssertStatus(404)
	if _, err := access.FindValidInvite(client.Context(), token); !errors.Is(err, access.ErrInvalidInvite) {
		t.Fatalf("used invite error = %v, want ErrInvalidInvite", err)
	}
}

func TestChallengesExpireAndCannotBeUsedTwice(t *testing.T) {
	client := tests.New(t)
	sessionData := webauthn.SessionData{Challenge: "abcdefghijklmnopqrstuvwxyz123456"}

	token, err := access.StartChallenge(client.Context(), access.PurposeLogin, nil, nil, sessionData)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := access.ConsumeChallenge(client.Context(), access.PurposeLogin, token); err != nil {
		t.Fatalf("first consume: %v", err)
	}
	if _, _, err := access.ConsumeChallenge(client.Context(), access.PurposeLogin, token); !errors.Is(err, access.ErrInvalidChallenge) {
		t.Fatalf("second consume error = %v, want ErrInvalidChallenge", err)
	}

	expired, err := access.StartChallenge(client.Context(), access.PurposeLogin, nil, nil, sessionData)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(access.ChallengeLifetime + time.Second)
	if _, _, err := access.ConsumeChallenge(client.Context(), access.PurposeLogin, expired); !errors.Is(err, access.ErrInvalidChallenge) {
		t.Fatalf("expired consume error = %v, want ErrInvalidChallenge", err)
	}
}

func TestRecoveryCodeIsStoredHashedRotatesAndShowsOnce(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	code, err := access.InitializeRecoveryCode(client.Context(), owner.ID)
	if err != nil || code == "" {
		t.Fatalf("initialize recovery code = %q, %v", code, err)
	}
	loaded, err := access.FindOwner(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.RecoveryCodeHash == nil || *loaded.RecoveryCodeHash == code || len(*loaded.RecoveryCodeHash) != 64 {
		t.Fatalf("stored recovery hash = %v, want a SHA-256 hash", loaded.RecoveryCodeHash)
	}
	oldHash := *loaded.RecoveryCodeHash

	client.From("/recuperar").Post("/recuperar", url.Values{"code": {"AAAA-AAAA-AAAA-AAAA-AAAA-AA"}}).
		AssertRedirectBackWithErrors("code").
		AssertInvalidMessage("code", "El código no es válido.")

	page := client.From("/recuperar").Post("/recuperar", url.Values{"code": {code}}).
		AssertRedirect("/recuperar/passkey").
		AssertOK().
		AssertInertia("RecoveryPasskey")
	newCode := page.Prop[string]("recoveryCode")
	if newCode == "" || newCode == code {
		t.Fatalf("new recovery code = %q, want a different code", newCode)
	}

	updated, err := access.FindOwner(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if updated.RecoveryCodeHash == nil || *updated.RecoveryCodeHash == oldHash || *updated.RecoveryCodeHash == newCode || *updated.RecoveryCodeHash != strings.TrimSpace(*updated.RecoveryCodeHash) {
		t.Fatalf("updated recovery hash = %v, want new hash not plaintext", updated.RecoveryCodeHash)
	}
	if len(*updated.RecoveryCodeHash) != 64 {
		t.Fatalf("updated recovery hash length = %d, want 64", len(*updated.RecoveryCodeHash))
	}

	client.Get("/recuperar/passkey").AssertOK().AssertProp("recoveryCode", "")
	client.From("/recuperar").Post("/recuperar", url.Values{"code": {code}}).
		AssertRedirectBackWithErrors("code").
		AssertInvalidMessage("code", "El código no es válido.")
}

func TestRecoveryWithoutOwnerGivesTheSameMessage(t *testing.T) {
	client := tests.New(t)
	client.From("/recuperar").Post("/recuperar", url.Values{"code": {"AAAA-AAAA-AAAA-AAAA-AAAA-AA"}}).
		AssertRedirectBackWithErrors("code").
		AssertInvalidMessage("code", "El código no es válido.")
}

func TestRecoveryLimitsAttemptsPerIP(t *testing.T) {
	client := tests.New(t)
	ip := client.WithIP("203.0.113.77")
	for range 5 {
		ip.From("/recuperar").Post("/recuperar", url.Values{"code": {"AAAA-AAAA-AAAA-AAAA-AAAA-AA"}}).
			AssertRedirectBackWithErrors("code")
	}
	ip.From("/recuperar").Post("/recuperar", url.Values{"code": {"AAAA-AAAA-AAAA-AAAA-AAAA-AA"}}).
		AssertTooManyRequests()
	client.WithIP("203.0.113.78").From("/recuperar").
		Post("/recuperar", url.Values{"code": {"AAAA-AAAA-AAAA-AAAA-AAAA-AA"}}).
		AssertRedirectBackWithErrors("code")
}

type loginOptions struct {
	Token   string `json:"token"`
	Options struct {
		PublicKey protocol.PublicKeyCredentialRequestOptions `json:"publicKey"`
	} `json:"options"`
}

func TestLoginOptionsDoNotRevealTheOwnerAndFailuresAreGeneric(t *testing.T) {
	client := tests.New(t)
	anonymous := client.PostJSON("/entrar/opciones", map[string]any{}).AssertOK()
	options := anonymous.JSON[loginOptions]()
	if options.Token == "" {
		t.Fatal("login options returned no challenge token")
	}
	if options.Options.PublicKey.UserVerification != protocol.VerificationRequired {
		t.Errorf("userVerification = %q, want required", options.Options.PublicKey.UserVerification)
	}
	if len(options.Options.PublicKey.AllowedCredentials) != 0 {
		t.Errorf("discoverable login returned allowCredentials: %v", options.Options.PublicKey.AllowedCredentials)
	}
	if options.Options.PublicKey.RelyingPartyID != "localhost" {
		t.Errorf("rpId = %q, want localhost from APP_URL", options.Options.PublicKey.RelyingPartyID)
	}

	chooser := client.WithIP("203.0.113.10")
	for range 5 {
		response := chooser.PostJSON("/entrar/verificar", map[string]any{
			"token":      "invalid",
			"credential": map[string]any{},
		}).AssertStatus(422)
		if !strings.Contains(response.Body, "No se pudo entrar. Probá de nuevo.") {
			t.Errorf("failure body = %s, want generic login failure", response.Body)
		}
	}
	chooser.PostJSON("/entrar/verificar", map[string]any{"token": "invalid", "credential": map[string]any{}}).
		AssertTooManyRequests()
	client.WithIP("203.0.113.11").PostJSON("/entrar/verificar", map[string]any{
		"token":      "invalid",
		"credential": map[string]any{},
	}).AssertStatus(422)

	// An existing owner produces the same failure message.
	client2 := tests.New(t)
	client2.Command("owner:invite").AssertSuccessful()
	response := client2.WithIP("203.0.113.12").PostJSON("/entrar/verificar", map[string]any{
		"token":      "invalid",
		"credential": map[string]any{},
	}).AssertStatus(422)
	if !strings.Contains(response.Body, "No se pudo entrar. Probá de nuevo.") {
		t.Errorf("failure body with owner = %s, want generic login failure", response.Body)
	}
}

func TestLastPasskeyCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	first := addDummyPasskey(t, client, owner.ID, "iPhone", "cred-1")

	client.ActingAs(&owner).Delete("/ajustes/passkeys/" + intString(first.ID)).
		AssertStatus(422).
		AssertSee("No podés borrar la última passkey.")
	client.AssertDatabaseCount("passkeys", 1)

	second := addDummyPasskey(t, client, owner.ID, "Computadora", "cred-2")
	client.ActingAs(&owner).Delete("/ajustes/passkeys/" + intString(first.ID)).AssertOK()
	client.AssertDatabaseCount("passkeys", 1)
	client.AssertDatabaseMissing("passkeys", db.Values{"id": first.ID})

	client.ActingAs(&owner).Delete("/ajustes/passkeys/" + intString(second.ID)).
		AssertStatus(422).
		AssertSee("No podés borrar la última passkey.")
	client.AssertDatabaseCount("passkeys", 1)
	client.Get("/ajustes").AssertOK()
}

func TestSettingsShowsPasskeysAndRotatesRecoveryCodeOnce(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	addDummyPasskey(t, client, owner.ID, "iPhone", "cred-1")
	oldCode, err := access.RotateRecoveryCode(client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := access.FindOwner(client.Context())
	if err != nil || loaded == nil {
		t.Fatalf("reload owner: %v, %v", loaded, err)
	}
	owner = *loaded

	client.ActingAs(&owner).Get("/ajustes").
		AssertOK().
		AssertProp("hasRecoveryCode", true).
		AssertPropMissing("recoveryCode").
		AssertPropCount("passkeys", 1)

	page := client.ActingAs(&owner).Post("/ajustes/recuperacion", nil).
		AssertRedirect("/ajustes").
		AssertOK().
		AssertInertia("Settings")
	newCode := page.Prop[string]("recoveryCode")
	if newCode == "" || newCode == oldCode {
		t.Fatalf("new recovery code = %q, want different from %q", newCode, oldCode)
	}
	client.ActingAs(&owner).Get("/ajustes").AssertPropMissing("recoveryCode")

	client.From("/recuperar").Post("/recuperar", url.Values{"code": {oldCode}}).
		AssertRedirectBackWithErrors("code").
		AssertInvalidMessage("code", "El código no es válido.")
}

func TestWebAuthnUsesAppURLAndRequiresUserVerification(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://hornero.example",
	}))
	w, err := access.NewWebAuthn(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if w.Config.RPID != "hornero.example" {
		t.Errorf("RPID = %q, want hornero.example", w.Config.RPID)
	}
	if len(w.Config.RPOrigins) != 1 || w.Config.RPOrigins[0] != "https://hornero.example" {
		t.Errorf("RPOrigins = %v, want https://hornero.example", w.Config.RPOrigins)
	}

	assertion, loginSession, err := access.BeginLogin(w)
	if err != nil {
		t.Fatal(err)
	}
	if assertion.Response.RelyingPartyID != "hornero.example" {
		t.Errorf("login rpId = %q", assertion.Response.RelyingPartyID)
	}
	if assertion.Response.UserVerification != protocol.VerificationRequired {
		t.Errorf("login userVerification = %q, want required", assertion.Response.UserVerification)
	}
	if loginSession.Origin != "https://hornero.example" {
		t.Errorf("login origin = %q", loginSession.Origin)
	}

	account, err := access.EnsureOwner(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	owner, err := access.LoadOwner(client.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	creation, registrationSession, err := access.BeginRegistration(w, owner)
	if err != nil {
		t.Fatal(err)
	}
	if creation.Response.RelyingParty.ID != "hornero.example" {
		t.Errorf("registration rpId = %q", creation.Response.RelyingParty.ID)
	}
	if creation.Response.AuthenticatorSelection.UserVerification != protocol.VerificationRequired {
		t.Errorf("registration userVerification = %q, want required", creation.Response.AuthenticatorSelection.UserVerification)
	}
	if creation.Response.AuthenticatorSelection.ResidentKey != protocol.ResidentKeyRequirementRequired {
		t.Errorf("registration residentKey = %q, want required", creation.Response.AuthenticatorSelection.ResidentKey)
	}
	if creation.Response.Attestation != protocol.PreferNoAttestation {
		t.Errorf("registration attestation = %q, want none", creation.Response.Attestation)
	}
	if registrationSession.Origin != "https://hornero.example" {
		t.Errorf("registration origin = %q", registrationSession.Origin)
	}
}

func TestProductionSessionCookieIsSecureHttpOnlyAndLax(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))
	response := client.Get("/entrar").AssertOK()
	cfg := config.From(response.Request)
	if cfg.Session.Lifetime != access.SessionLifetime {
		t.Errorf("session lifetime = %s, want %s", cfg.Session.Lifetime, access.SessionLifetime)
	}
	cookie := response.Cookie(cfg.Session.Cookie)
	if cookie == nil {
		t.Fatal("login page set no session cookie")
	}
	if !cookie.Secure {
		t.Error("production session cookie should be Secure")
	}
	if !cookie.HttpOnly {
		t.Error("session cookie should be HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie SameSite = %v, want Lax", cookie.SameSite)
	}
	if want := int(access.SessionLifetime / time.Second); cookie.MaxAge != want {
		t.Errorf("session cookie MaxAge = %d, want %d", cookie.MaxAge, want)
	}
}

func TestAllRoutesArePrivateExceptThePublicAccessRoutes(t *testing.T) {
	client := tests.New(t)
	result := client.Command("route:list --json").AssertSuccessful()
	var rows []struct {
		URI        string   `json:"uri"`
		Methods    []string `json:"methods"`
		Middleware []string `json:"middleware"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &rows); err != nil {
		t.Fatalf("route:list --json: %v\n%s", err, result.Stdout)
	}
	allowed := map[string]bool{
		"/up":                          true,
		"/design-system":               true,
		"/landing":                     true,
		"/manifest.webmanifest":        true,
		"/sw.js":                       true,
		"/entrar":                      true,
		"/entrar/opciones":             true,
		"/entrar/verificar":            true,
		"/invitacion/{token}":          true,
		"/invitacion/{token}/opciones": true,
		"/recuperar":                   true,
		"/recuperar/passkey":           true,
		"/recuperar/passkey/opciones":  true,
	}
	seen := map[string]bool{}
	for _, row := range rows {
		hasAuth := false
		for _, middleware := range row.Middleware {
			if strings.Contains(middleware, "auth.Authenticate") {
				hasAuth = true
			}
		}
		isPublic := !hasAuth
		if isPublic {
			if !allowed[row.URI] {
				t.Errorf("route %v %s is public, want private", row.Methods, row.URI)
			} else {
				seen[row.URI] = true
			}
			continue
		}
		if allowed[row.URI] {
			t.Errorf("route %v %s is private, want public", row.Methods, row.URI)
		}
	}
	for uri := range allowed {
		if !seen[uri] {
			t.Errorf("public route %s is missing from route:list", uri)
		}
	}

	// Public assets and health stay reachable, while private routes redirect.
	client.Get("/up").AssertOK()
	client.Get("/favicon.svg").AssertOK()
	client.Get("/manifest.webmanifest").AssertOK()
	client.Get("/sw.js").AssertOK()
	client.Get("/").AssertRedirect("/entrar")
	client.WithHeader("Accept", "application/json").Get("/").AssertUnauthorized()
}

func TestAccessLogsNeverContainInviteTokens(t *testing.T) {
	var logs bytes.Buffer
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Logger = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}))
	_, token := ownerInvite(t, client)
	logs.Reset()

	client.Get("/invitacion/" + token).AssertOK()
	client.PostJSON("/invitacion/"+token+"/opciones", map[string]any{}).AssertOK()

	output := logs.String()
	if strings.Contains(output, token) {
		t.Errorf("logs contain the invite token:\n%s", output)
	}
	if !strings.Contains(output, "/invitacion/[oculto]") {
		t.Errorf("logs do not show the redacted invite path:\n%s", output)
	}
}

func intString(value int64) string {
	return strconv.FormatInt(value, 10)
}
