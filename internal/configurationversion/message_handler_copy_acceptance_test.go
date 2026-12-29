package configurationversion

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
	"github.com/go-chi/chi/v5"
)

func TestOperatorMessageHandlerCopyAcceptance(t *testing.T) {
	dir := "/api/v1/workspaces/1/configurations/1/versions"
	authoring := dir + "/1/message-handlers"
	origin := "http://127.0.0.1:8080"
	profile, err := operatorsecurity.NewProfile("127.0.0.1:8080", origin)
	if err != nil {
		t.Fatal(err)
	}
	password := "local authoring fixture password"
	hash, err := operatorsecurity.HashPassword([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	gate, err := operatorsecurity.New(profile, hash, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	configurationRepository := configuration.NewMemoryConfigurationRepository()
	for i, name := range []string{"Source configuration", "Other configuration"} {
		created, err := configurationRepository.Create(configuration.Configuration{WorkspaceID: 1, Name: name})
		if err != nil || created.ID != uint64(i+1) {
			t.Fatal("create two synthetic scoped configurations")
		}
	}
	service := NewService(NewMemoryConfigurationVersionRepository(), configurationRepository, time.Now)
	base := chi.NewRouter()
	NewHandler(service).RegisterRoutes(base)
	request := func(method, path, body, requestOrigin, csrf string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		if requestOrigin != "" {
			r.Header.Set("Origin", requestOrigin)
		}
		if csrf != "" {
			r.Header.Set("X-UWP-CSRF", csrf)
		}
		if path == "/login" && method == "POST" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		gate.Protect(base).ServeHTTP(w, r)
		return w
	}
	assertNoStore := func(w *httptest.ResponseRecorder) {
		t.Helper()
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control = %q, want no-store", w.Header().Get("Cache-Control"))
		}
	}
	assertGeneric201 := func(w *httptest.ResponseRecorder) {
		t.Helper()
		for _, undisclosed := range []string{
			"upstream.example.test", "warehouse", "First", "data + test",
			"outbound/inventory", "httpRequestReply", "handlers", `"error"`,
		} {
			if strings.Contains(w.Body.String(), undisclosed) {
				t.Fatalf("generic response disclosed metadata %q", undisclosed)
			}
		}
	}

	for _, call := range []struct{ method, path, body string }{
		{"GET", authoring, ""},
		{"PUT", authoring, sampleHandlerJSON},
		{"POST", dir, `{"sourceVersionId":1}`},
	} {
		unauthenticated := request(call.method, call.path, call.body, "", "", nil)
		assertStatus(t, unauthenticated, http.StatusUnauthorized)
		assertNoStore(unauthenticated)
	}

	login := request("GET", "/login", "", "", "", nil)
	assertStatus(t, login, 200)
	challenge := regexp.MustCompile(`name="csrf" value="([A-Za-z0-9_-]+)"`).FindStringSubmatch(login.Body.String())
	if len(challenge) != 2 || len(login.Result().Cookies()) != 1 {
		t.Fatal("missing login challenge")
	}
	form := url.Values{"password": {password}, "csrf": {challenge[1]}}
	login = request("POST", "/login", form.Encode(), origin, "", login.Result().Cookies()[0])
	assertStatus(t, login, 303)
	cookies := login.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatal("missing login session")
	}
	session := request("GET", "/api/v1/operator/session", "", "", "", cookies[1])
	assertStatus(t, session, 200)
	var credential struct{ CSRF string }
	decodeResponse(t, session, &credential)

	legacy := request("POST", dir, "{}", origin, credential.CSRF, cookies[1])
	assertStatus(t, legacy, 201)
	assertNoStore(legacy)
	assertGeneric201(legacy)

	validPut := request("PUT", authoring, sampleHandlerJSON, origin, credential.CSRF, cookies[1])
	assertStatus(t, validPut, 200)
	assertNoStore(validPut)
	invalidPut := request("PUT", authoring, "{}", origin, credential.CSRF, cookies[1])
	assertStatus(t, invalidPut, 400)
	assertNoStore(invalidPut)
	exact := request("GET", authoring, "", "", "", cookies[1])
	assertStatus(t, exact, 200)
	assertNoStore(exact)
	if !strings.Contains(exact.Body.String(), "outbound/inventory") {
		t.Fatal("protected authoring projection lacks expected policy or ref")
	}
	invalidGet := request("GET", dir+"/999/message-handlers", "", "", "", cookies[1])
	assertStatus(t, invalidGet, http.StatusNotFound)
	assertNoStore(invalidGet)

	draftCopy := request("POST", dir, `{"sourceVersionId":1}`, origin, credential.CSRF, cookies[1])
	assertStatus(t, draftCopy, http.StatusNotFound)
	assertNoStore(draftCopy)
	malformed := request("POST", dir, `{"sourceVersionId":`, origin, credential.CSRF, cookies[1])
	assertStatus(t, malformed, http.StatusBadRequest)
	assertNoStore(malformed)

	published := request("POST", dir+"/1/publish", "", origin, credential.CSRF, cookies[1])
	assertStatus(t, published, 200)
	sourceView := request("GET", authoring, "", "", "", cookies[1])
	assertStatus(t, sourceView, 200)
	assertNoStore(sourceView)
	sourceBody := sourceView.Body.String()

	type versionProjection struct {
		ID              uint64 `json:"id"`
		ConfigurationID uint64 `json:"configurationId"`
		Number          uint32 `json:"number"`
		State           string `json:"state"`
		HandlerSummary  *struct {
			Type  string `json:"type"`
			Count int    `json:"count"`
		} `json:"handlerSummary"`
	}
	assertCopy := func(w *httptest.ResponseRecorder, seen uint64) versionProjection {
		t.Helper()
		assertStatus(t, w, 201)
		assertNoStore(w)
		assertGeneric201(w)
		if !strings.Contains(w.Body.String(), `"handlerSummary":{"type":"http-request-reply","count":1}`) {
			t.Fatal("missing generic safe summary")
		}
		var projection versionProjection
		decodeResponse(t, w, &projection)
		if projection.ID == 0 || projection.ID == 1 || projection.ID == seen || projection.Number == 0 || projection.Number == 1 ||
			projection.ConfigurationID != 1 || projection.State != "Draft" || projection.HandlerSummary == nil ||
			projection.HandlerSummary.Type != "http-request-reply" || projection.HandlerSummary.Count != 1 {
			t.Fatal("invalid copy projection")
		}
		copied := request("GET", fmt.Sprintf("%s/%d/message-handlers", dir, projection.ID), "", "", "", cookies[1])
		assertStatus(t, copied, 200)
		assertNoStore(copied)
		if copied.Body.String() != sourceBody {
			t.Fatal("copied authoring projection differs from source")
		}
		return projection
	}

	publishedCopy := assertCopy(request("POST", dir, `{"sourceVersionId":1}`, origin, credential.CSRF, cookies[1]), 0)
	assertStatus(t, request("POST", fmt.Sprintf("%s/%d/publish", dir, publishedCopy.ID), "", origin, credential.CSRF, cookies[1]), 200)
	listed := request("GET", dir, "", "", "", cookies[1])
	assertStatus(t, listed, 200)
	if !strings.Contains(listed.Body.String(), `"state":"Archived"`) {
		t.Fatal("invalid copy projection")
	}
	archivedCopy := assertCopy(request("POST", dir, `{"sourceVersionId":1}`, origin, credential.CSRF, cookies[1]), publishedCopy.ID)
	sourceAgain := request("GET", authoring, "", "", "", cookies[1])
	assertStatus(t, sourceAgain, 200)
	assertNoStore(sourceAgain)
	if sourceAgain.Body.String() != sourceBody {
		t.Fatal("copy changed the source pair")
	}
	if archivedCopy.Number == publishedCopy.Number {
		t.Fatal("invalid copy projection")
	}

	before := request("GET", dir, "", "", "", cookies[1])
	assertStatus(t, before, 200)
	targetBefore := request("GET", "/api/v1/workspaces/1/configurations/2/versions", "", "", "", cookies[1])
	assertStatus(t, targetBefore, 200)
	cross := request("POST", "/api/v1/workspaces/1/configurations/2/versions", `{"sourceVersionId":1}`, origin, credential.CSRF, cookies[1])
	assertStatus(t, cross, http.StatusNotFound)
	assertNoStore(cross)
	after := request("GET", dir, "", "", "", cookies[1])
	assertStatus(t, after, 200)
	targetAfter := request("GET", "/api/v1/workspaces/1/configurations/2/versions", "", "", "", cookies[1])
	assertStatus(t, targetAfter, 200)
	if before.Body.String() != after.Body.String() || targetBefore.Body.String() != targetAfter.Body.String() {
		t.Fatal("cross-scope copy rejection created a Draft")
	}
}

func TestMessageHandlerCopyAndArchiveRace(t *testing.T) {
	for _, copyFirst := range []bool{true, false} {
		t.Run(fmt.Sprint("copy first ", copyFirst), func(t *testing.T) {
			ctx := context.Background()
			var clock atomic.Int64
			now := func() time.Time {
				return time.Unix(1_700_000_000, clock.Add(1)).UTC()
			}
			base := NewMemoryConfigurationVersionRepository()
			service := NewService(base, configurationCheckerStub{exists: true}, now)
			created, err := service.Create(ctx, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			defaultListener := created.Listener
			if _, err := service.UpdateListener(ctx, 1, 1, created.ID, ListenerSettings{Host: "copy-listener.example.test", Port: 9443}); err != nil {
				t.Fatal(err)
			}
			if _, err := service.UpdateAuthentication(ctx, 1, 1, created.ID, AuthenticationSettings{
				Enabled: true,
				Providers: []AuthenticationProvider{{
					Name: "inbound-basic", Type: AuthenticationProviderBasic, Enabled: true, Priority: 1,
					Basic: &BasicSettings{Realm: "Copy Realm", SecretRef: "inbound/basic/opaque"},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			pair := sampleHandlerPair(t)
			pair.Routing.Routes = []Route{{
				ID: "inventory-route", Enabled: true, Priority: 10, HandlerRef: "inventory",
				Matchers: []Matcher{{Type: MatcherTypeMessageType, Value: "binary"}},
			}}
			if _, err := service.UpdateMessageHandlers(ctx, 1, 1, created.ID, pair); err != nil {
				t.Fatal(err)
			}
			published, err := service.Publish(ctx, 1, 1, created.ID)
			if err != nil || published.State != Published {
				t.Fatalf("Publish() state=%s err=%v", published.State, err)
			}
			snapshot, err := base.Get(created.ID)
			if err != nil {
				t.Fatal(err)
			}
			wantListener := snapshot.Listener
			wantAuth := cloneAuthenticationSettings(snapshot.Authentication)
			wantRouting := cloneRoutingSettings(snapshot.Routing)
			wantHandlers := CloneHandlerDefinitions(snapshot.Handlers)
			if wantListener == defaultListener || wantListener.Host == "" || wantListener.Port == 0 {
				t.Fatal("listener remained default")
			}
			if len(wantAuth.Providers) != 1 || wantAuth.Providers[0].Basic == nil || wantAuth.Providers[0].Basic.SecretRef != "inbound/basic/opaque" || wantAuth.Providers[0].Basic.Realm != "Copy Realm" {
				t.Fatal("missing opaque inbound authentication ref")
			}
			if wantRouting == nil || len(wantRouting.Routes) != 1 || len(wantHandlers) != 1 {
				t.Fatal("invalid raced copy")
			}

			repository := &handlerBarrierRepository{
				ConfigurationVersionRepository: base,
				entered:                        make(chan struct{}),
				release:                        make(chan struct{}),
			}
			var stop sync.Once
			release := func() { stop.Do(func() { close(repository.release) }) }
			t.Cleanup(release)
			raced := NewService(repository, configurationCheckerStub{exists: true}, now)
			type raceOutcome struct {
				name    string
				version ConfigurationVersion
				err     error
			}
			results := make(chan raceOutcome, 2)
			copyVersion := func() {
				version, copyErr := raced.CreateFromVersion(ctx, 1, 1, snapshot.ID)
				results <- raceOutcome{name: "copy", version: version, err: copyErr}
			}
			archiveVersion := func() {
				version, archiveErr := raced.Archive(ctx, 1, 1, snapshot.ID)
				results <- raceOutcome{name: "archive", version: version, err: archiveErr}
			}
			if copyFirst {
				go copyVersion()
			} else {
				go archiveVersion()
			}
			select {
			case <-repository.entered:
			case <-time.After(5 * time.Second):
				t.Fatal("first operation did not reach barrier")
			}
			if copyFirst {
				go archiveVersion()
			} else {
				go copyVersion()
			}
			release()
			var first, second raceOutcome
			select {
			case first = <-results:
			case <-time.After(5 * time.Second):
				t.Fatal("first race operation did not finish")
			}
			select {
			case second = <-results:
			case <-time.After(5 * time.Second):
				t.Fatal("second race operation did not finish")
			}
			outcomes := map[string]raceOutcome{first.name: first, second.name: second}
			copied, copyOK := outcomes["copy"]
			archived, archiveOK := outcomes["archive"]
			if !copyOK || !archiveOK || copied.err != nil || archived.err != nil {
				t.Fatalf("CreateFromVersion and Archive = %v, %v", copied.err, archived.err)
			}
			draft := copied.version
			if draft.ID == snapshot.ID || draft.Number <= snapshot.Number || draft.CreatedAt.Equal(snapshot.CreatedAt) ||
				draft.State != Draft || draft.ConfigurationID != snapshot.ConfigurationID ||
				!reflect.DeepEqual(draft.Listener, wantListener) || !reflect.DeepEqual(draft.Authentication, wantAuth) ||
				!reflect.DeepEqual(draft.Routing, wantRouting) || !reflect.DeepEqual(draft.Handlers, wantHandlers) {
				t.Fatal("invalid raced copy")
			}
			if archived.version.ID != snapshot.ID || archived.version.State != Archived {
				t.Fatal("archived source identity changed")
			}

			draft.Authentication.Providers[0].Basic.Realm = "mutated returned realm"
			draft.Handlers[0].HTTPRequestReply.Query[0].Value = "mutated returned query"
			draft.Routing.Routes[0].HandlerRef = "mutated-returned-route"
			retrieved, err := base.Get(copied.version.ID)
			if err != nil {
				t.Fatal(err)
			}
			retrieved.Authentication.Providers[0].Basic.Realm = "mutated clone realm"
			retrieved.Handlers[0].HTTPRequestReply.Query[0].Value = "mutated clone query"
			retrieved.Routing.Routes[0].HandlerRef = "mutated-clone-route"

			storedSource, err := base.Get(snapshot.ID)
			if err != nil {
				t.Fatal(err)
			}
			storedDraft, err := base.Get(copied.version.ID)
			if err != nil {
				t.Fatal(err)
			}
			if storedSource.ID != snapshot.ID || storedSource.ConfigurationID != snapshot.ConfigurationID ||
				storedSource.Number != snapshot.Number || !storedSource.CreatedAt.Equal(snapshot.CreatedAt) || storedSource.State != Archived {
				t.Fatal("archived source identity changed")
			}
			for _, stored := range []ConfigurationVersion{storedSource, storedDraft} {
				if !reflect.DeepEqual(stored.Listener, wantListener) || !reflect.DeepEqual(stored.Authentication, wantAuth) ||
					!reflect.DeepEqual(stored.Routing, wantRouting) || !reflect.DeepEqual(stored.Handlers, wantHandlers) {
					t.Fatal("copy alias changed stored source or Draft")
				}
			}
			if storedDraft.ID == snapshot.ID || storedDraft.Number <= snapshot.Number || storedDraft.CreatedAt.Equal(snapshot.CreatedAt) || storedDraft.State != Draft {
				t.Fatal("invalid raced copy")
			}
		})
	}
}
