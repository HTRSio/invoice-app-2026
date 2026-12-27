package feature_test

import (
	"context"
	"net/http"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheNewInvoicePageSuggestsToday(t *testing.T) {
	client := tests.New(t)

	client.Get("/invoices/create").
		AssertOK().
		AssertInertia("Invoices/Create").
		AssertProp("today", date.Today(client.Context()))
}

func TestSendingAnInvoiceStoresItAsPending(t *testing.T) {
	client, visitor := newVisitor(t)
	input := invoiceInput()
	input["total"] = "1.00"
	input["status"] = "paid"

	response := client.PostJSON("/invoices", input)

	invoice := onlyInvoice(t, client.Context())
	response.AssertRedirect("/invoices/" + invoice.Number)
	if invoice.VisitorID != visitor.ID || invoice.Status != models.StatusPending {
		t.Errorf("stored as %s for visitor %d, want pending for %d", invoice.Status, invoice.VisitorID, visitor.ID)
	}
	if invoice.ClientAddress.City != "Bradford" || invoice.SenderAddress.City != "London" {
		t.Errorf("addresses = %+v and %+v", invoice.SenderAddress, invoice.ClientAddress)
	}
	if invoice.DueOn == nil || invoice.DueOn.String() != "2021-09-20" {
		t.Errorf("due on %v, want 2021-09-20", invoice.DueOn)
	}
	if len(invoice.Items) != 2 {
		t.Fatalf("stored %d items, want 2", len(invoice.Items))
	}
	assertDecimal(t, "total", invoice.Total, "556.10")
}

func TestSendingAnInvoiceRequiresEveryField(t *testing.T) {
	client, _ := newVisitor(t)

	client.PostJSON("/invoices", map[string]any{}).AssertInvalid(
		"description", "issued_on", "payment_terms", "client_name", "client_email", "items",
		"sender_address.street", "sender_address.city", "sender_address.post_code", "sender_address.country",
		"client_address.street", "client_address.city", "client_address.post_code", "client_address.country",
	)

	blankItem := invoiceInput()
	blankItem["items"] = []any{map[string]any{"name": "", "quantity": "", "price": ""}}
	client.PostJSON("/invoices", blankItem).AssertInvalid("items.0.name", "items.0.quantity", "items.0.price")

	client.AssertDatabaseCount("invoices", 0)
}

func TestInvoiceInputIsChecked(t *testing.T) {
	client, _ := newVisitor(t)

	item := func(quantity, price any) []any {
		return []any{map[string]any{"name": "Logo", "quantity": quantity, "price": price}}
	}
	tests := []struct {
		name  string
		field string
		value any
		want  string
	}{
		{"malformed email", "client_email", "alexgrim", "client_email"},
		{"impossible date", "issued_on", "2021-02-30", "issued_on"},
		{"unknown payment terms", "payment_terms", 5, "payment_terms"},
		{"no quantity", "items", item(0, 10), "items.0.quantity"},
		{"fractional quantity", "items", item(1.5, 10), "items.0.quantity"},
		{"negative price", "items", item(1, -1), "items.0.price"},
		{"fraction of a penny", "items", item(1, 9.999), "items.0.price"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := invoiceInput()
			input[test.field] = test.value

			client.PostJSON("/invoices", input).AssertInvalid(test.want)
			client.PostJSON("/drafts", input).AssertInvalid(test.want)
		})
	}

	free := invoiceInput()
	free["items"] = item(1, 0)
	client.PostJSON("/invoices", free).AssertValid()
}

func TestADraftMayLeaveFieldsBlank(t *testing.T) {
	client, visitor := newVisitor(t)

	response := client.PostJSON("/drafts", map[string]any{
		"issued_on":      "",
		"payment_terms":  30,
		"client_name":    "Alex Grim",
		"sender_address": map[string]any{"street": ""},
		"items":          []any{map[string]any{"name": "Logo", "quantity": "", "price": ""}},
	})

	draft := onlyInvoice(t, client.Context())
	response.AssertRedirect("/invoices/" + draft.Number)
	if draft.VisitorID != visitor.ID || draft.Status != models.StatusDraft || draft.ClientName != "Alex Grim" || draft.DueOn != nil {
		t.Errorf("stored %+v", draft)
	}
	if len(draft.Items) != 1 || draft.Items[0].Name != "Logo" {
		t.Errorf("items = %+v", draft.Items)
	}
}

func TestTheEditPageShowsTheInvoice(t *testing.T) {
	client, visitor := newVisitor(t)
	invoice := client.Create(factories.Invoice.For(visitor))

	client.GetRoute("invoices.edit", &invoice).
		AssertOK().
		AssertInertia("Invoices/Edit").
		AssertProp("invoice.number", invoice.Number).
		AssertPropCount("invoice.items", 2)
}

