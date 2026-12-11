package configurationstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/go-chi/chi/v5"
)

const workspacePath = "/api/v1/workspaces"
const configurationPath = workspacePath + "/1/configurations/1"
const versionsPath = configurationPath + "/versions"

type fixture struct {
	store  *Store
	server http.Handler
}

func openFixture(t *testing.T, path string) fixture {
	t.Helper()
	store, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	store.RegisterRoutes(router)
	return fixture{store, router}
}

func createFixture(t *testing.T) (fixture, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "control data #1.sqlite")
	if err := Initialize(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	f := openFixture(t, path)
	t.Cleanup(func() { _ = f.store.Close() })
	return f, path
}

func (f fixture) request(method, path, body, etag string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if etag != "" {
		req.Header.Set("If-Match", etag)
	}
	w := httptest.NewRecorder()
	f.server.ServeHTTP(w, req)
	return w
}

func wantResponse(t *testing.T, w *httptest.ResponseRecorder, status int) string {
	t.Helper()
	if w.Code != status {
		t.Fatalf("got HTTP %d: %s; want %d", w.Code, w.Body.String(), status)
	}
	return w.Body.String()
}

func seed(t *testing.T, f fixture) {
	t.Helper()
	wantResponse(t, f.request("POST", workspacePath, `{"name":"Workspace"}`, ""), 201)
	wantResponse(t, f.request("POST", workspacePath+"/1/configurations", `{"name":"Configuration"}`, ""), 201)
}

func verify(tag string, t *testing.T) {
	t.Helper()
	if len(tag) < 3 || tag[0] != '"' || tag[len(tag)-1] != '"' {
		t.Fatalf("ETag is not a quoted strong token: %q", tag)
	}
}

func TestMetadataAndHistorySurviveReopen(t *testing.T) {
	f, path := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("PUT", versionsPath+"/1/listener", `{"host":"localhost","port":19899}`, ""), 200)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	before := wantResponse(t, f.request("GET", versionsPath, "", ""), 200)
	meta := f.request("GET", configurationPath, "", "")
	body := wantResponse(t, meta, 200)
	oldTag := meta.Header().Get("ETag")
	verify(oldTag, t)
	wantResponse(t, f.request("PUT", configurationPath, `{"name":"Configuration"}`, oldTag), 200)
	if got := f.request("GET", configurationPath, "", "").Header().Get("ETag"); got != oldTag {
		t.Fatalf("conditional no-op changed the ETag: %q", got)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	f = openFixture(t, path)
	defer f.store.Close()
	if got := wantResponse(t, f.request("GET", versionsPath, "", ""), 200); got != before {
		t.Fatalf("history changed after reopen: %s != %s", got, before)
	}
	current := f.request("GET", configurationPath, "", "")
	if wantResponse(t, current, 200) != body {
		t.Fatal("metadata changed after reopen")
	}
	tag := current.Header().Get("ETag")
	verify(tag, t)
	if tag == oldTag {
		t.Fatal("old ETag was reused")
	}
	wantResponse(t, f.request("PUT", configurationPath, `{"name":"no"}`, oldTag), 412)
	wantResponse(t, f.request("PUT", configurationPath, `{"name":"current"}`, tag), 200)
	wantResponse(t, f.request("PUT", configurationPath, `{"name":"current"}`, "*"), 200)
	afterWildcard := f.request("GET", configurationPath, "", "").Header().Get("ETag")
	wantResponse(t, f.request("PUT", configurationPath, `{"name":"current"}`, ""), 200)
	if f.request("GET", configurationPath, "", "").Header().Get("ETag") == afterWildcard {
		t.Fatal("unconditional no-op did not advance revision")
	}

	created := wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	if !strings.Contains(created, `"id":3`) || !strings.Contains(created, `"number":3`) {
		t.Fatalf("version sequences reset: %s", created)
	}
	source, err := f.store.LoadExact(1, 1, 1)
	if err != nil || source.ConfigurationVersion.Listener.Port != 19899 {
		t.Fatalf("LoadExact: %+v %v", source, err)
	}
	if _, err := f.store.LoadExact(2, 1, 1); !errors.Is(err, configurationloader.ErrIdentityMismatch) {
		t.Fatalf("wrong scope: %v", err)
	}
	if _, err := f.store.LoadExact(1, 1, 2); !errors.Is(err, configurationloader.ErrVersionNotPublished) {
		t.Fatalf("draft scope: %v", err)
	}
	wantResponse(t, f.request("DELETE", workspacePath+"/1", "", ""), 409)
	wantResponse(t, f.request("DELETE", configurationPath, "", ""), 204)
	if _, err := f.store.LoadExact(1, 1, 1); !errors.Is(err, configurationloader.ErrSourceNotFound) {
		t.Fatalf("after cascade: %v", err)
	}
	wantResponse(t, f.request("DELETE", workspacePath+"/1", "", ""), 204)
	wantResponse(t, f.request("POST", workspacePath, `{"name":"Replacement"}`, ""), 201)
	replacement := wantResponse(t, f.request("POST", workspacePath+"/2/configurations", `{"name":"Replacement"}`, ""), 201)
	if !strings.Contains(replacement, `"id":2`) {
		t.Fatalf("configuration ID was reused: %s", replacement)
	}
}

