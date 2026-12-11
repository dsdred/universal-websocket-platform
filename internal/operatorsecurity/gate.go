package operatorsecurity

import (
	"context"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"path"
	"time"
)

//go:embed login.html
var loginPage string

var loginTemplate = template.Must(template.New("login").Parse(loginPage))

// Gate authenticates the sole operator before dispatch to protected handlers.
type Gate struct {
	profile  Profile
	password verifier
	sessions *sessions
	logger   *slog.Logger
	now      func() time.Time
}

// New validates the stored verifier and initializes an empty session store.
func New(profile Profile, stored string, logger *slog.Logger) (*Gate, error) {
	password, err := parseVerifier(stored)
	if err != nil {
		return nil, err
	}
	return &Gate{profile, password, newSessions(), logger, time.Now}, nil
}

// PrincipalFromContext returns the operator authenticated at the HTTP boundary.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	value, ok := ctx.Value(contextKey{}).(Principal)
	return value, ok
}

func sameSecret(a, b string) bool {
	return len(a) == 43 && len(b) == 43 && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func sameOrigin(r *http.Request, origin string) bool {
	values := r.Header.Values("Origin")
	return len(values) == 1 && values[0] == origin
}

func cookieValue(r *http.Request, name string) string {
	cookies := r.CookiesNamed(name)
	if len(cookies) != 1 || len(cookies[0].Value) != 43 {
		return ""
	}
	return cookies[0].Value
}

func (g *Gate) setCookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true,
		Secure: g.profile.secure, SameSite: http.SameSiteStrictMode, MaxAge: age})
}

func headers(h http.Header) {
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
}

func deny(w http.ResponseWriter, status int, code, message string) {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "UWP-Session realm=\"UWP Control\"")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func publicAsset(location string) bool {
	switch location {
	case "/favicon.ico", "/configuration-studio/control.css", "/configuration-studio/control-language.js",
		"/configuration-studio/control-theme.js":
		return true
	}
	return false
}

// Protect is the outer Control Service boundary. New routes are protected by
// default, independently of their router registration or repository.
func (g *Gate) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers(w.Header())
		if r.Host != g.profile.host {
			g.reject(w)
			return
		}
		location := r.URL.Path
		canonical := location != "" && r.URL.EscapedPath() == location && path.Clean(location) == location
		if canonical && location == "/login" {
			switch r.Method {
			case http.MethodGet:
				g.showLogin(w, r, http.StatusOK, "")
				return
			case http.MethodPost:
				g.signIn(w, r)
				return
			}
		}
		if canonical && r.Method == http.MethodGet && (location == "/health" || publicAsset(location)) {
			next.ServeHTTP(w, r)
			return
		}
		name, _ := g.profile.cookieNames()
		id := cookieValue(r, name)
		mutating := r.Method != http.MethodGet && r.Method != http.MethodHead
		trusted := canonical
		if mutating {
			trusted = trusted && sameOrigin(r, g.profile.origin) && len(r.Header.Values("X-UWP-CSRF")) == 1
		}
		csrf := ""
		if trusted {
			csrf = r.Header.Get("X-UWP-CSRF")
		}
		entry, authenticated, permitted := g.sessions.authorize(id, csrf, mutating, g.now())
		if !authenticated {
			g.logger.Info("operator access denied", "reason", "authentication_required")
			if canonical && r.Method == http.MethodGet && (location == "/" || location == "/dashboard") {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
			} else {
				deny(w, http.StatusUnauthorized, "operator_session_required", "Operator session required")
			}
			return
		}
		if !trusted || !permitted {
			g.reject(w)
			return
		}
		switch {
		case r.Method == http.MethodGet && location == "/api/v1/operator/session":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"csrf": entry.csrf})
		case r.Method == http.MethodPost && location == "/logout":
			g.sessions.revoke(id)
			g.setCookie(w, name, "", -1)
			g.logger.Info("operator logout")
			w.WriteHeader(http.StatusNoContent)
		default:
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, entry.principal)))
		}
	})
}

func (g *Gate) reject(w http.ResponseWriter) {
	g.logger.Info("operator access denied", "reason", "policy")
	deny(w, http.StatusForbidden, "operator_access_denied", "Operator access denied")
}

func (g *Gate) throttle(w http.ResponseWriter, r *http.Request) {
	g.logger.Info("operator login rate limited")
	w.Header().Set("Retry-After", "3")
	g.showLogin(w, r, http.StatusTooManyRequests, "Too many sign-in attempts. Try again shortly.")
}

func (g *Gate) showLogin(w http.ResponseWriter, r *http.Request, status int, message string) {
	_, pre := g.profile.cookieNames()
	current := cookieValue(r, pre)
	token, csrf := g.sessions.newChallenge(current, g.now())
	g.setCookie(w, pre, token, int(loginTTL.Seconds()))
	// A native form needs its exact same-origin Origin on navigation POST.
	// The login page suppresses referrers to other origins.
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = loginTemplate.Execute(w, struct{ CSRF, Message string }{csrf, message})
}

func (g *Gate) signIn(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r, g.profile.origin) || r.URL.RawQuery != "" || r.URL.ForceQuery {
		g.reject(w)
		return
	}
	name, pre := g.profile.cookieNames()
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := r.ParseForm(); err != nil {
		g.logger.Info("operator login failed")
		deny(w, http.StatusBadRequest, "operator_login_invalid", "Invalid login form")
		return
	}
	if len(r.PostForm["password"]) != 1 || len(r.PostForm["csrf"]) != 1 ||
		!g.sessions.consume(cookieValue(r, pre), r.PostForm.Get("csrf"), g.now()) {
		g.logger.Info("operator access denied", "reason", "login_challenge")
		g.showLogin(w, r, http.StatusForbidden, "The sign-in form expired. Enter your password again.")
		return
	}
	if !g.sessions.reserveHash(g.now()) {
		g.throttle(w, r)
		return
	}
	password := []byte(r.PostForm.Get("password"))
	r.Form.Del("password")
	r.PostForm.Del("password")
	allowed := g.password.matches(password)
	clear(password)
	<-g.sessions.hashes
	if !allowed {
		g.logger.Info("operator login failed")
		w.Header().Set("WWW-Authenticate", "UWP-Session realm=\"UWP Control\"")
		g.showLogin(w, r, http.StatusUnauthorized, "Sign-in failed. Check your password.")
		return
	}
	id, ok := g.sessions.create(cookieValue(r, name), g.now())
	if !ok {
		g.throttle(w, r)
		return
	}
	g.setCookie(w, pre, "", -1)
	g.setCookie(w, name, id, int(absoluteLimit.Seconds()))
	g.logger.Info("operator login succeeded")
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
