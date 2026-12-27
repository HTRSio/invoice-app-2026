package invoices

import (
	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Form is the input for sent invoices and drafts. Only a draft may leave fields blank.
type Form struct {
	Description   string     `json:"description"`
	IssuedOn      *date.Date `json:"issued_on"`
	PaymentTerms  int        `json:"payment_terms"`
	ClientName    string     `json:"client_name"`
	ClientEmail   string     `json:"client_email"`
	SenderAddress Address    `json:"sender_address"`
	ClientAddress Address    `json:"client_address"`
	Items         []Item     `json:"items"`
}

type Address struct {
	Street   string `json:"street"`
	City     string `json:"city"`
	PostCode string `json:"post_code"`
	Country  string `json:"country"`
}

type Item struct {
	Name     string          `json:"name"`
	Quantity int             `json:"quantity"`
	Price    numeric.Decimal `json:"price"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Description, required(r), maxLength),
		rule.Field(&f.IssuedOn, required(r)).Invalid("must be a date"),
		rule.Field(&f.PaymentTerms, required(r), rule.In(1, 7, 14, 30).Message("must be 1, 7, 14, or 30 days")),
		rule.Field(&f.ClientName, required(r), maxLength),
		rule.Field(&f.ClientEmail, required(r), maxLength, rule.Email.Message("must be a valid email")),
		rule.Field(&f.Items,
			rule.When(!isDraft(r), rule.Required.Message("An item must be added")),
			rule.Max(100).Message("An invoice holds at most :max items"),
		),
	), nil
}

func (a *Address) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(a,
		rule.Field(&a.Street, required(r), maxLength),
		rule.Field(&a.City, required(r), maxLength),
		rule.Field(&a.PostCode, required(r), maxLength),
		rule.Field(&a.Country, required(r), maxLength),
	), nil
}

func (i *Item) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(i,
		rule.Field(&i.Name, required(r), maxLength),
		rule.Field(&i.Quantity, required(r), rule.Between(1, 9999).Message("must be :min to :max")).
			Invalid("must be a whole number"),
		rule.Field(&i.Price,
			required(r),
			rule.Between(0, 999_999.99).Message("must be :min to :max"),
			rule.DecimalBetween(0, 2).Message("must have at most 2 decimals"),
		).Invalid("must be a number"),
	), nil
}

// Fill copies the input onto the invoice and replaces its Items.
func (f Form) Fill(invoice *models.Invoice) {
	invoice.Description = f.Description
	invoice.IssuedOn = f.IssuedOn
	invoice.PaymentTerms = f.PaymentTerms
	invoice.ClientName = f.ClientName
	invoice.ClientEmail = f.ClientEmail
	invoice.SenderAddress = models.Address(f.SenderAddress)
	invoice.ClientAddress = models.Address(f.ClientAddress)

	invoice.Items = make([]models.InvoiceItem, len(f.Items))
	for i, item := range f.Items {
		invoice.Items[i] = models.InvoiceItem{Name: item.Name, Quantity: item.Quantity, Price: item.Price}
	}
}

var maxLength = rule.Max(255).Message("must be at most :max characters")

func required(r *web.Request) validation.Rule {
	return rule.When(!isDraft(r), rule.Required.Message("can’t be empty"))
}

func isDraft(r *web.Request) bool {
	return r.RouteIs("drafts.*")
}
