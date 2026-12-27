package pwa

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

//go:embed sw.js
var serviceWorker embed.FS

type manifest struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description"`
	Lang            string         `json:"lang"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	BackgroundColor string         `json:"background_color"`
	ThemeColor      string         `json:"theme_color"`
	Icons           []manifestIcon `json:"icons"`
}

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose,omitempty"`
}

func Manifest(*web.Request) *web.Response {
	return web.JSON(manifest{
		ID:              "/",
		Name:            "Hornero",
		ShortName:       "Hornero",
		Description:     "Calendario personal de pagos fijos, con el precio final en pesos y los impuestos argentinos.",
		Lang:            "es-AR",
		StartURL:        "/",
		Scope:           "/",
		Display:         "standalone",
		BackgroundColor: "#FBF9F0",
		ThemeColor:      "#FEE504",
		Icons: []manifestIcon{
			{Src: "/icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any"},
			{Src: "/icon-512.png", Sizes: "512x512", Type: "image/png", Purpose: "any"},
			{Src: "/icon-512-maskable.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
			{Src: "/apple-touch-icon.png", Sizes: "180x180", Type: "image/png", Purpose: "any"},
		},
	}).
		WithHeader("Content-Type", "application/manifest+json").
		WithHeader("Cache-Control", "public, max-age=3600")
}

// ServiceWorker serves the versioned worker with every build asset in its
// precache list. Browsers check this file on each opening, so it must not be
// cached by the HTTP cache.
func ServiceWorker(r *web.Request) *web.Response {
	cfg := config.From(r)
	version := "dev"
	if hash, err := vite.From(r).ManifestHash(); err == nil && hash != "" {
		version = hash
	}

	precache := buildFiles(cfg.App.PublicPath())
	versionJSON, _ := json.Marshal(version)
	precacheJSON, _ := json.Marshal(precache)

	script, err := serviceWorker.ReadFile("sw.js")
	if err != nil {
		return web.Fail(err)
	}

	body := strings.ReplaceAll(string(script), "__HORNERO_VERSION__", string(versionJSON))
	body = strings.ReplaceAll(body, "__HORNERO_PRECACHE__", string(precacheJSON))

	return web.Text(body).
		WithHeader("Content-Type", "text/javascript; charset=utf-8").
		WithHeader("Cache-Control", "no-cache, no-store, must-revalidate").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func buildFiles(public string) []string {
	urls := map[string]struct{}{
		"/manifest.webmanifest":  {},
		"/favicon.svg":           {},
		"/favicon-32x32.png":     {},
		"/favicon.ico":           {},
		"/apple-touch-icon.png":  {},
		"/icon-192.png":          {},
		"/icon-512.png":          {},
		"/icon-512-maskable.png": {},
	}

	var raw []byte
	for _, name := range []string{
		filepath.Join("build", ".vite", "manifest.json"),
		filepath.Join("build", "manifest.json"),
	} {
		data, err := os.ReadFile(filepath.Join(public, name))
		if err == nil {
			raw = data
			break
		}
	}
	if len(raw) == 0 {
		return sortedKeys(urls)
	}

	var chunks map[string]struct {
		File   string   `json:"file"`
		CSS    []string `json:"css"`
		Assets []string `json:"assets"`
	}
	if err := json.Unmarshal(raw, &chunks); err != nil {
		return sortedKeys(urls)
	}

	for _, chunk := range chunks {
		for _, file := range append(append([]string{chunk.File}, chunk.CSS...), chunk.Assets...) {
			if file == "" {
				continue
			}
			if public != "" {
				if _, err := os.Stat(filepath.Join(public, "build", filepath.FromSlash(file))); err != nil {
					continue
				}
			}
			urls["/build/"+strings.TrimPrefix(file, "/")] = struct{}{}
		}
	}

	return sortedKeys(urls)
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
