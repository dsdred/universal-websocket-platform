package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/netip"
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
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

// TestManagedRuntimeOutboundFailureOneShot runs two isolated stock control-service processes.
// Each subtest has its own store, process, and owned private HTTPS endpoint.
// One authenticated WSS text frame is not retried by Stop or shutdown.
func TestManagedRuntimeOutboundFailureOneShot(t *testing.T) {
	privateIP := recoveryOutboundPrivateIPv4(t)
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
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

	t.Run("connection_refused", func(t *testing.T) {
		exerciseManagedRuntimeOutboundFailure(t, ctx, binary, privateIP, "connection_refused")
	})
	t.Run("transport_error", func(t *testing.T) {
		exerciseManagedRuntimeOutboundFailure(t, ctx, binary, privateIP, "transport_error")
	})
}

func exerciseManagedRuntimeOutboundFailure(t *testing.T, parent context.Context, binary string, privateIP netip.Addr, mode string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()

	const (
		outboundPath = "/post-orders"
		contentType  = "text/plain; charset=utf-8"
	)
	postBody := []byte("line caf\u00e9 7")
	apiKey := "runtime-outbound-failure-" + mode + "-key"
	password := "native outbound " + mode + " operator password"
	expectedReply := ""
	expectedHTTP := int32(0)
	var unavailableCode string
	switch mode {
	case "connection_refused":
		expectedReply = `{"type":"http-reply.v1","handler":{"state":"failed","code":"connection_refused"},"operation":"not_sent"}`
		expectedHTTP = 0
	case "transport_error":
		expectedReply = `{"type":"http-reply.v1","handler":{"state":"failed","code":"transport_error"},"operation":"unknown"}`
		expectedHTTP = 1
	default:
		t.Fatalf("unknown mode %s", mode)
	}

	listener, err := net.Listen("tcp", net.JoinHostPort(privateIP.String(), "0"))
	if err != nil {
		t.Fatal(err)
	}
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		listener.Close()
		t.Fatal("ephemeral private listener")
	}
	socket := net.JoinHostPort(privateIP.String(), strconv.Itoa(tcpAddr.Port))
	caPEM, leaf := recoveryOutboundCertificate(t, privateIP)
	owned := tlsNewOwned(listener, leaf)

	requests := &atomic.Int32{}
	var recordMu sync.Mutex
	type recordedRequest struct {
		method, path, rawQuery, contentType, body, authorization string
		hasAuthorization                                         bool
	}
	var recorded []recordedRequest
	closedWithoutResponse := &atomic.Bool{}

	if mode == "connection_refused" {
		if err := owned.Close(); err != nil {
			t.Fatal(err)
		}
		unavailableCode = observeClosedPrivateSocket(t, socket)
		expectedReply = fmt.Sprintf("{\"type\":\"http-reply.v1\",\"handler\":{\"state\":\"failed\",\"code\":%q},\"operation\":\"not_sent\"}", unavailableCode)
	} else {
		outboundServer := &http.Server{ReadHeaderTimeout: 2 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			raw, readErr := io.ReadAll(io.LimitReader(r.Body, 8192))
			_, hasAuthorization := r.Header["Authorization"]
			item := recordedRequest{
				method:           r.Method,
				path:             r.URL.Path,
				rawQuery:         r.URL.RawQuery,
				contentType:      r.Header.Get("Content-Type"),
				body:             string(raw),
				authorization:    r.Header.Get("Authorization"),
				hasAuthorization: hasAuthorization,
			}
			if readErr != nil {
				item.body = "read error"
			}
			recordMu.Lock()
			recorded = append(recorded, item)
			recordMu.Unlock()
			hj, hijackable := w.(http.Hijacker)
			if !hijackable {
				return
			}
			conn, _, hijackErr := hj.Hijack()
			if hijackErr != nil {
				return
			}
			_ = conn.Close()
			closedWithoutResponse.Store(true)
		})}
		serveDone := make(chan struct{})
		go func() {
			defer close(serveDone)
			_ = outboundServer.Serve(owned)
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
	}

	endpoint := "https://" + socket + outboundPath
	controlAddress := "127.0.0.1:" + strconv.Itoa(fixturePort(t))
	origin := "http://" + controlAddress
	wssPort := fixturePort(t)
	dir := t.TempDir()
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
	putFixture(t, dir, "secrets.json", []byte(`{"tls-cert":"cert.pem","tls-key":"key.pem","client-key":"api","outbound/policy":"policy.json","outbound/ca":"ca.pem"}`))
	certPool := createRuntimeTLSFixture(t, secretRoot)
	putFixture(t, secretRoot, "api", []byte(apiKey))
	putFixture(t, secretRoot, "ca.pem", caPEM)
	policy := fmt.Sprintf(`{"schema":"uwp.outbound-policy","version":1,"dns":"192.0.2.53:53","denied":[],"trustProfiles":[{"name":"corporate","certificateRef":"outbound/ca"}],"grants":[{"workspaceId":1,"configurationId":1,"url":%q,"method":"POST","allowed":[%q],"trustProfile":"corporate"}]}`, endpoint, privateIP.String()+"/32")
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
	launch := func() (*os.Process, <-chan error, *studioOutboundLockedBuffer) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		cmd.Env = append([]string{}, env...)
		configureNativeChild(cmd)
		output := new(studioOutboundLockedBuffer)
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
				t.Fatalf("process exited: %v %s", err, output)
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
	request("POST", "/api/v1/workspaces", `{"name":"Outbound Failure"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Outbound Failure Runtime"}`, 201)
	versionPath := configPath + "/versions/1"
	request("POST", configPath+"/versions", "", 201)
	request("PUT", versionPath+"/listener", `{"host":"127.0.0.1","port":`+strconv.Itoa(wssPort)+`}`, 200)
	request("PUT", versionPath+"/listener/tls", `{"enabled":true,"certificateRef":"tls-cert","privateKeyRef":"tls-key","minVersion":"1.2"}`, 200)
	request("PUT", versionPath+"/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"client-key"}}]}`, 200)
	handlers := fmt.Sprintf(`{"handlers":[{"id":"inventory","type":"http-request-reply","httpRequestReply":{"url":%q,"method":"POST","contentType":%q,"timeoutMs":10000}}],"routing":{"routes":[],"defaultHandlerRef":"inventory"}}`, endpoint, contentType)
	request("PUT", versionPath+"/message-handlers", handlers, 200)
	published := request("POST", versionPath+"/publish", "", 200)
	assertOutboundProjectionHidden(t, published, endpoint, privateIP.String(), "", "", apiKey)
	versions := request("GET", configPath+"/versions", "", 200)
	assertOutboundProjectionHidden(t, versions, endpoint, privateIP.String(), "", "", apiKey)
	configuration := request("GET", configPath, "", 200)
	assertOutboundProjectionHidden(t, configuration, endpoint, privateIP.String(), "", "", apiKey)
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
	started := run("start", "outbound-"+mode, `"versionId":"1"`)
	if started.AttemptID == "" || started.InstanceID == "" {
		t.Fatalf("missing attempt identity: %#v", started)
	}
	runtimeBody := request("GET", configPath+"/runtime", "", 200)
	assertOutboundProjectionHidden(t, runtimeBody, endpoint, privateIP.String(), "", "", apiKey)
	if !jsonHasExactFold(runtimeBody, "running") {
		t.Fatal("runtime status is not running")
	}
	if requests.Load() != 0 {
		t.Fatal("outbound HTTPS before WSS message")
	}
	if mode == "connection_refused" {
		if observeClosedPrivateSocket(t, socket) != unavailableCode {
			t.Fatal("pre-send socket failure classification changed")
		}
	}

	unauthTransport := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{RootCAs: certPool, MinVersion: tls.VersionTLS12}}
	t.Cleanup(unauthTransport.CloseIdleConnections)
	unauthCtx, unauthCancel := context.WithTimeout(ctx, 5*time.Second)
	unauthConn, unauthRes, unauthErr := websocket.Dial(unauthCtx, "wss://127.0.0.1:"+strconv.Itoa(wssPort)+"/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: unauthTransport}})
	unauthCancel()
	if unauthRes != nil && unauthRes.Body != nil {
		unauthRes.Body.Close()
	}
	if unauthConn != nil {
		unauthConn.CloseNow()
	}
	if unauthErr == nil || unauthRes == nil || unauthRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthorized WSS accepted: %v", unauthErr)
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
	err = conn.Write(writeCtx, websocket.MessageText, postBody)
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
	assertExactOutboundFailureReply(t, payload, expectedReply, apiKey, postBody)
	visible := string(payload) + string(runtimeBody) + string(published) + string(versions) + string(configuration) + output.String()
	if strings.Contains(visible, string(postBody)) || strings.Contains(visible, apiKey) || strings.Contains(visible, "EOF") || strings.Contains(visible, "connection refused") || strings.Contains(visible, "wsarecv") {
		t.Fatal("raw error or body in output")
	}

	if mode == "transport_error" {
		deadline := time.Now().Add(2 * time.Second)
		for (requests.Load() < 1 || !closedWithoutResponse.Load()) && time.Now().Before(deadline) {
			time.Sleep(15 * time.Millisecond)
		}
		if !closedWithoutResponse.Load() {
			t.Fatal("owned HTTPS did not close without a response")
		}
		recordMu.Lock()
		got := append([]recordedRequest(nil), recorded...)
		recordMu.Unlock()
		if requests.Load() != 1 || len(got) != 1 || got[0].method != http.MethodPost || got[0].path != outboundPath || got[0].rawQuery != "" || got[0].contentType != contentType || got[0].body != string(postBody) || got[0].hasAuthorization || got[0].authorization != "" {
			t.Fatalf("upstream POST count=%d recorded=%+v", requests.Load(), got)
		}
	} else {
		if observeClosedPrivateSocket(t, socket) != unavailableCode {
			t.Fatal("pre-send socket failure classification changed")
		}
		if requests.Load() != 0 {
			t.Fatalf("received HTTP on refused socket: %d", requests.Load())
		}
	}

	run("stop", "outbound-"+mode+"-stop", `"instanceId":"`+started.InstanceID+`","expectedAttemptId":"`+started.AttemptID+`"`)
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if requests.Load() != expectedHTTP {
		t.Fatalf("Stop changed outbound count: %d", requests.Load())
	}
	if err := interruptNativeChild(process); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatalf("shutdown: %v\n%s", err, output)
		}
	case <-time.After(12 * time.Second):
		t.Fatal("managed shutdown timed out")
	}
	if requests.Load() != expectedHTTP {
		t.Fatalf("shutdown changed outbound count: %d", requests.Load())
	}
	if mode == "connection_refused" {
		if observeClosedPrivateSocket(t, socket) != unavailableCode {
			t.Fatal("pre-send socket failure classification changed")
		}
	}
	visible = string(payload) + output.String()
	if strings.Contains(visible, string(postBody)) || strings.Contains(visible, apiKey) || strings.Contains(visible, "EOF") || strings.Contains(visible, "connection refused") || strings.Contains(visible, "wsarecv") {
		t.Fatal("raw error or body in output")
	}
}

func observeClosedPrivateSocket(t *testing.T, addr string) string {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 4*time.Second)
	if conn != nil {
		conn.Close()
		t.Fatalf("occupied private socket %s", addr)
	}
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.Errno(10061)) {
		return "connection_refused"
	}
	// Some Windows host firewall configurations silently drop a SYN to a
	// closed port. An independent timeout probe establishes that exact
	// pre-write failure instead of pretending it was a refusal.
	var network net.Error
	if errors.As(err, &network) && network.Timeout() {
		return "timeout"
	}
	t.Fatalf("private socket unavailable classification: %v", err)
	return ""
}

func assertExactOutboundFailureReply(t *testing.T, payload []byte, expected, secret string, body []byte) {
	t.Helper()
	trimmed := bytes.TrimSpace(payload)
	if string(trimmed) != expected {
		t.Fatalf("reply mismatch: %s", payload)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["http"]; ok {
		t.Fatal("http field present")
	}
	text := string(trimmed)
	if strings.Contains(text, string(body)) || strings.Contains(text, secret) || strings.Contains(text, "EOF") || strings.Contains(text, "connection refused") || strings.Contains(text, "wsarecv") {
		t.Fatal("raw error or body in output")
	}
}
