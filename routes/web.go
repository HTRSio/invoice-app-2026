package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/drafts"
	"app/handlers/invoices"
	"app/handlers/payments"
	"app/handlers/samples"
	"app/visitors"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/invoices")

	own := route.Middleware(middleware.ThrottlePerMinute(120), web.MiddlewareFunc(visitors.Identify))
	own.Resource("invoices", routing.Resource{
		Index:   invoices.Index,
		Create:  invoices.Create,
		Store:   invoices.Store,
		Show:    invoices.Show,
		Edit:    invoices.Edit,
		Update:  invoices.Update,
		Destroy: invoices.Destroy,
	})
	own.Post("/drafts", drafts.Store).Name("drafts.store")
	own.Post("/invoices/{invoice}/payment", payments.Store).Name("invoices.payment.store")
	own.Post("/samples", samples.Store).Name("samples.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
