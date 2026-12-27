package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/drafts"
	"app/handlers/invoices"
	"app/handlers/payments"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/invoices")

	route.Resource("invoices", routing.Resource{
		Index:   invoices.Index,
		Create:  invoices.Create,
		Store:   invoices.Store,
		Show:    invoices.Show,
		Edit:    invoices.Edit,
		Update:  invoices.Update,
		Destroy: invoices.Destroy,
	})
	route.Post("/drafts", drafts.Store).Name("drafts.store")
	route.Post("/invoices/{invoice}/payment", payments.Store).Name("invoices.payment.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
