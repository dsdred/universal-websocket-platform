package operatorsecurity

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testOrigin = "http://127.0.0.1:8080"
const testPassword = "locally generated test passphrase"

func testGate(t *testing.T, origin string) (*Gate, *bytes.Buffer) {
	t.Helper()
	prof, err := NewProfile("127.0.0.1:8080", origin)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := HashPassword([]byte(testPassword))
	if err != nil {
		t.Fatal(err)
	}
	var events bytes.Buffer
	g, err := New(prof, hash, slog.New(slog.NewTextHandler(&events, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return g, &events
}

func send(h http.Handler, method, target, origin, csrf string, body io.Reader, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, body)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if csrf != "" {
		r.Header.Set("X-UWP-CSRF", csrf)
	}
	if body != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func newLogin(t *testing.T, h http.Handler, origin string) (*http.Cookie, string) {
	t.Helper()
	w := send(h, "GET", origin+"/login", "", "", nil)
	match := regexp.MustCompile(`name="csrf" value="([A-Za-z0-9_-]+)"`).FindStringSubmatch(w.Body.String())
	if w.Code != 200 || len(w.Result().Cookies()) != 1 || len(match) != 2 {
		t.Fatalf("login form: %d %s", w.Code, w.Body.String())
	}
	return w.Result().Cookies()[0], match[1]
}

func signIn(t *testing.T, h http.Handler, origin string, previous ...*http.Cookie) *http.Cookie {
	t.Helper()
	pre, token := newLogin(t, h, origin)
	body := url.Values{"password": {testPassword}, "csrf": {token}}.Encode()
	result := send(h, "POST", origin+"/login", origin, "", strings.NewReader(body), append(previous, pre)...)
	cookies := result.Result().Cookies()
	if result.Code != 303 || result.Header().Get("Location") != "/dashboard" || len(cookies) != 2 {
		t.Fatalf("login result: %d %s", result.Code, result.Body.String())
	}
	return cookies[1]
}

func TestAllRoutesDefaultDeny(t *testing.T) {
	gate, events := testGate(t, testOrigin)
	count := 0
	h := gate.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFromContext(r.Context())
		if !ok || p.ID != "operator" {
			t.Fatal("missing principal")
		}
		count++
		w.WriteHeader(202)
	}))
	id := signIn(t, h, testOrigin)
	entry, ok, _ := gate.sessions.authorize(id.Value, "", false, gate.now())
	if !ok {
		t.Fatal("sign-in failed")
	}
	w := "/api/v1/workspaces"
	c := w + "/1/configurations"
	v := c + "/1/versions"
	routes := []struct{ method, path string }{
		{"GET", w}, {"POST", w}, {"GET", w + "/1"}, {"PUT", w + "/1"}, {"DELETE", w + "/1"},
		{"GET", c}, {"POST", c}, {"GET", c + "/1"}, {"PUT", c + "/1"}, {"DELETE", c + "/1"},
		{"GET", v}, {"POST", v}, {"POST", v + "/1/publish"}, {"POST", v + "/1/archive"},
		{"PUT", v + "/1/listener"}, {"PUT", v + "/1/listener/tls"}, {"PUT", v + "/1/listener/timeouts"},
		{"PUT", v + "/1/authentication"}, {"PUT", v + "/1/routing"}, {"GET", "/future-admin-route"},
		{"GET", "/configuration-studio/branding/viking-128.png"},
	}
	for _, route := range routes {
		t.Run(route.method+route.path, func(t *testing.T) {
			target := testOrigin + route.path
			before := count
			refused := send(h, route.method, target, testOrigin, entry.csrf, nil)
			if refused.Code != 401 || count != before || refused.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("uncredentialed status=%d calls=%d", refused.Code, count)
			}
			if route.method != "GET" {
				for _, origin := range []string{"", "https://untrusted.invalid"} {
					if got := send(h, route.method, target, origin, entry.csrf, nil, id); got.Code != 403 || count != before {
						t.Fatal("origin policy did not stop write")
					}
				}
				if got := send(h, route.method, target, testOrigin, "", nil, id); got.Code != 403 || count != before {
					t.Fatal("CSRF policy did not stop write")
				}
			}
			if got := send(h, route.method, target, testOrigin, entry.csrf, nil, id); got.Code != 202 || count != before+1 {
				t.Fatalf("authenticated status=%d calls=%d", got.Code, count)
			}
		})
	}
	if strings.Contains(events.String(), testPassword) || strings.Contains(events.String(), id.Value) || strings.Contains(events.String(), entry.csrf) {
		t.Fatal("operator secret logged")
	}
}

