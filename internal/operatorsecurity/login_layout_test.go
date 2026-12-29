package operatorsecurity

import (
	"net/http"
	"strings"
	"testing"
)

func TestLoginLayoutThemeAndNativeForm(t *testing.T) {
	gate, _ := testGate(t, testOrigin)
	h := gate.Protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	response := send(h, "GET", testOrigin+"/login", "", "", nil)
	html := response.Body.String()
	if response.Code != http.StatusOK {
		t.Fatalf("login status %d", response.Code)
	}
	for _, item := range []string{`id="control-theme"`, `class="theme-sun"`, `class="theme-moon"`, `id="theme-switch-light" data-i18n hidden`, `id="theme-switch-dark" data-i18n hidden`, `class="operator-signin-form" method="post" action="/login"`, `name="csrf"`, `name="password"`, `<button type="submit"`} {
		if strings.Count(html, item) != 1 {
			t.Errorf("expected one %s", item)
		}
	}
}
