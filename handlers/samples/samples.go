package samples

import (
	"go.laravel.com/web"

	"app/actions"
	"app/visitors"
)

// Store gives the visitor the sample invoices back, in place of the invoices they have now.
func Store(r *web.Request) *web.Response {
	if err := actions.RestoreSampleInvoices(r, visitors.Current(r)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
