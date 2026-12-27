package access

import (
	"context"
	"fmt"
	"net/url"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Owner struct {
	Account     *models.User
	Passkeys    []models.Passkey
	Credentials []webauthn.Credential
}

func (o *Owner) WebAuthnID() []byte {
	id, err := decodeBase64URL(o.Account.WebAuthnHandle)
	if err != nil {
		return nil
	}

	return id
}

func (o *Owner) WebAuthnName() string {
	return o.Account.Name
}

func (o *Owner) WebAuthnDisplayName() string {
	return o.Account.Name
}

func (o *Owner) WebAuthnCredentials() []webauthn.Credential {
	return o.Credentials
}

func LoadOwner(ctx context.Context, account *models.User) (*Owner, error) {
	passkeys, err := model.Query[models.Passkey]().
		WhereEq("user_id", account.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	owner := &Owner{Account: account, Passkeys: passkeys}
	for _, passkey := range passkeys {
		if passkey.Credential == nil {
			continue
		}
		owner.Credentials = append(owner.Credentials, passkey.Credential.Value)
	}

	return owner, nil
}

func NewWebAuthn(ctx context.Context) (*webauthn.WebAuthn, error) {
	appURL, err := url.Parse(config.From(ctx).App.URL)
	if err != nil {
		return nil, fmt.Errorf("APP_URL inválida: %w", err)
	}
	host := appURL.Hostname()
	if host == "" {
		return nil, fmt.Errorf("APP_URL no tiene host")
	}
	origin := appURL.Scheme + "://" + appURL.Host

	return webauthn.New(&webauthn.Config{
		RPDisplayName:         config.From(ctx).App.Name,
		RPID:                  host,
		RPOrigins:             []string{origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
	})
}

func BeginRegistration(w *webauthn.WebAuthn, owner *Owner) (*protocol.CredentialCreation, *webauthn.SessionData, error) {
	options := []webauthn.RegistrationOption{
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		}),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithExclusions(webauthn.Credentials(owner.Credentials).CredentialDescriptors()),
	}
	if len(w.Config.RPOrigins) > 0 {
		options = append(options, webauthn.WithRegistrationOrigin(w.Config.RPOrigins[0]))
	}

	return w.BeginRegistration(owner, options...)
}

func BeginLogin(w *webauthn.WebAuthn) (*protocol.CredentialAssertion, *webauthn.SessionData, error) {
	options := []webauthn.LoginOption{
		webauthn.WithUserVerification(protocol.VerificationRequired),
	}
	if len(w.Config.RPOrigins) > 0 {
		options = append(options, webauthn.WithLoginOrigin(w.Config.RPOrigins[0]))
	}

	return w.BeginDiscoverableLogin(options...)
}

func DiscoverOwner(ctx context.Context, rawID []byte) (*Owner, *models.Passkey, error) {
	if len(rawID) == 0 {
		return nil, nil, ErrUnknownCredential
	}
	passkey, err := model.Query[models.Passkey]().
		WhereEq("credential_id", encodeBase64URL(rawID)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil, ErrUnknownCredential
		}
		return nil, nil, err
	}
	account, err := FindOwner(ctx)
	if err != nil {
		return nil, nil, err
	}
	if account == nil || passkey.UserID != account.ID {
		return nil, nil, ErrUnknownCredential
	}
	owner, err := LoadOwner(ctx, account)
	if err != nil {
		return nil, nil, err
	}

	return owner, &passkey, nil
}
