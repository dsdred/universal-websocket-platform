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

// TestManagedRuntimeOutboundPOSTOneShot runs stock control-service processes against owned private HTTPS POST fixtures.
// Upstream auth and credentialRef are omitted. WSS client authentication stays required.
// Text, binary, and WSS reply loss subtests are isolated. Each explicit WSS frame produces one upstream POST. Explicit Stop and shutdown do not replay.
func TestManagedRuntimeOutboundPOSTOneShot(t *testing.T) {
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

	t.Run("text", func(t *testing.T) {
		runOutboundPOSTOneShot(t, ctx, binary, websocket.MessageText, []byte("line caf\u00e9 7"), []byte("accepted caf\u00e9"), "text/plain; charset=utf-8", false)
	})
	t.Run("binary", func(t *testing.T) {
		runOutboundPOSTOneShot(t, ctx, binary, websocket.MessageBinary, []byte{0x00, 0xff, 0x80, 0xc3, 0x28}, []byte{0x00, 0xff, 0x80, 0xfe}, "application/octet-stream", false)
	})
	t.Run("text-reply-loss", func(t *testing.T) {
		runOutboundPOSTOneShot(t, ctx, binary, websocket.MessageText, []byte("wss-loss-first-exact"), []byte("wss-loss-first-upstream"), "text/plain; charset=utf-8", true)
	})
}

