package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/commands"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestANewVisitorStartsWithTheSampleInvoices(t *testing.T) {
	client := tests.New(t)

	client.Get("/invoices").AssertOK().AssertPropCount("invoices", 7)
	client.Get("/invoices").AssertOK().AssertPropCount("invoices", 7)

	client.AssertDatabaseCount("visitors", 1)
	client.AssertDatabaseCount("invoices", 7)
}

func TestTheSampleInvoicesMatchTheChallenge(t *testing.T) {
	client := tests.New(t)
	if _, err := actions.CreateVisitor(client.Context()); err != nil {
		t.Fatal(err)
	}

	want := []struct {
		number string
		status models.InvoiceStatus
		dueOn  string
		total  string
	}{
		{"RT3080", models.StatusPaid, "2021-08-19", "1800.90"},
		{"XM9141", models.StatusPending, "2021-09-20", "556.00"},
		{"RG0314", models.StatusPaid, "2021-10-01", "14002.33"},
		{"RT2080", models.StatusPending, "2021-10-12", "102.04"},
		{"AA1449", models.StatusPending, "2021-10-14", "4032.33"},
		{"TY9141", models.StatusPending, "2021-10-31", "6155.91"},
		{"FV2353", models.StatusDraft, "2021-11-12", "3102.04"},
	}

	client.AssertDatabaseCount("invoices", len(want))
	for _, sample := range want {
		invoice := findInvoice(t, client.Context(), sample.number)
		if invoice.Status != sample.status {
			t.Errorf("%s is %s, want %s", sample.number, invoice.Status, sample.status)
		}
		if invoice.DueOn == nil || invoice.DueOn.String() != sample.dueOn {
			t.Errorf("%s is due on %v, want %s", sample.number, invoice.DueOn, sample.dueOn)
		}
		assertDecimal(t, sample.number+" total", invoice.Total, sample.total)
	}
}

func TestVisitorsDoNotShareTheirSampleInvoices(t *testing.T) {
	first := tests.New(t)
	second := first.NewBrowser()
	first.Get("/invoices").AssertOK()
	second.Get("/invoices").AssertOK()

	first.Delete("/invoices/RT3080").AssertRedirect("/invoices")

	first.Get("/invoices").AssertPropCount("invoices", 6)
	first.Get("/invoices/RT3080").AssertStatus(http.StatusNotFound)
	second.Get("/invoices").AssertPropCount("invoices", 7)
	second.Get("/invoices/RT3080").AssertOK()
}

func TestAnotherVisitorsInvoiceIsNotFound(t *testing.T) {
	client, _ := newVisitor(t)
	invoice := client.Create(factories.Invoice)

	client.Get("/invoices").AssertOK().AssertProp("invoices", []any{})
	path := "/invoices/" + invoice.Number
	client.Get(path).AssertStatus(http.StatusNotFound)
	client.Get(path + "/edit").AssertStatus(http.StatusNotFound)
	client.PutJSON(path, invoiceInput()).AssertStatus(http.StatusNotFound)
	client.Post(path+"/payment", nil).AssertStatus(http.StatusNotFound)
	client.Delete(path).AssertStatus(http.StatusNotFound)

	client.AssertDatabaseHas("invoices", db.Values{
		"id": invoice.ID, "status": "pending", "description": invoice.Description,
	})
}

func TestRestoringTheSamplesReplacesOnlyTheVisitorsOwnInvoices(t *testing.T) {
	client, visitor := newVisitor(t)
	own := client.Create(factories.Invoice.For(visitor))
	foreign := client.Create(factories.Invoice)

	client.From("/invoices?status[]=paid").Post("/samples", nil).AssertRedirect("/invoices?status[]=paid")

	client.Get("/invoices").AssertPropCount("invoices", 7)
	client.AssertModelMissing(&own)
	client.AssertModelExists(&foreign)
}

func TestAVisitorWhoseDataIsGoneStartsOver(t *testing.T) {
	client, _ := newVisitor(t)
	if _, err := db.Table("visitors").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Get("/invoices").AssertOK().AssertPropCount("invoices", 7)
	client.Get("/invoices").AssertOK()

	client.AssertDatabaseCount("visitors", 1)
}

func TestPruningDeletesOnlyVisitorsWhoseSessionHasExpired(t *testing.T) {
	client, visitor := newVisitor(t)
	kept := client.Create(factories.Invoice.For(visitor))
	expired := client.Create(factories.Invoice)

	client.Travel(sessionLifetime(client) - time.Minute)
	client.Get("/invoices").AssertOK()
	client.Travel(2 * time.Minute)
	if err := commands.PruneVisitors(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("visitors", 1)
	client.AssertModelExists(&kept)
	client.AssertModelMissing(&expired)
	client.AssertDatabaseCount("invoice_items", len(kept.Items))
}

func TestAMissingPageCreatesNoVisitor(t *testing.T) {
	client := tests.New(t)

	client.Get("/nowhere").AssertStatus(http.StatusNotFound)

	client.AssertDatabaseCount("visitors", 0)
}

// newVisitor returns a browser whose visitor has no invoices yet, not even the samples.
func newVisitor(t *testing.T) (*laraveltest.Client, models.Visitor) {
	t.Helper()

	client := tests.New(t)
	visitor := client.Create(factories.Visitor)

	return client.WithSession(map[string]any{"visitor_id": visitor.ID}), visitor
}

func sessionLifetime(client *laraveltest.Client) time.Duration {
	return config.From(client.Context()).Session.Lifetime
}
