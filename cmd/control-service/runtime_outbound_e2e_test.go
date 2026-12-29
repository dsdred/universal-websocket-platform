package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

// TestManagedRuntimeOutboundGETOneShot runs one stock control-service process against an owned private HTTPS GET fixture.
// A published safe projection must hide the endpoint, query, and secret material. One empty WSS text frame produces one upstream GET.
// A later nonempty GET frame is typed not_sent and does not add a request. Empty and nonempty binary frames are typed not_sent and do not add a request. Explicit Stop does not replay.
func TestManagedRuntimeOutboundGETOneShot(t *testing.T) {
	testManagedRuntimeOutboundGETOneShot(t, "native-outbound-get-basic-secret")
}

func TestManagedRuntimeOutboundGETOneShotEmptyBasicPassword(t *testing.T) {
	testManagedRuntimeOutboundGETOneShot(t, "")
}

func testManagedRuntimeOutboundGETOneShot(t *testing.T, basicPass string) {
	t.Helper()
	privateIP := recoveryOutboundPrivateIPv4(t)
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	binary := filepath.Join(dir, "control-service")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, ".")
	build.Env = append(recoveryOutboundEnvWithoutProxy(os.Environ()), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}

	const (
		apiKey       = "runtime-outbound-get-key"
		password     = "native outbound get operator password"
		basicUser    = "get-service"
		outboundPath = "/inventory"
		queryName    = "warehouse"
		queryValue   = "a"
		upstreamBody = `{"ok":true}`
	)
	wantAuthorization := "Basic " + base64.StdEncoding.EncodeToString([]byte(basicUser+":"+basicPass))
	requests := &atomic.Int32{}
	var recordMu sync.Mutex
	type recordedRequest = struct {
		method, path, rawQuery, user string
		basicOK                      bool
	}
	var recorded []recordedRequest

	listener, err := net.Listen("tcp", net.JoinHostPort(privateIP.String(), "0"))
	if err != nil {
		t.Fatal(err)
	}
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		listener.Close()
		t.Fatal("ephemeral private listener")
	}
	caPEM, leaf := recoveryOutboundCertificate(t, privateIP)
	tlsListener := tlsNewOwned(listener, leaf)
	outboundServer := &http.Server{ReadHeaderTimeout: 2 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		user, pass, basicOK := r.BasicAuth()
		authorization := r.Header.Values("Authorization")
		item := recordedRequest{method: r.Method, path: r.URL.Path, rawQuery: r.URL.RawQuery, user: user, basicOK: basicOK && pass == basicPass && len(authorization) == 1 && authorization[0] == wantAuthorization}
		recordMu.Lock()
		recorded = append(recorded, item)
		recordMu.Unlock()
		if !item.basicOK || r.Method != http.MethodGet || r.URL.Path != outboundPath || r.URL.RawQuery != queryName+"="+queryValue {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(upstreamBody))
	})}
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = outboundServer.Serve(tlsListener)
	}()
	t.Cleanup(func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer stopCancel()
		_ = outboundServer.Shutdown(stopCtx)
		select {
		case <-serveDone:
		case <-stopCtx.Done():
		}
	})

	endpoint := "https://" + net.JoinHostPort(privateIP.String(), strconv.Itoa(tcpAddr.Port)) + outboundPath
	controlAddress := "127.0.0.1:" + strconv.Itoa(fixturePort(t))
	origin := "http://" + controlAddress
	wssPort := fixturePort(t)
	db := filepath.Join(dir, "config.sqlite")
	if err := configurationstore.Initialize(ctx, db); err != nil {
		t.Fatal(err)
	}
	store, err := configurationstore.Open(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := operatorsecurity.HashPassword([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ConfigureOperator(ctx, verifier, false); err != nil {
		t.Fatal(err)
	}
	if err := store.EnableRuntimeOperationalStorage(ctx); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	containmentRoot := filepath.Join(dir, "containment")
	secretRoot := filepath.Join(dir, "secrets")
	for _, path := range []string{containmentRoot, secretRoot} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	descriptor, err := exec.CommandContext(ctx, binary, "runtime-containment", "init", containmentRoot).Output()
	if err != nil {
		t.Fatal(err)
	}
	putFixture(t, dir, "descriptor.json", descriptor)
	putFixture(t, dir, "secrets.json", []byte(`{"tls-cert":"cert.pem","tls-key":"key.pem","client-key":"api","outbound/policy":"policy.json","outbound/ca":"ca.pem","outbound/basic":"basic.json"}`))
	certPool := createRuntimeTLSFixture(t, secretRoot)
	putFixture(t, secretRoot, "api", []byte(apiKey))
	putFixture(t, secretRoot, "ca.pem", caPEM)
	putFixture(t, secretRoot, "basic.json", []byte(`{"username":"`+basicUser+`","password":"`+basicPass+`"}`))
	policy := fmt.Sprintf(`{"schema":"uwp.outbound-policy","version":1,"dns":"192.0.2.53:53","denied":[],"trustProfiles":[{"name":"corporate","certificateRef":"outbound/ca"}],"grants":[{"workspaceId":1,"configurationId":1,"url":%q,"query":[{"name":%q,"value":%q}],"method":"GET","allowed":[%q],"trustProfile":"corporate","credentialRef":"outbound/basic"}]}`, endpoint, queryName, queryValue, privateIP.String()+"/32")
	putFixture(t, secretRoot, "policy.json", []byte(policy))

	env := recoveryOutboundEnvWithoutProxy(os.Environ())
	env = append(env,
		"UWP_STORAGE_PATH="+db,
		"UWP_HTTP_HOST=127.0.0.1",
		"UWP_HTTP_PORT="+strings.Split(controlAddress, ":")[1],
		"UWP_OPERATOR_ORIGIN="+origin,
		runtimeDescriptorEnv+"="+filepath.Join(dir, "descriptor.json"),
		"UWP_RUNTIME_SECRETS_ROOT="+secretRoot,
		"UWP_RUNTIME_SECRETS_MANIFEST="+filepath.Join(dir, "secrets.json"),
		"UWP_RUNTIME_OUTBOUND_POLICY=outbound/policy",
	)
	observe := exec.CommandContext(ctx, binary, "runtime-storage", "observe")
	observe.Env = env
	expectedStorage, err := observe.Output()
	if err != nil {
		t.Fatalf("independent operational identity before v4 migration: %v", err)
	}
	env = append(env, runtimeStorageExpectationEnv+"="+strings.TrimSpace(string(expectedStorage)))
	migrate := exec.CommandContext(ctx, binary, "runtime-storage", "migrate")
	migrate.Env = env
	if result, err := migrate.CombinedOutput(); err != nil {
		t.Fatalf("qualified v4 migration command: %v %s", err, result)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	launch := func() (*os.Process, <-chan error, *lockedBuffer) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		cmd.Env = append([]string{}, env...)
		configureNativeChild(cmd)
		output := new(lockedBuffer)
		cmd.Stdout, cmd.Stderr = output, output
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		stopped := make(chan error, 1)
		go func() { stopped <- cmd.Wait(); close(stopped) }()
		t.Cleanup(func() { _ = cmd.Process.Kill(); <-stopped })
		probe := time.NewTicker(35 * time.Millisecond)
		defer probe.Stop()
		deadline := time.After(8 * time.Second)
		for {
			select {
			case err := <-stopped:
				t.Fatalf("process exited: %v %s", err, output.String())
			case <-deadline:
				t.Fatal("Control Service did not start")
			case <-probe.C:
				if res, err := client.Get(origin + "/health"); err == nil {
					res.Body.Close()
					if res.StatusCode == 200 {
						return cmd.Process, stopped, output
					}
				}
			}
		}
	}
	process, stopped, output := launch()
	var csrf string
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, origin+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		req.Header.Set("X-UWP-CSRF", csrf)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: %d %v %s", method, path, res.StatusCode, err, data)
		}
		return data
	}
	signIn := func() {
		t.Helper()
		csrf = ""
		form := request("GET", "/login", "", 200)
		challenge := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindSubmatch(form)
		if len(challenge) != 2 {
			t.Fatal("no login challenge")
		}
		loginRequest, _ := http.NewRequestWithContext(ctx, "POST", origin+"/login", strings.NewReader(url.Values{"csrf": {string(challenge[1])}, "password": {password}}.Encode()))
		loginRequest.Header.Set("Origin", origin)
		loginRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		loginResponse, err := client.Do(loginRequest)
		if err != nil {
			t.Fatal(err)
		}
		loginResponse.Body.Close()
		if loginResponse.StatusCode != 303 {
			t.Fatalf("login: %d", loginResponse.StatusCode)
		}
		var session struct{ CSRF string }
		if err := json.Unmarshal(request("GET", "/api/v1/operator/session", "", 200), &session); err != nil {
			t.Fatal(err)
		}
		csrf = session.CSRF
	}
	signIn()
	const workspace = "/api/v1/workspaces/1"
	const configPath = workspace + "/configurations/1"
	request("POST", "/api/v1/workspaces", `{"name":"Outbound GET"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Outbound GET Runtime"}`, 201)
	versionPath := configPath + "/versions/1"
	request("POST", configPath+"/versions", "", 201)
	request("PUT", versionPath+"/listener", `{"host":"127.0.0.1","port":`+strconv.Itoa(wssPort)+`}`, 200)
	request("PUT", versionPath+"/listener/tls", `{"enabled":true,"certificateRef":"tls-cert","privateKeyRef":"tls-key","minVersion":"1.2"}`, 200)
	request("PUT", versionPath+"/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"client-key"}}]}`, 200)
	handlers := fmt.Sprintf(`{"handlers":[{"id":"inventory","type":"http-request-reply","httpRequestReply":{"url":%q,"method":"GET","query":[{"name":%q,"value":%q}],"timeoutMs":10000,"auth":{"mode":"basic","secretRef":"outbound/basic"}}}],"routing":{"routes":[],"defaultHandlerRef":"inventory"}}`, endpoint, queryName, queryValue)
	request("PUT", versionPath+"/message-handlers", handlers, 200)
	published := request("POST", versionPath+"/publish", "", 200)
	assertOutboundProjectionHidden(t, published, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	versions := request("GET", configPath+"/versions", "", 200)
	assertOutboundProjectionHidden(t, versions, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	configuration := request("GET", configPath, "", 200)
	assertOutboundProjectionHidden(t, configuration, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	summarySource := string(versions) + string(configuration) + string(published)
	if !strings.Contains(summarySource, `"handlerSummary":{"type":"http-request-reply","count":1}`) {
		t.Fatal("published safe projection missing handler summary")
	}

	type command struct{ InstanceID, AttemptID, State, Outcome, Reason string }
	observeCommand := func(operation, key string) command {
		t.Helper()
		wait := time.Now().Add(8 * time.Second)
		for {
			res, err := client.Get(origin + configPath + "/runtime/commands/" + operation + "/" + key)
			if err != nil {
				t.Fatal(err)
			}
			var status command
			err = json.NewDecoder(res.Body).Decode(&status)
			res.Body.Close()
			if err != nil || res.StatusCode != 200 && res.StatusCode != 202 {
				t.Fatalf("command result %d %#v %v", res.StatusCode, status, err)
			}
			if status.State == "terminal" {
				return status
			}
			if time.Now().After(wait) {
				t.Fatalf("%s did not converge: %#v", operation, status)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	run := func(operation, key, extra string) command {
		t.Helper()
		request("POST", configPath+"/runtime/"+operation, `{"commandKey":"`+key+`",`+extra+`}`, 202)
		result := observeCommand(operation, key)
		if result.Outcome != "succeeded" {
			t.Fatalf("%s: %#v", operation, result)
		}
		return result
	}
	started := run("start", "outbound-get", `"versionId":"1"`)
	if started.AttemptID == "" || started.InstanceID == "" {
		t.Fatalf("missing attempt identity: %#v", started)
	}
	runtimeBody := request("GET", configPath+"/runtime", "", 200)
	assertOutboundProjectionHidden(t, runtimeBody, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	if !jsonHasExactFold(runtimeBody, "running") {
		t.Fatal("runtime status is not running")
	}
	if requests.Load() != 0 {
		t.Fatal("outbound HTTPS before WSS message")
	}

	transport := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{RootCAs: certPool, MinVersion: tls.VersionTLS12}}
	t.Cleanup(transport.CloseIdleConnections)
	headers := make(http.Header)
	headers.Set("X-API-Key", apiKey)
	short, done := context.WithTimeout(ctx, 5*time.Second)
	conn, res, err := websocket.Dial(short, "wss://127.0.0.1:"+strconv.Itoa(wssPort)+"/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}, HTTPHeader: headers})
	done()
	if res != nil && res.Body != nil {
		res.Body.Close()
	}
	if err != nil {
		t.Fatalf("valid WSS not available: %v", err)
	}
	defer conn.CloseNow()
	if requests.Load() != 0 {
		t.Fatal("outbound HTTPS before WSS message")
	}

	writeCtx, writeCancel := context.WithTimeout(ctx, 5*time.Second)
	err = conn.Write(writeCtx, websocket.MessageText, nil)
	writeCancel()
	if err != nil {
		t.Fatal(err)
	}
	readCtx, readCancel := context.WithTimeout(ctx, 8*time.Second)
	kind, payload, err := conn.Read(readCtx)
	readCancel()
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.MessageText {
		t.Fatalf("reply kind %v", kind)
	}
	var reply struct {
		Type    string `json:"type"`
		Handler struct {
			State string `json:"state"`
			Code  string `json:"code"`
		} `json:"handler"`
		HTTP *struct {
			Status     int     `json:"status"`
			BodyBase64 *string `json:"bodyBase64"`
		} `json:"http"`
		Operation string `json:"operation"`
	}
	if err := json.Unmarshal(payload, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Type != "http-reply.v1" || reply.Handler.State != "completed" || reply.Handler.Code != "" || reply.Operation != "unknown" || reply.HTTP == nil || reply.HTTP.Status != http.StatusOK || reply.HTTP.BodyBase64 == nil {
		t.Fatal("typed GET reply mismatch")
	}
	body, err := base64.StdEncoding.DecodeString(*reply.HTTP.BodyBase64)
	if err != nil || string(body) != upstreamBody {
		t.Fatalf("reply body mismatch err=%v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for requests.Load() < 1 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	recordMu.Lock()
	got := append([]recordedRequest(nil), recorded...)
	recordMu.Unlock()
	if requests.Load() != 1 || len(got) != 1 || got[0].method != http.MethodGet || got[0].path != outboundPath || got[0].rawQuery != queryName+"="+queryValue || !got[0].basicOK || got[0].user != basicUser {
		t.Fatalf("upstream GET count=%d method=%s path=%s query=%s", requests.Load(), firstMethod(got), firstPath(got), firstQuery(got))
	}

	invalidCtx, invalidCancel := context.WithTimeout(ctx, 5*time.Second)
	if err := conn.Write(invalidCtx, websocket.MessageText, []byte("{}")); err != nil {
		invalidCancel()
		t.Fatal(err)
	}
	invalidKind, invalidPayload, invalidErr := conn.Read(invalidCtx)
	invalidCancel()
	if invalidErr != nil || invalidKind != websocket.MessageText {
		t.Fatal("nonempty GET trigger did not return a typed reply")
	}
	var rejected struct {
		Type    string `json:"type"`
		Handler struct {
			State string `json:"state"`
			Code  string `json:"code"`
		} `json:"handler"`
		HTTP      json.RawMessage `json:"http"`
		Operation string          `json:"operation"`
	}
	if err := json.Unmarshal(invalidPayload, &rejected); err != nil {
		t.Fatal(err)
	}
	if rejected.Type != "http-reply.v1" || rejected.Handler.State != "failed" || rejected.Handler.Code != "invalid_message" || rejected.Operation != "not_sent" || (len(rejected.HTTP) != 0 && string(rejected.HTTP) != "null") || requests.Load() != 1 {
		t.Fatalf("nonempty GET trigger count=%d", requests.Load())
	}

	rejectBinary := func(frame []byte) {
		t.Helper()
		binCtx, binCancel := context.WithTimeout(ctx, 5*time.Second)
		defer binCancel()
		if err := conn.Write(binCtx, websocket.MessageBinary, frame); err != nil {
			t.Fatal(err)
		}
		binKind, binPayload, binErr := conn.Read(binCtx)
		if binErr != nil || binKind != websocket.MessageText {
			t.Fatal("binary GET trigger did not return a typed reply")
		}
		var binaryRejected struct {
			Type    string `json:"type"`
			Handler struct {
				State string `json:"state"`
				Code  string `json:"code"`
			} `json:"handler"`
			HTTP      json.RawMessage `json:"http"`
			Operation string          `json:"operation"`
		}
		if err := json.Unmarshal(binPayload, &binaryRejected); err != nil {
			t.Fatal(err)
		}
		recordMu.Lock()
		recordedCount := len(recorded)
		recordMu.Unlock()
		if binaryRejected.Type != "http-reply.v1" || binaryRejected.Handler.State != "failed" || binaryRejected.Handler.Code != "invalid_message" || binaryRejected.Operation != "not_sent" || len(binaryRejected.HTTP) != 0 || requests.Load() != 1 || recordedCount != 1 {
			t.Fatalf("binary GET trigger count=%d recorded=%d", requests.Load(), recordedCount)
		}
	}
	rejectBinary(nil)
	rejectBinary([]byte{0x00, 0xff, 0x80})

	run("stop", "outbound-get-stop", `"instanceId":"`+started.InstanceID+`","expectedAttemptId":"`+started.AttemptID+`"`)
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if requests.Load() != 1 {
		t.Fatalf("Stop duplicated outbound HTTPS: %d", requests.Load())
	}
	if err := interruptNativeChild(process); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatalf("shutdown: %v\n%s", err, output.String())
		}
	case <-time.After(12 * time.Second):
		t.Fatal("managed shutdown timed out")
	}
	if requests.Load() != 1 {
		t.Fatalf("shutdown duplicated outbound HTTPS: %d", requests.Load())
	}
}

func tlsNewOwned(listener net.Listener, leaf tls.Certificate) net.Listener {
	return tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{leaf}})
}

func assertOutboundProjectionHidden(t *testing.T, body []byte, endpoint, ip, queryName, basicPass, apiKey string) {
	t.Helper()
	text := string(body)
	for _, undisclosed := range []string{endpoint, ip, queryName, "outbound/basic", "httpRequestReply", basicPass, apiKey} {
		if undisclosed != "" && strings.Contains(text, undisclosed) {
			t.Fatal("published safe projection disclosed outbound material")
		}
	}
}

func jsonHasExactFold(raw []byte, want string) bool {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return false
	}
	var walk func(any) bool
	walk = func(node any) bool {
		switch typed := node.(type) {
		case string:
			return strings.EqualFold(typed, want)
		case map[string]any:
			for _, child := range typed {
				if walk(child) {
					return true
				}
			}
		case []any:
			for _, child := range typed {
				if walk(child) {
					return true
				}
			}
		}
		return false
	}
	return walk(value)
}

func firstMethod(items []struct {
	method, path, rawQuery, user string
	basicOK                      bool
}) string {
	if len(items) == 0 {
		return ""
	}
	return items[0].method
}

func firstPath(items []struct {
	method, path, rawQuery, user string
	basicOK                      bool
}) string {
	if len(items) == 0 {
		return ""
	}
	return items[0].path
}

func firstQuery(items []struct {
	method, path, rawQuery, user string
	basicOK                      bool
}) string {
	if len(items) == 0 {
		return ""
	}
	return items[0].rawQuery
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
