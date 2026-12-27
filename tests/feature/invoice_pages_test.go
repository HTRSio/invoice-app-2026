package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageLeadsToTheInvoices(t *testing.T) {
	tests.New(t).Get("/").AssertRedirect("/invoices")
}

func TestTheInvoiceListShowsEveryInvoiceByDueDate(t *testing.T) {
	client, visitor := newVisitor(t)
	later := client.Create(factories.Invoice.For(visitor).State(factories.Paid), issuedOn(2021, 9, 1))
	sooner := client.Create(factories.Invoice.For(visitor), issuedOn(2021, 8, 1))

	client.Get("/invoices").
		AssertOK().
		AssertInertia("Invoices/Index").
		AssertPropCount("invoices", 2).
		AssertProp("invoices.0.number", sooner.Number).
		AssertProp("invoices.1.number", later.Number).
		AssertProp("statuses", []string{}).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.First("invoices", func(invoice *webtest.JSON) {
				invoice.Equals("number", sooner.Number).
					Equals("status", "pending").
					Equals("due_on", sooner.DueOn).
					Equals("client_name", sooner.ClientName).
					Has("total")
			})
		})
}

func TestTheInvoiceListFiltersByStatus(t *testing.T) {
	client, visitor := newVisitor(t)
	client.Create(factories.Invoice.For(visitor).State(factories.Draft), issuedOn(2021, 8, 1))
	client.Create(factories.Invoice.For(visitor), issuedOn(2021, 9, 1))
	client.Create(factories.Invoice.For(visitor).State(factories.Paid), issuedOn(2021, 10, 1))

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"one status", "?status[]=pending", []string{"pending"}},
		{"several statuses", "?status[]=paid&status[]=draft", []string{"draft", "paid"}},
		{"an unknown status", "?status[]=overdue", []string{"draft", "pending", "paid"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := client.Get("/invoices"+test.query).AssertOK().AssertPropCount("invoices", len(test.want))
			for i, invoice := range page.Prop[[]models.Invoice]("invoices") {
				if string(invoice.Status) != test.want[i] {
					t.Errorf("invoice %d is %s, want %s", i, invoice.Status, test.want[i])
				}
			}
		})
	}
}

func TestTheInvoiceListMayBeEmpty(t *testing.T) {
	client, _ := newVisitor(t)

	client.Get("/invoices").AssertOK().AssertProp("invoices", []any{})
}

func TestTheNewInvoiceFormOpensOnTopOfTheFilteredList(t *testing.T) {
	client, visitor := newVisitor(t)
	client.Create(factories.Invoice.For(visitor))
	client.Create(factories.Invoice.For(visitor).State(factories.Paid))

	client.Get("/invoices/create?status[]=paid").
		AssertOK().
		AssertInertia("Invoices/Create").
		AssertPropCount("invoices", 1).
		AssertProp("invoices.0.status", "paid").
		AssertProp("statuses", []string{"paid"})
}

func TestTheInvoicePageShowsTheInvoiceWithItsItems(t *testing.T) {
	client, visitor := newVisitor(t)
	invoice := client.Create(factories.Invoice.For(visitor))

	client.GetRoute("invoices.show", &invoice).
		AssertOK().
		AssertInertia("Invoices/Show").
		AssertProp("invoice.number", invoice.Number).
		AssertProp("invoice.client_address.city", invoice.ClientAddress.City).
		AssertPropCount("invoice.items", 2).
		AssertProp("invoice.items.0.name", invoice.Items[0].Name)
}

func TestAnUnknownInvoiceIsNotFound(t *testing.T) {
	tests.New(t).Get("/invoices/ZZ0000").AssertStatus(http.StatusNotFound)
}

func issuedOn(year int, month time.Month, day int) func(*models.Invoice) {
	return func(invoice *models.Invoice) {
		invoice.IssuedOn = &date.Date{Year: year, Month: month, Day: day}
	}
}
