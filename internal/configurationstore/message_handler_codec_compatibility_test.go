package configurationstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

// TestMessageHandlerCodecAcrossBinaries runs on one local filesystem in three
// phases. Copy this test into an exact archive of baseline Git commit
// 8d40f19bda7d258d364e4c7b8f78721c7a908ca4. Build configurationstore test
// executables in that archive and the candidate using
// go test -mod=readonly -c ./internal/configurationstore. Pass the same fresh
// absolute directory as UWP_TASK164_CODEC_FIXTURE to all three invocations,
// with UWP_TASK164_CODEC_PHASE=old-seed, new-write, old-check respectively.
// Run only this test in both binaries. The baseline executable compiles
// only its baseline production packages.
func TestMessageHandlerCodecAcrossBinaries(t *testing.T) {
	phase := os.Getenv("UWP_TASK164_CODEC_PHASE")
	if phase == "" {
		t.Skip("cross-binary proof requires baseline and candidate executables")
	}
	dir := os.Getenv("UWP_TASK164_CODEC_FIXTURE")
	if !filepath.IsAbs(dir) {
		t.Fatal("UWP_TASK164_CODEC_FIXTURE must name a fresh absolute local directory")
	}
	path := filepath.Join(dir, "mixed.sqlite")
	legacyPath := filepath.Join(dir, "legacy.json")
	mixedPath := filepath.Join(dir, "mixed.json")
	ctx := context.Background()
	if phase == "old-seed" {
		if err := Initialize(ctx, path); err != nil {
			t.Fatal(err)
		}
	}
	f := openFixture(t, path)
	t.Cleanup(func() { _ = f.store.Close() })

	switch phase {
	case "old-seed":
		seed(t, f)
		wantResponse(t, f.request(http.MethodPost, versionsPath, "", ""), http.StatusCreated)
		wantResponse(t, f.request(http.MethodPut, versionsPath+"/1/listener", `{"host":"localhost","port":19899}`, ""), http.StatusOK)
		wantResponse(t, f.request(http.MethodPost, versionsPath+"/1/publish", "", ""), http.StatusOK)
		wantResponse(t, f.request(http.MethodPost, versionsPath, "", ""), http.StatusCreated)
		wantResponse(t, f.request(http.MethodPut, versionsPath+"/2/listener", `{"host":"localhost","port":19900}`, ""), http.StatusOK)
		wantResponse(t, f.request(http.MethodPut, versionsPath+"/2/routing", `{"routes":[]}`, ""), http.StatusOK)

		rows := handlerCodecVersionRows(t, f)
		if len(rows) != 2 || !bytes.Contains(rows[0].Payload, []byte(`"Routing":null`)) ||
			!bytes.Contains(rows[1].Payload, []byte(`"Routing":{"routes":[]}`)) {
			t.Fatal("old executable did not create both expected legacy Routing forms")
		}
		saveHandlerCodecRows(t, legacyPath, rows)

	case "new-write":
		requireHandlerCodecRows(t, legacyPath, handlerCodecVersionRows(t, f))
		wantResponse(t, f.request(http.MethodGet, versionsPath, "", ""), http.StatusOK)
		source, err := f.store.LoadExact(1, 1, 1)
		if err != nil || source.ConfigurationVersion.Routing != nil {
			t.Fatalf("new executable could not load legacy Published version with absent Routing: %v", err)
		}

		const combined = `{
		  "handlers":[{"id":"inventory","type":"http-request-reply","httpRequestReply":{
		    "url":"https://erp.example.test/baza/items","method":"GET",
		    "query":[{"name":"warehouse","value":"A1"}],
		    "auth":{"mode":"basic","secretRef":"outbound/erp/inventory-read"}
		  }}],
		  "routing":{"routes":[],"defaultHandlerRef":"inventory"}
		}`
		author := authenticatedHandlerCodecRequests(t, f.server)
		for _, id := range []int{3, 4} {
			wantResponse(t, f.request(http.MethodPost, versionsPath, "", ""), http.StatusCreated)
			path := fmt.Sprintf("%s/%d/message-handlers", versionsPath, id)
			wantResponse(t, author(http.MethodPut, path, combined), http.StatusOK)
			body := wantResponse(t, author(http.MethodGet, path, ""), http.StatusOK)
			for _, required := range []string{"erp.example.test", "warehouse", "inventory-read"} {
				if !strings.Contains(body, required) {
					t.Fatalf("new codec missing authoring field %q after round-trip", required)
				}
			}
		}

		mixed := handlerCodecVersionRows(t, f)
		if len(mixed) != 4 {
			t.Fatalf("mixed store has %d versions, want 4", len(mixed))
		}
		requireHandlerCodecRows(t, legacyPath, mixed[:2])
		for _, row := range mixed[2:] {
			var sections map[string]json.RawMessage
			if err := json.Unmarshal(row.Payload, &sections); err != nil || len(sections["Handlers"]) == 0 {
				t.Fatalf("new row lacks the optional canonical Handlers field: %v", err)
			}
		}

		// Fixture-only lifecycle transition so the same proof covers the old
		// exact Published loader before Slice 1 enables publication. Payloads
		// below still come from the production authoring PUT and SQLite codec.
		if err := inTransaction(ctx, f.store, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, "UPDATE versions SET state='Archived' WHERE id=?", key(1)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, "UPDATE versions SET state='Published' WHERE id=?", key(3))
			return err
		}); err != nil {
			t.Fatal(err)
		}
		source, err = f.store.LoadExact(1, 1, 3)
		if err != nil || source.ConfigurationVersion.Routing == nil || source.ConfigurationVersion.Routing.DefaultHandlerRef != "inventory" {
			t.Fatalf("new executable could not load the new Published row: %v", err)
		}
		published := handlerCodecVersionRows(t, f)
		for index := range mixed {
			if !bytes.Equal(mixed[index].Payload, published[index].Payload) {
				t.Fatalf("fixture transition changed raw version payload at row %d", index+1)
			}
		}
		saveHandlerCodecRows(t, mixedPath, published)

	case "old-check":
		checkUnchanged := func(t *testing.T) {
			t.Helper()
			requireHandlerCodecRows(t, mixedPath, handlerCodecVersionRows(t, f))
		}
		checkUnchanged(t)
		if _, err := f.store.LoadExact(1, 1, 3); !errors.Is(err, configurationloader.ErrSourceIntegrity) {
			t.Fatalf("old executable returned %v loading the new Published payload, want source integrity rejection", err)
		}
		checkUnchanged(t)

		for _, probe := range []struct {
			name   string
			method string
			suffix string
			body   string
		}{
			{name: "mixed List", method: http.MethodGet},
			{name: "Draft listener write", method: http.MethodPut, suffix: "/4/listener", body: `{"host":"localhost","port":19901}`},
			{name: "Draft Routing write", method: http.MethodPut, suffix: "/4/routing", body: `{"routes":[]}`},
			{name: "Draft archive", method: http.MethodPost, suffix: "/4/archive"},
			{name: "legacy Draft publish with newer current Published", method: http.MethodPost, suffix: "/2/publish"},
		} {
			t.Run(probe.name, func(t *testing.T) {
				body := wantResponse(t, f.request(probe.method, versionsPath+probe.suffix, probe.body, ""), http.StatusInternalServerError)
				if !strings.Contains(body, `"internal_error"`) || strings.Contains(body, "inventory") || strings.Contains(body, "erp.example.test") {
					t.Fatalf("expected generic error without newer configuration details, got %s", body)
				}
				checkUnchanged(t)
			})
		}
	default:
		t.Fatalf("unknown cross-binary phase %q", phase)
	}
}

