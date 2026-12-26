package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee(`<html lang="es-AR">`).
		AssertInertia("Welcome").
		AssertProp("name", "Hornero")
}

func TestTheHealthCheckRespondsOK(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}
