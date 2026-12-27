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

	"app/actions"
	"app/models"
	"app/visitors"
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
	props, err := list(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoices"})

	return inertia.Render("Invoices/Index", props)
}

// Create also needs the list, because the form opens on top of it.
func Create(r *web.Request) *web.Response {
	props, err := list(r)
	if err != nil {
		return web.Fail(err)
	}
	props["today"] = date.Today(r)

	head.Merge(r, head.Head{Title: "New Invoice"})

	return inertia.Render("Invoices/Create", props)
}

func list(r *web.Request) (inertia.Props, error) {
	filters, err := r.Query[Filters]()
	if err != nil {
		return nil, err
	}

	invoices, err := model.Related[models.Invoice](visitors.Current(r)).
		When(len(filters.Statuses) > 0, func(q *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
			return q.WhereIn("status", filters.Statuses)
		}).
		OrderBy("due_on").
		OrderBy("id").
		Select("number", "status", "due_on", "client_name", "total").
		Get[listedInvoice](r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"invoices": invoices, "statuses": filters.Statuses}, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	invoice := models.Invoice{VisitorID: visitors.Current(r).ID, Status: models.StatusPending}
	form.Fill(&invoice)
	if err := actions.CreateInvoice(r, &invoice); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.show", &invoice)
}

func Show(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](visitors.Current(r)).With("items").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Invoice #" + invoice.Number})

	return inertia.Render("Invoices/Show", inertia.Props{"invoice": invoice})
}

func Edit(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](visitors.Current(r)).With("items").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Edit #" + invoice.Number})

	return inertia.Render("Invoices/Edit", inertia.Props{"invoice": invoice})
}

func Update(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](visitors.Current(r)).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&invoice)
	if invoice.Status == models.StatusDraft {
		invoice.Status = models.StatusPending
	}
	if err := actions.UpdateInvoice(r, &invoice); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.show", &invoice)
}

func Destroy(r *web.Request) *web.Response {
	invoice, err := model.Related[models.Invoice](visitors.Current(r)).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invoice); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("invoices.index")
}
