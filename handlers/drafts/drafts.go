package drafts

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/invoices"
	"app/models"
	"app/visitors"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[invoices.Form]()
	if err != nil {
		return web.Fail(err)
	}

	invoice := models.Invoice{VisitorID: visitors.Current(r).ID, Status: models.StatusDraft}
	form.Fill(&invoice)
	if err := actions.CreateInvoice(r, &invoice); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.show", &invoice)
}
