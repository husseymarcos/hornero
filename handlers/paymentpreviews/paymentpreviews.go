package paymentpreviews

import (
	"go.laravel.com/web"

	"app/payments"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[payments.PreviewForm]()
	if err != nil {
		return web.Fail(err)
	}
	preview, err := payments.PreviewFromForm(r, &form)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(preview)
}
