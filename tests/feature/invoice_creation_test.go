package feature_test

import (
	"context"
	"regexp"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCreatingAnInvoiceFillsInNumberDueDateAndTotals(t *testing.T) {
	client := tests.New(t)
	visitor := client.Create(factories.Visitor)
	issuedOn := date.Date{Year: 2021, Month: 8, Day: 21}

	invoice := models.Invoice{
		VisitorID:    visitor.ID,
		Status:       models.StatusPending,
		IssuedOn:     &issuedOn,
		PaymentTerms: 30,
		Items: []models.InvoiceItem{
			{Name: "Banner Design", Quantity: 1, Price: numeric.MustParse("156.10")},
			{Name: "Email Design", Quantity: 3, Price: numeric.MustParse("0.10")},
		},
	}
	if err := actions.CreateInvoice(client.Context(), &invoice); err != nil {
		t.Fatal(err)
	}

	stored := findInvoice(t, client.Context(), invoice.Number)
	if !regexp.MustCompile(`^[A-Z]{2}\d{4}$`).MatchString(stored.Number) {
		t.Errorf("number = %q, want two letters and four digits", stored.Number)
	}
	if want := (date.Date{Year: 2021, Month: 9, Day: 20}); stored.DueOn == nil || *stored.DueOn != want {
		t.Errorf("due on %v, want %v", stored.DueOn, want)
	}
	assertDecimal(t, "total", stored.Total, "156.40")
	if len(stored.Items) != 2 {
		t.Fatalf("stored %d items, want 2", len(stored.Items))
	}
	assertDecimal(t, "second item's total", stored.Items[1].Total, "0.30")
}

func TestADraftInvoiceMayBeBlank(t *testing.T) {
	client := tests.New(t)
	visitor := client.Create(factories.Visitor)

	invoice := models.Invoice{VisitorID: visitor.ID, Status: models.StatusDraft, PaymentTerms: 30}
	if err := actions.CreateInvoice(client.Context(), &invoice); err != nil {
		t.Fatal(err)
	}

	stored := findInvoice(t, client.Context(), invoice.Number)
	if stored.IssuedOn != nil || stored.DueOn != nil {
		t.Errorf("issued on %v and due on %v, want neither", stored.IssuedOn, stored.DueOn)
	}
	assertDecimal(t, "total", stored.Total, "0")
}

func TestAFailedItemLeavesNoInvoiceBehind(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.Invoice)

	invoice := models.Invoice{
		VisitorID: existing.VisitorID,
		Status:    models.StatusPending,
		Items:     []models.InvoiceItem{{ID: existing.Items[0].ID, Name: "Duplicate"}},
	}
	if err := actions.CreateInvoice(client.Context(), &invoice); err == nil {
		t.Fatal("expected the duplicate item to fail")
	}

	client.AssertDatabaseCount("invoices", 1)
}

func TestTheInvoiceFactoryMatchesItsItems(t *testing.T) {
	client := tests.New(t)

	paid := client.Create(factories.Invoice.State(factories.Paid))
	client.Create(factories.Invoice.State(factories.Draft))

	stored := findInvoice(t, client.Context(), paid.Number)
	if !stored.Total.Equal(stored.ItemsTotal()) || stored.Total.IsZero() {
		t.Errorf("total = %s, want the items' %s", stored.Total, stored.ItemsTotal())
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": paid.ID, "status": "paid"})
	client.AssertDatabaseHas("invoices", db.Values{"status": "draft"})
}

func findInvoice(t *testing.T, ctx context.Context, number string) models.Invoice {
	t.Helper()

	invoice, err := model.Query[models.Invoice]().With("items").WhereEq("number", number).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return invoice
}

func assertDecimal(t *testing.T, name string, got numeric.Decimal, want string) {
	t.Helper()

	if !got.Equal(numeric.MustParse(want)) {
		t.Errorf("%s = %s, want %s", name, got, want)
	}
}
