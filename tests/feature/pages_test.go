package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageRendersWithBrandIcons(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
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

	client.Get("/agregar").
		AssertOK().
		AssertInertia("Add").
		AssertTitle("Agregar · Hornero")
}

func TestTheSettingsPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/ajustes").
		AssertOK().
		AssertInertia("Settings").
		AssertTitle("Ajustes · Hornero")
}

func TestTheHealthCheckRespondsOK(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}