func TestExactPublicRoutesAndBrowserHeaders(t *testing.T) {
	gate, _ := testGate(t, testOrigin)
	h := gate.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(202) }))
	for _, item := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/health", 202}, {"HEAD", "/health", 401}, {"OPTIONS", "/health", 401}, {"GET", "/health/", 401},
		{"GET", "/login/", 401}, {"GET", "/configuration-studio/control.css", 202}, {"GET", "/configuration-studio/operator.js", 401},
		{"GET", "/", 303}, {"GET", "/dashboard", 303},
	} {
		r := send(h, item.method, testOrigin+item.path, "", "", nil)
		if r.Code != item.status {
			t.Errorf("%s %s: %d", item.method, item.path, r.Code)
		}
		for _, field := range []string{"Content-Security-Policy", "X-Frame-Options", "X-Content-Type-Options", "Referrer-Policy", "Cache-Control"} {
			if r.Header().Get(field) == "" {
				t.Error("missing", field)
			}
		}
	}
	if r := send(h, "GET", testOrigin+"/login", "", "", nil); r.Code != 200 || r.Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal("login form must preserve same-origin navigation metadata")
	}
	if r := send(h, "GET", "http://unexpected.invalid/login", "", "", nil); r.Code != 403 {
		t.Fatalf("bad host: %d", r.Code)
	}
	r := httptest.NewRequest("GET", testOrigin+"/future-admin-route", nil)
	r.Header.Set("X-Forwarded-User", "operator")
	r.Header.Set("X-Forwarded-Host", "127.0.0.1:8080")
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("forwarded headers affected authentication")
	}
}

func TestSessionRotationExpiryLogoutAndRestart(t *testing.T) {
	const secureOrigin = "https://control.example.test"
	gate, _ := testGate(t, secureOrigin)
	now := time.Now()
	gate.now = func() time.Time { return now }
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	h := gate.Protect(next)
	id := signIn(t, h, secureOrigin)
	if id.Name != "__Host-uwp-operator" || !id.Secure || !id.HttpOnly || id.Path != "/" || id.Domain != "" || id.SameSite != http.SameSiteStrictMode {
		t.Fatal("bad HTTPS cookie attributes")
	}
	second := signIn(t, h, secureOrigin, id)
	state := secureOrigin + "/api/v1/operator/session"
	if id.Value == second.Value || send(h, "GET", state, "", "", nil, id).Code != 401 {
		t.Fatal("old session survived explicit sign-in rotation")
	}
	fresh, _ := testGate(t, secureOrigin)
	if send(fresh.Protect(next), "GET", state, "", "", nil, second).Code != 401 {
		t.Fatal("session survived restart")
	}
	now = now.Add(29 * time.Minute)
	if send(h, "GET", state, "", "", nil, second).Code != 200 {
		t.Fatal("premature idle expiration")
	}
	now = now.Add(time.Minute)
	if send(h, "GET", state, "", "", nil, second).Code != 401 {
		t.Fatal("background session read renewed idle")
	}
	id = signIn(t, h, secureOrigin)
	entry, _, _ := gate.sessions.authorize(id.Value, "", false, now)
	for i := 0; i < 16; i++ {
		now = now.Add(29 * time.Minute)
		if send(h, "PUT", secureOrigin+"/mutation", secureOrigin, entry.csrf, nil, id).Code != 204 {
			t.Fatal("legitimate activity failed before absolute deadline")
		}
	}
	now = now.Add(16 * time.Minute)
	if send(h, "GET", state, "", "", nil, id).Code != 401 {
		t.Fatal("absolute deadline was renewed")
	}
	id = signIn(t, h, secureOrigin)
	entry, _, _ = gate.sessions.authorize(id.Value, "", false, now)
	if send(h, "POST", secureOrigin+"/logout", secureOrigin, "", nil, id).Code != 403 {
		t.Fatal("logout allowed missing CSRF")
	}
	if send(h, "POST", secureOrigin+"/logout", secureOrigin, entry.csrf, nil, id).Code != 204 || send(h, "GET", state, "", "", nil, id).Code != 401 {
		t.Fatal("logout did not revoke the server session")
	}
}

