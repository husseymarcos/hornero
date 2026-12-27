package dataexports

import (
	"bytes"
	"encoding/json/v2"

	"go.laravel.com/web"

	"app/backup"
)

func Show(r *web.Request) *web.Response {
	doc, err := backup.Export(r)
	if err != nil {
		return web.Fail(err)
	}
	body, err := json.Marshal(doc, json.Deterministic(true))
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment("hornero-datos.json", bytes.NewReader(body)).
		WithHeader("Cache-Control", "no-store")
}
