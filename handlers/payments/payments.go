package payments

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/visitors"
)

func Store(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](visitors.Current(r)).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if invoice.Status != models.StatusPending {
		return web.Abortf(http.StatusConflict, "Only a pending invoice can be marked as paid.")
	}

	if err := model.Update(r, &invoice, db.Values{"status": models.StatusPaid}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.show", &invoice)
}
