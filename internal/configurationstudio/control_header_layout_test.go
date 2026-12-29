package configurationstudio

import (
	"strings"
	"testing"
)

func TestControlHeaderAndDashboardLayout(t *testing.T) {
	for _, html := range []string{string(dashboardHTML), string(indexHTML)} {
		start := strings.Index(html, `id="control-preferences"`)
		if start < 0 {
			t.Fatal("preferences absent")
		}
		end := strings.Index(html[start:], `</div>`)
		if end < 0 {
			t.Fatal("preferences closing tag absent")
		}
		group := html[start : start+end]
		if strings.Count(html, `id="operator-logout"`) != 1 || !strings.Contains(group, `id="operator-logout" type="button" aria-label="Sign out" data-i18n-label`) || !strings.Contains(group, `aria-hidden="true" focusable="false"`) {
			t.Fatal("logout is not a single accessible icon in preferences")
		}
	}
	dashboard := string(dashboardHTML)
	for _, marker := range []string{`id="runtime-facts" aria-live="polite"`, `id="runtime-primary-facts"`, `<details id="runtime-details">`, `<summary data-i18n>Details</summary>`, `id="runtime-details-facts"`} {
		if strings.Count(dashboard, marker) != 1 {
			t.Fatalf("missing or duplicate Runtime marker %s", marker)
		}
	}
	toolbar := strings.Index(dashboard, `class="dashboard-data-toolbar"`)
	if toolbar < 0 {
		t.Fatal("dashboard data toolbar absent")
	}
	end := strings.Index(dashboard[toolbar:], `</div>`)
	if end < 0 || !strings.Contains(dashboard[toolbar:toolbar+end], `id="refresh"`) || !strings.Contains(dashboard[toolbar:toolbar+end], `id="data-status"`) || strings.Count(dashboard, `id="refresh"`) != 1 {
		t.Fatal("refresh not grouped with status")
	}
	if !strings.Contains(dashboard, `<th class="version-state" scope="col" data-i18n>State</th>`) {
		t.Fatal("state header lacks centered class")
	}
	studio := string(indexHTML)
	if strings.Count(studio, `id="submit-button"`) != 1 || !strings.Contains(studio, `id="message-handler-add-slot" hidden`) {
		t.Fatal("expected single native Save and an initially hidden Add slot")
	}
}
