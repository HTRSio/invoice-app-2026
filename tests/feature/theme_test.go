package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestThePageIsRenderedInThePickedTheme(t *testing.T) {
	themes := []struct {
		name   string
		cookie string
		want   string
	}{
		{"dark", "dark", `<html lang="en" class="dark">`},
		{"light", "light", `<html lang="en" class="light">`},
		{"unknown", "purple", `<html lang="en" class="">`},
	}
	for _, test := range themes {
		t.Run(test.name, func(t *testing.T) {
			withTheme(t, test.cookie).Get("/invoices").AssertOK().AssertSee(test.want)
		})
	}
}

func TestThePageFollowsTheSystemThemeByDefault(t *testing.T) {
	tests.New(t).Get("/invoices").AssertOK().AssertSee(`<html lang="en" class="">`)
}

func TestErrorPagesKeepThePickedTheme(t *testing.T) {
	withTheme(t, "dark").
		Get("/nowhere").
		AssertStatus(http.StatusNotFound).
		AssertSee(`<html lang="en" class="dark">`)
}

// withTheme sends the cookie as the browser's script writes it. WithCookie would skip the decryption middleware.
func withTheme(t *testing.T, theme string) *laraveltest.Client {
	return tests.New(t).WithHeader("Cookie", "theme="+theme)
}
