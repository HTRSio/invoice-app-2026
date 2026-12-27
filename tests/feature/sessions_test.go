package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/commands"
	"app/tests"
)

func TestSessionsKeepNeitherAddressNorBrowser(t *testing.T) {
	client := withStoredSessions(t).WithIP("203.0.113.1").WithHeader("User-Agent", "Firefox")

	for range 2 {
		client.Get("/invoices").AssertOK()

		client.AssertDatabaseCount("sessions", 1)
		client.AssertDatabaseHas("sessions", db.Values{"ip_address": nil, "user_agent": nil})
	}
	client.AssertDatabaseCount("visitors", 1)
}

func TestPruningDeletesOnlyExpiredSessions(t *testing.T) {
	client := withStoredSessions(t)
	client.Get("/invoices").AssertOK()
	client.NewBrowser().Get("/invoices").AssertOK()

	client.Travel(sessionLifetime(client) - time.Minute)
	client.Get("/invoices").AssertOK()
	client.Travel(2 * time.Minute)
	if err := commands.PruneSessions(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("sessions", 1)
	client.Get("/invoices").AssertOK()
	client.AssertDatabaseCount("visitors", 2)
}

func withStoredSessions(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
}