func TestConcurrentWritesAndPublicationRollback(t *testing.T) {
	f, _ := createFixture(t)
	seed(t, f)
	const count = 12
	var wait sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, count)
	for i := 0; i < count; i++ {
		wait.Add(1)
		go func() { defer wait.Done(); results <- f.request("POST", versionsPath, "", "") }()
	}
	wait.Wait()
	close(results)
	numbers := make(map[uint32]bool)
	for response := range results {
		var v configurationversion.ConfigurationVersion
		if err := json.Unmarshal([]byte(wantResponse(t, response, 201)), &v); err != nil {
			t.Fatal(err)
		}
		numbers[v.Number] = true
	}
	for i := uint32(1); i <= count; i++ {
		if !numbers[i] {
			t.Fatalf("missing version number %d", i)
		}
	}
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)

	tag := f.request("GET", configurationPath, "", "").Header().Get("ETag")
	a, b := concurrent(func() int { return f.request("PUT", configurationPath, `{"name":"first"}`, tag).Code }, func() int { return f.request("PUT", configurationPath, `{"name":"second"}`, tag).Code })
	if (a != 200 || b != 412) && (a != 412 || b != 200) {
		t.Fatalf("CAS race: %d / %d", a, b)
	}

	a, b = concurrent(func() int {
		return f.request("PUT", versionsPath+"/2/listener", `{"host":"localhost","port":19007}`, "").Code
	}, func() int {
		return f.request("PUT", versionsPath+"/2/listener/timeouts", `{"handshakeSeconds":2,"readSeconds":3,"writeSeconds":4,"idleSeconds":5}`, "").Code
	})
	if a != 200 || b != 200 {
		t.Fatalf("Draft edits: %d / %d", a, b)
	}
	before := wantResponse(t, f.request("GET", versionsPath, "", ""), 200)
	if !strings.Contains(before, `"port":19007`) || !strings.Contains(before, `"idleSeconds":5`) {
		t.Fatal("Draft lost an independent section edit")
	}
	err := inTransaction(context.Background(), f.store, func(tx *sql.Tx) error {
		_, err := tx.Exec(`CREATE TRIGGER reject_publish BEFORE UPDATE ON versions
		  WHEN NEW.state='Published' BEGIN SELECT RAISE(ABORT,'test fault'); END`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	wantResponse(t, f.request("POST", versionsPath+"/2/publish", "", ""), 500)
	if after := wantResponse(t, f.request("GET", versionsPath, "", ""), 200); after != before {
		t.Fatalf("failed Publish changed history: %s", after)
	}
	err = inTransaction(context.Background(), f.store, func(tx *sql.Tx) error { _, err := tx.Exec("DROP TRIGGER reject_publish"); return err })
	if err != nil {
		t.Fatal(err)
	}
	a, b = concurrent(func() int { return f.request("POST", versionsPath+"/2/publish", "", "").Code }, func() int { return f.request("POST", versionsPath+"/3/publish", "", "").Code })
	if a != 200 || b != 200 {
		t.Fatalf("serial publishes: %d / %d", a, b)
	}
	got := wantResponse(t, f.request("GET", versionsPath, "", ""), 200)
	if strings.Count(got, `"state":"Published"`) != 1 || strings.Count(got, `"state":"Archived"`) != 2 {
		t.Fatalf("invalid history: %s", got)
	}
}

func concurrent(a, b func() int) (int, int) {
	first := make(chan int, 1)
	go func() { first <- a() }()
	second := b()
	return <-first, second
}

func TestOpenOwnershipInitializationAndSchemaRejection(t *testing.T) {
	f, path := createFixture(t)
	ctx := context.Background()
	seed(t, f)
	equivalent := filepath.Dir(path) + string(os.PathSeparator) + "." + string(os.PathSeparator) + filepath.Base(path)
	if _, err := Open(ctx, equivalent); err == nil {
		t.Fatal("second owner opened the same file")
	}
	if err := Initialize(ctx, path); err == nil {
		t.Fatal("reinitialization succeeded")
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Initialize(ctx, path); err == nil {
		t.Fatal("reinitialization succeeded after close")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("repeat init changed bytes: %v", err)
	}
	if _, err := Open(ctx, filepath.Join(filepath.Dir(path), "missing.sqlite")); err == nil {
		t.Fatal("missing database opened")
	}
	tooNew := append([]byte(nil), before...)
	tooNew[63] = 2
	newPath := filepath.Join(filepath.Dir(path), "schema.sqlite")
	if err := os.WriteFile(newPath, tooNew, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, newPath); err == nil || !strings.Contains(err.Error(), "schema") {
		t.Fatalf("future schema: %v", err)
	}
	read, err := os.ReadFile(newPath)
	if err != nil || !bytes.Equal(read, tooNew) {
		t.Fatal("future schema changed on rejection")
	}
}

func TestFullIDRangeAndCodecRoundTrip(t *testing.T) {
	f, _ := createFixture(t)
	ctx := context.Background()
	created := time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.FixedZone("test", 5*3600))
	content := configurationversion.ConfigurationVersion{
		ConfigurationID: 1,
		State:           configurationversion.Published,
		Listener: configurationversion.ListenerSettings{
			Host: "localhost", Port: 19901,
			TLS:      configurationversion.TLSSettings{Enabled: true, CertificateRef: "secret/cert", PrivateKeyRef: "secret/key", MinVersion: "1.3"},
			Timeouts: configurationversion.TimeoutSettings{HandshakeSeconds: 7, ReadSeconds: 8, WriteSeconds: 9, IdleSeconds: 10},
		},
		Authentication: configurationversion.AuthenticationSettings{Enabled: true, Providers: []configurationversion.AuthenticationProvider{
			{Name: "p", Type: configurationversion.AuthenticationProviderJWT, Enabled: true, Priority: 1,
				JWT: &configurationversion.JWTSettings{SigningKeys: []configurationversion.JWTSigningKey{{Name: "key", SecretRef: "secret/jwt"}},
					AllowedAlgorithms: []configurationversion.JWTAlgorithm{configurationversion.HS256}, AllowedAudiences: []string{},
					RequiredClaims: []configurationversion.JWTRequiredClaim{}}},
		}},
		Routing:   &configurationversion.RoutingSettings{Routes: []configurationversion.Route{}, DefaultHandlerRef: "legacy"},
		CreatedAt: created, UpdatedAt: created,
	}
	seed(t, f)
	if err := inTransaction(ctx, f.store, func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE counters SET last_id=? WHERE kind='version'", key(math.MaxUint64-1))
		if err != nil {
			return err
		}
		out, err := f.store.repositories(ctx, tx).versions.Create(content)
		if err != nil {
			return err
		}
		content = out
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if content.ID != math.MaxUint64 {
		t.Fatalf("published version ID: %d", content.ID)
	}
	got, err := f.store.LoadExact(1, 1, content.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, _ := json.Marshal(content)
	gotBytes, _ := json.Marshal(got.ConfigurationVersion)
	if !bytes.Equal(wantBytes, gotBytes) || !reflect.DeepEqual(content.Authentication, got.ConfigurationVersion.Authentication) || !reflect.DeepEqual(content.Routing, got.ConfigurationVersion.Routing) {
		t.Fatalf("codec changed %s into %s", wantBytes, gotBytes)
	}
	got.ConfigurationVersion.Authentication.Providers[0].JWT.SigningKeys[0].SecretRef = "changed"
	again, err := f.store.LoadExact(1, 1, content.ID)
	if err != nil || again.ConfigurationVersion.Authentication.Providers[0].JWT.SigningKeys[0].SecretRef != "secret/jwt" {
		t.Fatalf("source aliasing: %v", err)
	}
	wantResponse(t, f.request("POST", versionsPath, "", ""), 500)
	if err := inTransaction(ctx, f.store, func(tx *sql.Tx) error {
		var counter uint32
		if err := tx.QueryRow("SELECT last_number FROM configurations WHERE id=?", key(1)).Scan(&counter); err != nil {
			return err
		}
		if counter != 1 {
			return fmt.Errorf("failed create consumed version number: %d", counter)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