func authenticatedHandlerCodecRequests(t *testing.T, next http.Handler) func(string, string, string) *httptest.ResponseRecorder {
	t.Helper()
	const origin = "http://127.0.0.1:8080"
	const password = "local cross-binary fixture passphrase"
	profile, err := operatorsecurity.NewProfile("127.0.0.1:8080", origin)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := operatorsecurity.HashPassword([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	gate, err := operatorsecurity.New(profile, verifier, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	handler := gate.Protect(next)
	send := func(r *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	form := send(httptest.NewRequest(http.MethodGet, origin+"/login", nil))
	contents := wantResponse(t, form, http.StatusOK)
	challenge := regexp.MustCompile(`name="csrf" value="([A-Za-z0-9_-]+)"`).FindStringSubmatch(contents)
	preSession := form.Result().Cookies()
	if len(challenge) != 2 || len(preSession) != 1 {
		t.Fatal("operator login challenge missing")
	}
	fields := url.Values{"password": {password}, "csrf": {challenge[1]}}
	login := httptest.NewRequest(http.MethodPost, origin+"/login", strings.NewReader(fields.Encode()))
	login.AddCookie(preSession[0])
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	login.Header.Set("Origin", origin)
	signedIn := send(login)
	wantResponse(t, signedIn, http.StatusSeeOther)
	cookies := signedIn.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("operator login returned %d cookies, want 2", len(cookies))
	}
	session := httptest.NewRequest(http.MethodGet, origin+"/api/v1/operator/session", nil)
	session.AddCookie(cookies[1])
	var operator struct{ CSRF string }
	if err := json.Unmarshal([]byte(wantResponse(t, send(session), http.StatusOK)), &operator); err != nil || operator.CSRF == "" {
		t.Fatalf("invalid operator session response: %v", err)
	}
	return func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.AddCookie(cookies[1])
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-UWP-CSRF", operator.CSRF)
		return send(r)
	}
}

type handlerCodecVersionRow struct {
	ID        string
	ParentID  string
	Number    uint32
	State     string
	Payload   []byte
	CreatedAt string
	UpdatedAt string
}

func handlerCodecVersionRows(t *testing.T, f fixture) []handlerCodecVersionRow {
	t.Helper()
	rows, err := f.store.conn.QueryContext(context.Background(),
		"SELECT hex(id), hex(configuration_id), number, state, payload, created_at, updated_at FROM versions ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var snapshot []handlerCodecVersionRow
	for rows.Next() {
		var value handlerCodecVersionRow
		if err := rows.Scan(&value.ID, &value.ParentID, &value.Number, &value.State, &value.Payload, &value.CreatedAt, &value.UpdatedAt); err != nil {
			t.Fatal(err)
		}
		snapshot = append(snapshot, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func saveHandlerCodecRows(t *testing.T, path string, snapshot []handlerCodecVersionRow) {
	t.Helper()
	content, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func requireHandlerCodecRows(t *testing.T, path string, snapshot []handlerCodecVersionRow) {
	t.Helper()
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBytes, wantBytes) {
		t.Fatalf("SQLite version rows changed: snapshot %s does not match", filepath.Base(path))
	}
}
