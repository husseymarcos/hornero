package feature_test

import (
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheWebManifestIsPublicAndInstallable(t *testing.T) {
	client := tests.New(t)

	client.Get("/manifest.webmanifest").
		AssertOK().
		AssertHeaderContains("Content-Type", "application/manifest+json").
		AssertJSONPath("id", "/").
		AssertJSONPath("name", "Hornero").
		AssertJSONPath("short_name", "Hornero").
		AssertJSONPath("display", "standalone").
		AssertJSONPath("start_url", "/").
		AssertJSONPath("scope", "/").
		AssertJSONPath("background_color", "#FBF9F0").
		AssertJSONPath("theme_color", "#FEE504").
		AssertJSONPath("icons.0.src", "/icon-192.png").
		AssertJSONPath("icons.0.sizes", "192x192").
		AssertJSONPath("icons.1.src", "/icon-512.png").
		AssertJSONPath("icons.2.src", "/icon-512-maskable.png").
		AssertJSONPath("icons.2.purpose", "maskable")
}

func TestTheServiceWorkerIsVersionedAndNotCachedHTTP(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/sw.js").
		AssertOK().
		AssertHeaderContains("Content-Type", "text/javascript").
		AssertHeader("Cache-Control", "no-cache, no-store, must-revalidate").
		AssertHeader("X-Content-Type-Options", "nosniff")

	body := res.Body
	for _, want := range []string{
		"const VERSION = ",
		"const PRECACHE = ",
		"CACHE_PREFIX = 'hornero-'",
		"${CACHE_PREFIX}data-",
		"/manifest.webmanifest",
		"/icon-512.png",
		"/apple-touch-icon.png",
		"key.startsWith(CACHE_PREFIX) && key !== STATIC_CACHE && key !== DATA_CACHE",
		"request.method !== 'GET'",
		"isAccessPath",
		"response.status === 401",
		"addEventListener('push'",
		"self.registration.showNotification",
		"addEventListener('notificationclick'",
		"Tenés un aviso nuevo.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("service worker is missing %q", want)
		}
	}
	if strings.Contains(body, "__HORNERO_") {
		t.Errorf("service worker still has unreplaced placeholders")
	}
}

func TestAuthenticatedPagesDeclareTheManifestAndAppCapabilities(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).Get("/").
		AssertOK().
		AssertLink("manifest", "/manifest.webmanifest").
		AssertMeta("apple-mobile-web-app-capable", "yes").
		AssertMeta("mobile-web-app-capable", "yes").
		AssertMeta("theme-color", "#FEE504")
}
