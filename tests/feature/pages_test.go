package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheHomePageRendersWithBrandIcons(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).Get("/").
		AssertOK().
		AssertSee(`<html lang="es-AR">`).
		AssertSee(`viewport-fit=cover`).
		AssertInertia("Home").
		AssertProp("name", "Hornero").
		AssertTitle("Hornero").
		AssertMeta("theme-color", "#FEE504").
		AssertLink("icon", "/favicon.svg").
		AssertLink("apple-touch-icon", "/apple-touch-icon.png")
}

func TestTheAddPageRenders(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).Get("/agregar").
		AssertOK().
		AssertInertia("Add").
		AssertTitle("Agregar · Hornero")
}

func TestTheSettingsPageRenders(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).Get("/ajustes").
		AssertOK().
		AssertInertia("Settings").
		AssertTitle("Ajustes · Hornero").
		AssertProp("passkeys", []any{}).
		AssertProp("hasRecoveryCode", false)
}

func TestTheLoginPageIsPublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/entrar").
		AssertOK().
		AssertInertia("Login").
		AssertTitle("Entrar · Hornero")
}

func TestPrivatePagesRedirectGuestsToLogin(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/agregar", "/ajustes"} {
		client.Get(path).AssertRedirect("/entrar")
	}
	client.Post("/salir", nil).AssertRedirect("/entrar")
}

func TestTheHealthCheckRespondsOK(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}

func TestDesignSystem(t *testing.T) {
	tests.New(t).Get("/design-system").AssertOK().AssertInertia("DesignSystem")
}

func TestTheLandingPageIsPublic(t *testing.T) {
	tests.New(t).Get("/landing").AssertOK().AssertInertia("Landing")
}
