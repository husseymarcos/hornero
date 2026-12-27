package settings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	owner := models.CurrentUser(r)
	passkeys, err := access.PasskeysFor(r, owner.ID)
	if err != nil {
		return web.Fail(err)
	}
	recoveryCode, _ := r.Session().Pull[string]("recovery_code")
	props := inertia.Props{
		"passkeys":        passkeys,
		"hasRecoveryCode": owner.RecoveryCodeHash != nil && *owner.RecoveryCodeHash != "",
	}
	if recoveryCode != "" {
		props["recoveryCode"] = recoveryCode
	}
	head.Merge(r, head.Head{Title: "Ajustes"})

	return inertia.Render("Settings", props)
}
