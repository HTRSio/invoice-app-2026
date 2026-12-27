package invoices

import (
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Statuses []models.InvoiceStatus `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Statuses, rule.Each(rule.In(models.StatusDraft, models.StatusPending, models.StatusPaid))),
	)
}

type listedInvoice struct {
	Number     string               `json:"number"`
	Status     models.InvoiceStatus `json:"status"`
	DueOn      *date.Date           `json:"due_on"`
	ClientName string               `json:"client_name"`
	Total      numeric.Decimal      `json:"total"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	invoices, err := model.Query[models.Invoice]().
		When(len(filters.Statuses) > 0, func(q *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
			return q.WhereIn("status", filters.Statuses)
		}).
		OrderBy("due_on").
		OrderBy("id").
		Select("number", "status", "due_on", "client_name", "total").
		Get[listedInvoice](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoices"})

	return inertia.Render("Invoices/Index", inertia.Props{
		"invoices": invoices,
		"statuses": filters.Statuses,
	})
}

func Show(r *web.Request) *web.Response {
	invoice, err := model.Query[models.Invoice]().With("items").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoice #" + invoice.Number})

	return inertia.Render("Invoices/Show", inertia.Props{"invoice": invoice})
}
