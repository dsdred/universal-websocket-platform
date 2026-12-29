package configurationversion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

const sampleHandlerJSON = `{
  "handlers": [{"id":"inventory","type":"http-request-reply","httpRequestReply":{
    "url":"https://upstream.example.test/inventory","method":"GET","query":[
      {"name":"warehouse","value":"data + test"}, {"name":"First","value":"\uD83D\uDE00"}
    ], "auth":{"mode":"basic","secretRef":"outbound/inventory"}}}],
  "routing":{"routes":[],"defaultHandlerRef":"inventory"}
}`

func sampleHandlerPair(t *testing.T) MessageHandlerSettings {
	t.Helper()
	var pair MessageHandlerSettings
	if err := decodeHandlerAuthoringJSON([]byte(sampleHandlerJSON), &pair); err != nil {
		t.Fatal(err)
	}
	return pair
}

func TestMessageHandlerPairValidation(t *testing.T) {
	tests := map[string]func(*MessageHandlerSettings){
		"unknown type":      func(pair *MessageHandlerSettings) { pair.Handlers[0].Type = "open" },
		"wrong variant":     func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply = nil },
		"duplicate ID":      func(pair *MessageHandlerSettings) { pair.Handlers = append(pair.Handlers, pair.Handlers[0]) },
		"reserved ID":       func(pair *MessageHandlerSettings) { pair.Handlers[0].ID = " legacy " },
		"ref missing":       func(pair *MessageHandlerSettings) { pair.Routing.DefaultHandlerRef = "other" },
		"unused definition": func(pair *MessageHandlerSettings) { pair.Routing.DefaultHandlerRef = "" },
		"nil routing":       func(pair *MessageHandlerSettings) { pair.Routing = nil },
		"HTTP URL":          func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.URL = "http://host/" },
		"query in URL":      func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.URL += "?q=1" },
		"dot segment":       func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.URL += "/../x" },
		"encoded path":      func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.URL += "/%20" },
		"wrong method":      func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Method = "DELETE" },
		"POST query":        func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Method = "POST" },
		"GET Content-Type": func(pair *MessageHandlerSettings) {
			pair.Handlers[0].HTTPRequestReply.ContentType = "text/plain; charset=utf-8"
		},
		"query starts with digit": func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Query[0].Name = "1" },
		"query name too long": func(pair *MessageHandlerSettings) {
			pair.Handlers[0].HTTPRequestReply.Query[0].Name = strings.Repeat("x", 65)
		},
		"duplicate query name": func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Query[0].Name = "First" },
		"query control char":   func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Query[0].Value = "\n" },
		"query UTF-8 bytes overflow": func(pair *MessageHandlerSettings) {
			pair.Handlers[0].HTTPRequestReply.Query[0].Value = strings.Repeat("x", 257)
		},
		"explicit zero timeout": func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.TimeoutMS = new(uint32) },
		"wrong auth":            func(pair *MessageHandlerSettings) { pair.Handlers[0].HTTPRequestReply.Auth.Mode = "bearer" },
	}
	for name, invalidate := range tests {
		t.Run(name, func(t *testing.T) {
			pair := sampleHandlerPair(t)
			invalidate(&pair)
			if _, _, err := NormalizeMessageHandlers(pair.Handlers, pair.Routing); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}

	pair := sampleHandlerPair(t)
	pair.Routing.Routes = []Route{{ID: "disabled", HandlerRef: "missing", Priority: 10,
		Matchers: []Matcher{{Type: MatcherTypeMessageType, Value: "binary"}}}}
	handlers, _, err := NormalizeMessageHandlers(pair.Handlers, pair.Routing)
	if err != nil {
		t.Fatal(err)
	}
	settings := handlers[0].HTTPRequestReply
	canonical, err := CanonicalHandlerEndpoint(settings.URL, settings.Query)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := canonical.String(), "https://upstream.example.test:443/inventory?First=%F0%9F%98%80&warehouse=data%20%2B%20test"; got != want {
		t.Fatalf("canonical target %s, want %s", got, want)
	}
	if settings.Query[0].Name != "First" || settings.TimeoutMS == nil || *settings.TimeoutMS != 3000 {
		t.Fatal("missing canonical order or default timeout")
	}
	pair.Routing.Routes[0].Enabled = true
	if _, _, err := NormalizeMessageHandlers(pair.Handlers, pair.Routing); err == nil {
		t.Fatal("enabled route resolved an undeclared Handler")
	}
}

func TestMessageHandlerDecoderRejectsAmbiguousJSON(t *testing.T) {
	for name, value := range map[string]string{
		"null root":               "null",
		"duplicate root":          `{"handlers":[],"handlers":[]}`,
		"duplicate variant":       strings.Replace(sampleHandlerJSON, `"url":`, `"url":"https://another.test/", "u\u0072l":`, 1),
		"unknown field":           strings.Replace(sampleHandlerJSON, `"url":`, `"password":"secret", "url":`, 1),
		"case alias":              strings.Replace(sampleHandlerJSON, `"url":`, `"Url":`, 1),
		"unpaired high surrogate": strings.Replace(sampleHandlerJSON, `\uD83D\uDE00`, `\uD83D`, 1),
		"unpaired low surrogate":  strings.Replace(sampleHandlerJSON, `\uD83D\uDE00`, `\uDE00`, 1),
		"invalid UTF-8":           strings.Replace(sampleHandlerJSON, "data + test", "\xff", 1),
		"trailing value":          sampleHandlerJSON + " {}",
	} {
		t.Run(name, func(t *testing.T) {
			if err := decodeHandlerAuthoringJSON([]byte(value), new(MessageHandlerSettings)); err == nil {
				t.Fatal("invalid body accepted")
			}
		})
	}
}

func TestMessageHandlerAtomicUpdateAndDetachedCopy(t *testing.T) {
	ctx := context.Background()
	repository := NewMemoryConfigurationVersionRepository()
	service := NewService(repository, configurationCheckerStub{exists: true}, time.Now)
	draft, err := service.Create(ctx, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	pair := sampleHandlerPair(t)
	output, err := service.UpdateMessageHandlers(ctx, 1, 1, draft.ID, pair)
	if err != nil {
		t.Fatal(err)
	}
	pair.Handlers[0].HTTPRequestReply.Query[0].Value = "input mutation"
	output.Handlers[0].HTTPRequestReply.Auth.SecretRef = "output mutation"
	output.Routing.DefaultHandlerRef = "output mutation"
	accepted, err := service.ReadMessageHandlers(ctx, 1, 1, draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	settings := accepted.Handlers[0].HTTPRequestReply
	if settings.Query[1].Value != "data + test" || settings.Auth.SecretRef != "outbound/inventory" || accepted.Routing.DefaultHandlerRef != "inventory" {
		t.Fatal("input or result alias changed persisted pair")
	}
	unresolved := &RoutingSettings{DefaultHandlerRef: "inventory"}
	if _, err := service.UpdateMessageHandlers(ctx, 1, 1, draft.ID, MessageHandlerSettings{Routing: unresolved}); err == nil {
		t.Fatal("cleared a declaration while an active ref still selected it")
	}
	if _, err := service.UpdateRouting(ctx, 1, 1, draft.ID, &RoutingSettings{DefaultHandlerRef: "missing"}); err == nil {
		t.Fatal("standalone Routing permitted an unresolved ref in the pair")
	}
	if _, err := service.CreateFromVersion(ctx, 1, 1, draft.ID); !errors.Is(err, ErrConfigurationVersionNotFound) {
		t.Fatalf("Draft source accepted: %v", err)
	}
	published, err := service.Publish(ctx, 1, 1, draft.ID)
	if err != nil || published.State != Published || len(published.Handlers) != 1 {
		t.Fatalf("Publish() state=%s handlers=%d err=%v", published.State, len(published.Handlers), err)
	}

	source, err := repository.Get(draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateFromVersion(ctx, 1, 2, source.ID); !errors.Is(err, ErrConfigurationVersionNotFound) {
		t.Fatalf("cross-scope source accepted: %v", err)
	}
	for _, sourceState := range []VersionState{Published, Archived} {
		created, err := service.CreateFromVersion(ctx, 1, 1, source.ID)
		if err != nil {
			t.Fatal(err)
		}
		if created.ID == source.ID || created.Number <= source.Number || created.State != Draft ||
			!reflect.DeepEqual(created.Handlers, source.Handlers) || !reflect.DeepEqual(created.Routing, source.Routing) {
			t.Fatalf("invalid copy from %s", sourceState)
		}
		created.Handlers[0].HTTPRequestReply.Query[1].Value = "outside mutation"
		cloned, err := repository.Get(created.ID)
		if err != nil || !reflect.DeepEqual(cloned.Handlers, source.Handlers) {
			t.Fatalf("copy alias changed stored Draft after %s: %v", sourceState, err)
		}
		if _, err := service.Archive(ctx, 1, 1, source.ID); sourceState == Published && err != nil {
			t.Fatal(err)
		}
	}
}

type handlerBarrierRepository struct {
	ConfigurationVersionRepository
	entered chan struct{}
	release chan struct{}
	paused  bool
}

func (r *handlerBarrierRepository) pauseFirstRead() {
	if !r.paused {
		r.paused = true
		close(r.entered)
		<-r.release
	}
}

func (r *handlerBarrierRepository) Get(id uint64) (ConfigurationVersion, error) {
	r.pauseFirstRead()
	return r.ConfigurationVersionRepository.Get(id)
}

func (r *handlerBarrierRepository) GetForConfiguration(configurationID, id uint64) (ConfigurationVersion, error) {
	r.pauseFirstRead()
	return r.ConfigurationVersionRepository.GetForConfiguration(configurationID, id)
}

func TestMessageHandlerSaveAndLegacyPublishSerialize(t *testing.T) {
	for _, saveFirst := range []bool{false, true} {
		t.Run(fmt.Sprint("save first ", saveFirst), func(t *testing.T) {
			ctx := context.Background()
			repository := &handlerBarrierRepository{
				ConfigurationVersionRepository: NewMemoryConfigurationVersionRepository(),
				entered:                        make(chan struct{}), release: make(chan struct{}),
			}
			service := NewService(repository, configurationCheckerStub{exists: true}, time.Now)
			draft, err := service.Create(ctx, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			pair := sampleHandlerPair(t)
			results := make(chan error, 2)
			save := func() {
				_, err := service.UpdateMessageHandlers(ctx, 1, 1, draft.ID, pair)
				results <- err
			}
			publish := func() {
				_, err := service.Publish(ctx, 1, 1, draft.ID)
				results <- err
			}
			if saveFirst {
				go save()
			} else {
				go publish()
			}
			<-repository.entered
			if saveFirst {
				go publish()
			} else {
				go save()
			}
			close(repository.release)
			first, second := <-results, <-results
			stored, err := repository.Get(draft.ID)
			if err != nil {
				t.Fatal(err)
			}
			if saveFirst {
				if first != nil || second != nil {
					t.Fatalf("Save then Publish = %v, %v", first, second)
				}
				if stored.State != Published || len(stored.Handlers) != 1 || stored.Routing == nil || stored.Routing.DefaultHandlerRef != "inventory" {
					t.Fatal("Save then Publish did not keep one complete pair")
				}
				return
			}
			if !(first == nil && errors.Is(second, ErrVersionNotEditable) || second == nil && errors.Is(first, ErrVersionNotEditable)) {
				t.Fatalf("Publish then Save = %v, %v", first, second)
			}
			if stored.State != Published || len(stored.Handlers) != 0 || stored.Routing != nil {
				t.Fatal("Publish did not win with the legacy pair")
			}
		})
	}
}

func TestOperatorMessageHandlerAuthoringAndRedaction(t *testing.T) {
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
	base := newTestRouter(t, true)
	assertStatus(t, performRequest(base, "GET", authoring), http.StatusUnauthorized)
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
	assertStatus(t, request("PUT", authoring, sampleHandlerJSON, origin, "", nil), 401)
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

	assertStatus(t, request("POST", dir, "{}", origin, credential.CSRF, cookies[1]), 201)
	assertStatus(t, request("PUT", authoring, sampleHandlerJSON, "http://untrusted.invalid", credential.CSRF, cookies[1]), 403)
	assertStatus(t, request("PUT", authoring, sampleHandlerJSON, origin, credential.CSRF, cookies[1]), 200)
	assertStatus(t, request("PUT", authoring, "{}", origin, credential.CSRF, cookies[1]), 400)
	assertStatus(t, request("PUT", authoring, `{"handlers":null,"routing":null}`, origin, credential.CSRF, cookies[1]), 400)
	exact := request("GET", authoring, "", "", "", cookies[1])
	assertStatus(t, exact, 200)
	if exact.Header().Get("Cache-Control") != "no-store" || !strings.Contains(exact.Body.String(), "outbound/inventory") {
		t.Fatal("protected authoring projection lacks expected policy or ref")
	}
	generic := request("GET", dir, "", "", "", cookies[1])
	assertStatus(t, generic, 200)
	if !strings.Contains(generic.Body.String(), `"handlerSummary":{"type":"http-request-reply","count":1}`) {
		t.Fatal("missing generic safe summary")
	}
	for _, undisclosed := range []string{"upstream.example.test", "warehouse", "outbound/inventory", "httpRequestReply"} {
		if strings.Contains(generic.Body.String(), undisclosed) {
			t.Fatalf("generic response disclosed metadata %q", undisclosed)
		}
	}
	assertStatus(t, request("POST", dir, `{"sourceVersionId":1}`, origin, credential.CSRF, cookies[1]), 404)
	published := request("POST", dir+"/1/publish", "", origin, credential.CSRF, cookies[1])
	assertStatus(t, published, 200)
	for _, undisclosed := range []string{"upstream.example.test", "warehouse", "outbound/inventory", "httpRequestReply"} {
		if strings.Contains(published.Body.String(), undisclosed) {
			t.Fatalf("publish response disclosed metadata %q", undisclosed)
		}
	}
}