func TestLoginChallengeAndHashBudget(t *testing.T) {
	gate, _ := testGate(t, testOrigin)
	h := gate.Protect(http.NotFoundHandler())
	pre, csrf := newLogin(t, h, testOrigin)
	input := func(pass string) io.Reader {
		return strings.NewReader(url.Values{"csrf": {csrf}, "password": {pass}}.Encode())
	}
	if w := send(h, "POST", testOrigin+"/login", "https://other.invalid", "", input(testPassword), pre); w.Code != 403 {
		t.Fatal("login was not origin bound")
	}
	if w := send(h, "POST", testOrigin+"/login", testOrigin, "", input("wrong test password"), pre); w.Code != 401 {
		t.Fatal("invalid password accepted")
	}
	if w := send(h, "POST", testOrigin+"/login", testOrigin, "", input(testPassword), pre); w.Code != 403 || !strings.Contains(w.Body.String(), "The sign-in form expired") {
		t.Fatal("prelogin challenge replayed or recovery form missing")
	}
	if w := send(h, "POST", testOrigin+"/login", testOrigin, "", strings.NewReader(strings.Repeat("x", 8193)), pre); w.Code != 400 {
		t.Fatal("login body bound not enforced")
	}

	now := time.Now()
	gate.now = func() time.Time { return now }
	gate.sessions.budget = 0
	gate.sessions.budgetAt = now
	pre, csrf = newLogin(t, h, testOrigin)
	if w := send(h, "POST", testOrigin+"/login", testOrigin, "", input(testPassword), pre); w.Code != 429 ||
		w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "Too many sign-in attempts") {
		t.Fatal("login throttle recovery form missing")
	}
	s := newSessions()
	if !s.reserveHash(now) || !s.reserveHash(now) || s.reserveHash(now) {
		t.Fatal("concurrent hash cap")
	}
	<-s.hashes
	<-s.hashes
	for i := 0; i < loginBurst-2; i++ {
		if !s.reserveHash(now) {
			t.Fatal("budget depleted early")
		}
		<-s.hashes
	}
	if s.reserveHash(now) || !s.reserveHash(now.Add(loginRefill)) {
		t.Fatal("bounded throttle/refill")
	}
	id, _ := s.create("", now)
	if _, valid, _ := s.authorize(id, "", false, now.Add(idleLimit)); valid || len(s.active) != 0 {
		t.Fatal("expired session retained")
	}
}

func TestProfileAndPasswordLimits(t *testing.T) {
	for _, item := range []struct{ bind, origin string }{
		{"0.0.0.0:8080", ""}, {"127.0.0.1:8080", "http://example.test"}, {"127.0.0.1:8080", "https://example.test/path"},
	} {
		if _, err := NewProfile(item.bind, item.origin); err == nil {
			t.Fatalf("accepted unsafe network profile %+v", item)
		}
	}
	if _, err := HashPassword([]byte("short password")); err == nil {
		t.Fatal("accepted short password")
	}
	long := []byte(strings.Repeat("世", 80) + " end")
	hash, err := HashPassword(long)
	if err != nil {
		t.Fatal(err)
	}
	v, err := parseVerifier(hash)
	if err != nil || !v.matches(long) || v.matches(append(long, 'x')) {
		t.Fatal("no-truncation password roundtrip failed")
	}
	if _, err := HashPassword([]byte(strings.Repeat("x", 1025))); err == nil {
		t.Fatal("accepted oversized password")
	}
}

func BenchmarkOperatorArgon2id(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := HashPassword([]byte(testPassword)); err != nil {
			b.Fatal(err)
		}
	}
}
