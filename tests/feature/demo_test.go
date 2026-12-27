package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"app/tests"
)

func TestSearchEnginesAreAskedToStayAway(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/invoices", "/nowhere", "/favicon-32x32.png"} {
		client.WithoutRedirects().Get(path).AssertHeader("X-Robots-Tag", "noindex")
	}
}

func TestOneAddressCannotCreateEndlessVisitors(t *testing.T) {
	client := tests.New(t)
	const bot, person = "203.0.113.1", "203.0.113.2"

	for range 30 {
		client.NewBrowser().WithIP(bot).Get("/invoices").AssertOK()
	}
	client.NewBrowser().WithIP(bot).Get("/invoices").AssertStatus(http.StatusTooManyRequests)
	client.AssertDatabaseCount("visitors", 30)

	returning := client.NewBrowser().WithIP(person)
	returning.Get("/invoices").AssertOK()
	returning.WithIP(bot).Get("/invoices").AssertOK()
}

func TestOnlyTheLocalProxyMayNameTheVisitorsAddress(t *testing.T) {
	client := tests.New(t)
	visit := func(from, forwardedFor string) int {
		return client.NewBrowser().WithIP(from).WithHeader("X-Forwarded-For", forwardedFor).Get("/invoices").Status
	}

	for range 30 {
		visit("127.0.0.1", "203.0.113.1")
	}
	if got := visit("127.0.0.1", "203.0.113.1"); got != http.StatusTooManyRequests {
		t.Errorf("the same visitor behind the proxy got %d, want 429", got)
	}
	if got := visit("127.0.0.1", "203.0.113.2"); got != http.StatusOK {
		t.Errorf("another visitor behind the proxy got %d, want 200", got)
	}
	if got := visit("203.0.113.1", "203.0.113.3"); got != http.StatusTooManyRequests {
		t.Errorf("a visitor who forged the header got %d, want 429", got)
	}
}

func TestTheSessionCookieNeedsHTTPSBehindTheProxy(t *testing.T) {
	client := tests.New(t).WithIP("127.0.0.1").WithHeader("X-Forwarded-Proto", "https")

	for _, cookie := range client.Get("/invoices").AssertOK().Header.Values("Set-Cookie") {
		if !strings.Contains(cookie, "; Secure") {
			t.Errorf("sent without Secure: %s", cookie)
		}
	}
}
