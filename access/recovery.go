package access

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
)

const (
	recoveryUserKey    = "recovery.user_id"
	recoveryExpiresKey = "recovery.expires_at"
	recoveryCodeKey    = "recovery.code_once"
)

func AuthorizeRecovery(r *web.Request, userID int64) {
	r.Session().Put(recoveryUserKey, userID)
	r.Session().Put(recoveryExpiresKey, date.Now(r).Add(RecoveryAuthLifetime))
}

func RecoveryOwner(r *web.Request) (*models.User, bool, error) {
	userID, ok := r.Session().Value[int64](recoveryUserKey)
	expires, okExpiry := r.Session().Value[time.Time](recoveryExpiresKey)
	if !ok || !okExpiry || !date.Now(r).Before(expires) {
		ClearRecovery(r)
		return nil, false, nil
	}
	owner, err := FindOwner(r)
	if err != nil || owner == nil || owner.ID != userID {
		return nil, false, err
	}

	return owner, true, nil
}

func ClearRecovery(r *web.Request) {
	r.Session().Forget(recoveryUserKey, recoveryExpiresKey)
}

func RememberRecoveryCode(r *web.Request, code string) {
	r.Session().Put(recoveryCodeKey, code)
}

func PullRecoveryCode(r *web.Request) string {
	code, _ := r.Session().Pull[string](recoveryCodeKey)
	return code
}

func ClearRecoveryCode(r *web.Request) {
	r.Session().Forget(recoveryCodeKey)
}
