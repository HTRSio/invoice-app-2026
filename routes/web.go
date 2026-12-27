package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/invoices"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/invoices")

	route.Resource("invoices", routing.Resource{
		Index: invoices.Index,
		Show:  invoices.Show,
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