func runOutboundPOSTOneShot(t *testing.T, ctx context.Context, binary string, messageType websocket.MessageType, postBody, upstreamBody []byte, contentType string, replyLoss bool) {
	t.Helper()
	privateIP := recoveryOutboundPrivateIPv4(t)
	dir := t.TempDir()

	const (
		apiKey       = "runtime-outbound-post-key"
		password     = "native outbound post operator password"
		outboundPath = "/post-orders"
	)
	requests := &atomic.Int32{}
	var recordMu sync.Mutex
	type recordedRequest struct {
		method, path, rawQuery, contentType, authorization string
		body                                               []byte
		hasAuthorization                                   bool
	}
	var recorded []recordedRequest
	receipt := make(chan struct{})
	release := make(chan struct{})
	attempted := make(chan struct{})
	var receiptOnce, releaseOnce, attemptOnce sync.Once
	releaseFirst := func() { releaseOnce.Do(func() { close(release) }) }
	signalAttempt := func() { attemptOnce.Do(func() { close(attempted) }) }
	if replyLoss {
		defer releaseFirst()
	}
	secondBody := []byte("wss-loss-second-exact")
	secondUpstream := []byte("wss-loss-second-upstream")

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
		n := requests.Add(1)
		raw, readErr := io.ReadAll(io.LimitReader(r.Body, 8192))
		_, hasAuthorization := r.Header["Authorization"]
		item := recordedRequest{
			method:           r.Method,
			path:             r.URL.Path,
			rawQuery:         r.URL.RawQuery,
			contentType:      r.Header.Get("Content-Type"),
			body:             append([]byte(nil), raw...),
			authorization:    r.Header.Get("Authorization"),
			hasAuthorization: hasAuthorization,
		}
		if readErr != nil {
			item.body = []byte("read error")
		}
		recordMu.Lock()
		recorded = append(recorded, item)
		recordMu.Unlock()
		validShape := !hasAuthorization && r.Header.Get("Authorization") == "" && r.Method == http.MethodPost && r.URL.Path == outboundPath && r.URL.RawQuery == "" && r.Header.Get("Content-Type") == contentType
		if replyLoss {
			switch {
			case n == 1 && validShape && bytes.Equal(raw, postBody):
				receiptOnce.Do(func() { close(receipt) })
				// The external fixture may continue after client disconnect. Only a
				// released response write attempt can satisfy the test proof.
				select {
				case <-release:
					w.Header().Set("Content-Type", contentType)
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(upstreamBody)
					signalAttempt()
				case <-ctx.Done():
					// Test timeout is a failed proof; do not signal a response attempt.
				}
				return
			case n == 2 && validShape && bytes.Equal(raw, secondBody):
				w.Header().Set("Content-Type", contentType)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(secondUpstream)
				return
			default:
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		if !validShape || !bytes.Equal(raw, postBody) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(upstreamBody)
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
	request("POST", "/api/v1/workspaces", `{"name":"Outbound POST"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Outbound POST Runtime"}`, 201)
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
	started := run("start", "outbound-post", `"versionId":"1"`)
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
	err = conn.Write(writeCtx, messageType, postBody)
	writeCancel()
	if err != nil {
		t.Fatal(err)
	}
	wantCount := int32(1)
	if replyLoss {
		waitCtx, waitCancel := context.WithTimeout(ctx, 8*time.Second)
		select {
		case <-receipt:
			waitCancel()
		case <-waitCtx.Done():
			waitCancel()
			t.Fatal("first upstream receipt")
		}
		recordMu.Lock()
		first := append([]recordedRequest(nil), recorded...)
		recordMu.Unlock()
		if requests.Load() != 1 || len(first) != 1 || first[0].method != http.MethodPost || first[0].path != outboundPath || first[0].rawQuery != "" || first[0].contentType != contentType || !bytes.Equal(first[0].body, postBody) || first[0].hasAuthorization || first[0].authorization != "" {
			t.Fatalf("upstream POST count=%d recorded=%+v", requests.Load(), first)
		}
		select {
		case <-attempted:
			t.Fatal("first response terminated before client disconnect")
		default:
		}
		if err := conn.CloseNow(); err != nil {
			t.Fatal(err)
		}
		releaseFirst()
		attemptCtx, attemptCancel := context.WithTimeout(ctx, 8*time.Second)
		select {
		case <-attempted:
			attemptCancel()
		case <-attemptCtx.Done():
			attemptCancel()
			t.Fatal("first response attempt")
		}
		if requests.Load() != 1 {
			t.Fatalf("reply loss retried outbound HTTPS: %d", requests.Load())
		}
		short2, done2 := context.WithTimeout(ctx, 5*time.Second)
		conn2, res2, err := websocket.Dial(short2, "wss://127.0.0.1:"+strconv.Itoa(wssPort)+"/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}, HTTPHeader: headers})
		done2()
		if res2 != nil && res2.Body != nil {
			res2.Body.Close()
		}
		if err != nil {
			t.Fatalf("valid WSS not available: %v", err)
		}
		defer conn2.CloseNow()
		if requests.Load() != 1 {
			t.Fatal("outbound HTTPS before second WSS message")
		}
		runtimeStill := request("GET", configPath+"/runtime", "", 200)
		ready := studioOutboundReady{InstanceID: started.InstanceID, AttemptID: started.AttemptID, VersionID: "1"}
		if !studioOutboundRuntimeMatches(runtimeStill, ready, "running", "start") {
			t.Fatal("runtime identity changed after client disconnect")
		}
		writeCtx, writeCancel = context.WithTimeout(ctx, 5*time.Second)
		err = conn2.Write(writeCtx, messageType, secondBody)
		writeCancel()
		if err != nil {
			t.Fatal(err)
		}
		readCtx, readCancel := context.WithTimeout(ctx, 8*time.Second)
		kind, payload, err := conn2.Read(readCtx)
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
			t.Fatalf("typed POST reply mismatch: %s", payload)
		}
		body, err := base64.StdEncoding.DecodeString(*reply.HTTP.BodyBase64)
		if err != nil || !bytes.Equal(body, secondUpstream) {
			t.Fatalf("reply body mismatch err=%v", err)
		}
		recordMu.Lock()
		got := append([]recordedRequest(nil), recorded...)
		recordMu.Unlock()
		if requests.Load() != 2 || len(got) != 2 || got[0].method != http.MethodPost || got[0].path != outboundPath || got[0].rawQuery != "" || got[0].contentType != contentType || !bytes.Equal(got[0].body, postBody) || got[0].hasAuthorization || got[0].authorization != "" || got[1].method != http.MethodPost || got[1].path != outboundPath || got[1].rawQuery != "" || got[1].contentType != contentType || !bytes.Equal(got[1].body, secondBody) || got[1].hasAuthorization || got[1].authorization != "" {
			t.Fatalf("upstream POST count=%d recorded=%+v", requests.Load(), got)
		}
		wantCount = 2
	} else {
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
			t.Fatalf("typed POST reply mismatch: %s", payload)
		}
		body, err := base64.StdEncoding.DecodeString(*reply.HTTP.BodyBase64)
		if err != nil || !bytes.Equal(body, upstreamBody) {
			t.Fatalf("reply body mismatch err=%v", err)
		}
		deadline := time.Now().Add(2 * time.Second)
		for requests.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(15 * time.Millisecond)
		}
		recordMu.Lock()
		got := append([]recordedRequest(nil), recorded...)
		recordMu.Unlock()
		if requests.Load() != 1 || len(got) != 1 || got[0].method != http.MethodPost || got[0].path != outboundPath || got[0].rawQuery != "" || got[0].contentType != contentType || !bytes.Equal(got[0].body, postBody) || got[0].hasAuthorization || got[0].authorization != "" {
			t.Fatalf("upstream POST count=%d recorded=%+v", requests.Load(), got)
		}
	}

	run("stop", "outbound-post-stop", `"instanceId":"`+started.InstanceID+`","expectedAttemptId":"`+started.AttemptID+`"`)
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if requests.Load() != wantCount {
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
	if requests.Load() != wantCount {
		t.Fatalf("shutdown duplicated outbound HTTPS: %d", requests.Load())
	}
}