func TestSavingChangesReplacesTheInvoice(t *testing.T) {
	client, visitor := newVisitor(t)
	other := client.Create(factories.Invoice.For(visitor))
	invoice := client.Create(factories.Invoice.For(visitor), issuedOn(2020, 1, 1))

	client.PutJSON("/invoices/"+invoice.Number, invoiceInput()).AssertRedirect("/invoices/" + invoice.Number)

	stored := findInvoice(t, client.Context(), invoice.Number)
	if stored.ClientName != "Alex Grim" || stored.DueOn.String() != "2021-09-20" {
		t.Errorf("stored %+v", stored)
	}
	assertDecimal(t, "total", stored.Total, "556.10")
	if len(stored.Items) != 2 || stored.Items[0].Name != "Banner Design" {
		t.Errorf("items = %+v", stored.Items)
	}
	if untouched := findInvoice(t, client.Context(), other.Number); len(untouched.Items) != 2 {
		t.Errorf("the other invoice has %d items, want 2", len(untouched.Items))
	}
}

func TestSavingChangesSendsOnlyDrafts(t *testing.T) {
	client, visitor := newVisitor(t)
	draft := client.Create(factories.Invoice.For(visitor).State(factories.Draft))
	paid := client.Create(factories.Invoice.For(visitor).State(factories.Paid))

	client.PutJSON("/invoices/"+draft.Number, invoiceInput()).AssertValid()
	client.PutJSON("/invoices/"+paid.Number, invoiceInput()).AssertValid()

	client.AssertDatabaseHas("invoices", db.Values{"id": draft.ID, "status": "pending"})
	client.AssertDatabaseHas("invoices", db.Values{"id": paid.ID, "status": "paid"})
}

func TestIncompleteChangesAreNotSaved(t *testing.T) {
	client, visitor := newVisitor(t)
	draft := client.Create(factories.Invoice.For(visitor).State(factories.Draft))
	input := invoiceInput()
	input["description"] = ""

	client.PutJSON("/invoices/"+draft.Number, input).AssertInvalid("description")

	client.AssertDatabaseHas("invoices", db.Values{
		"id": draft.ID, "status": "draft", "description": draft.Description,
	})
}

func TestDeletingAnInvoiceRemovesItsItems(t *testing.T) {
	client, visitor := newVisitor(t)
	invoice := client.Create(factories.Invoice.For(visitor))
	kept := client.Create(factories.Invoice.For(visitor))

	client.Delete("/invoices/" + invoice.Number).AssertRedirect("/invoices")

	client.AssertModelMissing(&invoice)
	client.AssertModelExists(&kept)
	client.AssertDatabaseCount("invoice_items", 2)
}

func TestOnlyAPendingInvoiceCanBeMarkedAsPaid(t *testing.T) {
	client, visitor := newVisitor(t)
	pending := client.Create(factories.Invoice.For(visitor))
	draft := client.Create(factories.Invoice.For(visitor).State(factories.Draft))

	client.Post("/invoices/"+pending.Number+"/payment", nil).AssertRedirect("/invoices/" + pending.Number)
	client.Post("/invoices/"+pending.Number+"/payment", nil).AssertStatus(http.StatusConflict)
	client.Post("/invoices/"+draft.Number+"/payment", nil).AssertStatus(http.StatusConflict)

	client.AssertDatabaseHas("invoices", db.Values{"id": pending.ID, "status": "paid"})
	client.AssertDatabaseHas("invoices", db.Values{"id": draft.ID, "status": "draft"})
}

func invoiceInput() map[string]any {
	return map[string]any{
		"description":   "Graphic Design",
		"issued_on":     "2021-08-21",
		"payment_terms": 30,
		"client_name":   "Alex Grim",
		"client_email":  "alexgrim@mail.com",
		"sender_address": map[string]any{
			"street": "19 Union Terrace", "city": "London", "post_code": "E1 3EZ", "country": "United Kingdom",
		},
		"client_address": map[string]any{
			"street": "84 Church Way", "city": "Bradford", "post_code": "BD1 9PB", "country": "United Kingdom",
		},
		"items": []any{
			map[string]any{"name": "Banner Design", "quantity": 1, "price": 156.10},
			map[string]any{"name": "Email Design", "quantity": 2, "price": "200.00"},
		},
	}
}

func onlyInvoice(t *testing.T, ctx context.Context) models.Invoice {
	t.Helper()

	invoice, err := model.Query[models.Invoice]().With("items").Sole(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return invoice
}
