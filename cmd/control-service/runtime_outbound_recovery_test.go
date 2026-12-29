package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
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
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

func TestManagedRuntimeOutboundRecoveryNoReplay(t *testing.T) {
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
		apiKey       = "runtime-outbound-recovery-key"
		password     = "native outbound recovery operator password"
		basicUser    = "service"
		basicPass    = "sample"
		firstBody    = "recovery-outbound-first"
		secondBody   = "recovery-outbound-second"
		firstReply   = "synthetic-held-first"
		secondReply  = "synthetic-held-second"
		outboundPath = "/recovery-outbound"
	)
	requests := &atomic.Int32{}
	var recordMu sync.Mutex
	type recordedRequest struct {
		method, path, contentType, body, user, password string
		basicOK                                         bool
	}
	var recorded []recordedRequest
	hold := make(chan struct{})
	var releaseOnce sync.Once
	releaseHold := func() { releaseOnce.Do(func() { close(hold) }) }
	gotFirst := make(chan recordedRequest, 1)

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
	tlsListener := tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{leaf}})
	outboundServer := &http.Server{ReadHeaderTimeout: 2 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		body, readErr := io.ReadAll(io.LimitReader(r.Body, 4096))
		user, pass, basicOK := r.BasicAuth()
		item := recordedRequest{method: r.Method, path: r.URL.Path, contentType: r.Header.Get("Content-Type"), body: string(body), user: user, password: pass, basicOK: basicOK}
		if readErr != nil {
			item.body = "read error"
		}
		recordMu.Lock()
		recorded = append(recorded, item)
		recordMu.Unlock()
		if n == 1 {
			select {
			case gotFirst <- item:
			default:
			}
			select {
			case <-hold:
			case <-ctx.Done():
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(firstReply))
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(secondReply))
	})}
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = outboundServer.Serve(tlsListener)
	}()
	t.Cleanup(func() {
		releaseHold()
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
	policy := fmt.Sprintf(`{"schema":"uwp.outbound-policy","version":1,"dns":"192.0.2.53:53","denied":[],"trustProfiles":[{"name":"corporate","certificateRef":"outbound/ca"}],"grants":[{"workspaceId":1,"configurationId":1,"url":%q,"method":"POST","allowed":[%q],"trustProfile":"corporate","credentialRef":"outbound/basic"}]}`, endpoint, privateIP.String()+"/32")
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
	launch := func() (*os.Process, <-chan error, *bytes.Buffer) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		cmd.Env = append([]string{}, env...)
		configureNativeChild(cmd)
		output := new(bytes.Buffer)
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
	request("POST", "/api/v1/workspaces", `{"name":"Outbound Recovery"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Outbound Runtime"}`, 201)
	versionPath := configPath + "/versions/1"
	request("POST", configPath+"/versions", "", 201)
	request("PUT", versionPath+"/listener", `{"host":"127.0.0.1","port":`+strconv.Itoa(wssPort)+`}`, 200)
	request("PUT", versionPath+"/listener/tls", `{"enabled":true,"certificateRef":"tls-cert","privateKeyRef":"tls-key","minVersion":"1.2"}`, 200)
	request("PUT", versionPath+"/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"client-key"}}]}`, 200)
	handlers := fmt.Sprintf(`{"handlers":[{"id":"inventory","type":"http-request-reply","httpRequestReply":{"url":%q,"method":"POST","contentType":"text/plain; charset=utf-8","timeoutMs":10000,"auth":{"mode":"basic","secretRef":"outbound/basic"}}}],"routing":{"routes":[],"defaultHandlerRef":"inventory"}}`, endpoint)
	request("PUT", versionPath+"/message-handlers", handlers, 200)
	request("POST", versionPath+"/publish", "", 200)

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
				t.Fatalf("%s did not converge: %#v; status %s", operation, status, request("GET", configPath+"/runtime", "", 200))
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
	firstRun := run("start", "outbound-held", `"versionId":"1"`)
	if firstRun.AttemptID == "" || firstRun.InstanceID == "" {
		t.Fatalf("missing attempt identity: %#v", firstRun)
	}
	if requests.Load() != 0 {
		t.Fatal("outbound HTTPS before WSS message")
	}

	dial := func() *websocket.Conn {
		t.Helper()
		transport := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{RootCAs: certPool, MinVersion: tls.VersionTLS12}}
		t.Cleanup(transport.CloseIdleConnections)
		headers := make(http.Header)
		headers.Set("X-API-Key", apiKey)
		short, done := context.WithTimeout(ctx, 5*time.Second)
		defer done()
		conn, res, err := websocket.Dial(short, "wss://127.0.0.1:"+strconv.Itoa(wssPort)+"/ws", &websocket.DialOptions{HTTPClient: &http.Client{Transport: transport}, HTTPHeader: headers})
		if res != nil && res.Body != nil {
			res.Body.Close()
		}
		if err != nil {
			t.Fatalf("valid WSS not available: %v", err)
		}
		return conn
	}
	conn := dial()
	writeCtx, writeCancel := context.WithTimeout(ctx, 5*time.Second)
	err = conn.Write(writeCtx, websocket.MessageText, []byte(firstBody))
	writeCancel()
	if err != nil {
		_ = conn.CloseNow()
		t.Fatal(err)
	}
	var first recordedRequest
	select {
	case first = <-gotFirst:
	case <-ctx.Done():
		_ = conn.CloseNow()
		t.Fatal(ctx.Err())
	}
	if requests.Load() != 1 || first.method != http.MethodPost || first.path != outboundPath || first.contentType != "text/plain; charset=utf-8" || first.body != firstBody || !first.basicOK || first.user != basicUser || first.password != basicPass {
		_ = conn.CloseNow()
		t.Fatalf("first outbound request = %+v count=%d", first, requests.Load())
	}
	if err := process.Kill(); err != nil {
		_ = conn.CloseNow()
		t.Fatal(err)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		_ = conn.CloseNow()
		t.Fatal(ctx.Err())
	}
	closedCtx, closedCancel := context.WithTimeout(ctx, 3*time.Second)
	_, _, closedErr := conn.Read(closedCtx)
	closedTimeout := closedCtx.Err() != nil
	closedCancel()
	_ = conn.CloseNow()
	releaseHold()
	if closedErr == nil || closedTimeout {
		t.Fatalf("old WSS did not close on crash: %v", closedErr)
	}
	if requests.Load() != 1 {
		t.Fatalf("crash replayed outbound HTTPS: %d", requests.Load())
	}

	process, stopped, output = launch()
	request("GET", configPath+"/runtime", "", 401)
	signIn()
	free, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(wssPort))
	if err != nil {
		t.Fatalf("Recovery startup implicitly started a Runtime: %v", err)
	}
	_ = free.Close()
	var view struct {
		State, AttemptID, RunningVersionID, Address string
		Blocked                                     bool
		Recovery                                    struct{ State, HistoricalAttemptID, HistoricalBasis string }
	}
	if err := json.Unmarshal(request("GET", configPath+"/runtime", "", 200), &view); err != nil ||
		view.State != "stopped" || view.Blocked || view.AttemptID != "" || view.RunningVersionID != "" ||
		view.Address != "" || view.Recovery.State != "verified_release" || view.Recovery.HistoricalAttemptID != firstRun.AttemptID ||
		view.Recovery.HistoricalBasis != "RecoveryReconciled" {
		t.Fatalf("Recovery observation mixed historical and current state: %#v %v", view, err)
	}
	replay := request("POST", configPath+"/runtime/start", `{"commandKey":"outbound-held","versionId":"1"}`, 200)
	if !bytes.Contains(replay, []byte(firstRun.AttemptID)) {
		t.Fatalf("historical Start replay changed the original Attempt: %s", replay)
	}
	if requests.Load() != 1 {
		t.Fatalf("historical Start replay dispatched outbound HTTPS: %d", requests.Load())
	}
	free, err = net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(wssPort))
	if err != nil {
		t.Fatalf("idempotent Start opened a listener: %v", err)
	}
	_ = free.Close()

	secondRun := run("start", "outbound-explicit", `"versionId":"1","instanceId":"`+firstRun.InstanceID+`"`)
	if secondRun.InstanceID != firstRun.InstanceID || secondRun.AttemptID == "" || secondRun.AttemptID == firstRun.AttemptID {
		t.Fatalf("explicit start did not retain Instance and allocate a new Attempt: %#v", secondRun)
	}
	if requests.Load() != 1 {
		t.Fatalf("explicit start dispatched outbound HTTPS before a WSS message: %d", requests.Load())
	}
	conn = dial()
	defer conn.CloseNow()
	writeCtx, writeCancel = context.WithTimeout(ctx, 5*time.Second)
	err = conn.Write(writeCtx, websocket.MessageText, []byte(secondBody))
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
		t.Fatalf("typed reply = %s", payload)
	}
	body, err := base64.StdEncoding.DecodeString(*reply.HTTP.BodyBase64)
	if err != nil || string(body) != secondReply {
		t.Fatalf("reply body %q err=%v", body, err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for requests.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(15 * time.Millisecond)
	}
	recordMu.Lock()
	got := append([]recordedRequest(nil), recorded...)
	recordMu.Unlock()
	if requests.Load() != 2 || len(got) != 2 || got[0].body != firstBody || got[1].method != http.MethodPost || got[1].path != outboundPath || got[1].contentType != "text/plain; charset=utf-8" || got[1].body != secondBody || !got[1].basicOK || got[1].user != basicUser || got[1].password != basicPass {
		t.Fatalf("outbound requests = %+v count=%d", got, requests.Load())
	}
	run("stop", "outbound-explicit-stop", `"instanceId":"`+secondRun.InstanceID+`","expectedAttemptId":"`+secondRun.AttemptID+`"`)
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if requests.Load() != 2 {
		t.Fatalf("Stop duplicated outbound HTTPS: %d", requests.Load())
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
}

func recoveryOutboundEnvWithoutProxy(env []string) []string {
	filtered := make([]string, 0, len(env))
	for _, variable := range env {
		key, _, _ := strings.Cut(variable, "=")
		switch strings.ToLower(key) {
		case "http_proxy", "https_proxy", "all_proxy":
			continue
		default:
			filtered = append(filtered, variable)
		}
	}
	return filtered
}

func recoveryOutboundPrivateIPv4(t *testing.T) netip.Addr {
	t.Helper()
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, adapter := range interfaces {
		if adapter.Flags&net.FlagUp == 0 || adapter.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := adapter.Addrs()
		if err != nil {
			continue
		}
		for _, candidate := range addresses {
			prefix, err := netip.ParsePrefix(candidate.String())
			if err != nil {
				continue
			}
			address := prefix.Addr().Unmap()
			if address.Is4() && address.IsPrivate() && address.IsGlobalUnicast() {
				return address
			}
		}
	}
	t.Skip("synthetic outbound recovery proof requires an active nonloopback private IPv4 interface")
	return netip.Addr{}
}

func recoveryOutboundCertificate(t *testing.T, address netip.Addr) ([]byte, tls.Certificate) {
	t.Helper()
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "synthetic outbound recovery CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, rootPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	parsedRoot, err := x509.ParseCertificate(rootDER)
	if err != nil {
		t.Fatal(err)
	}
	leafPublic, leafPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: root.NotBefore, NotAfter: root.NotAfter, IPAddresses: []net.IP{net.IP(address.AsSlice())}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, parsedRoot, leafPublic, rootPrivate)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER}), tls.Certificate{Certificate: [][]byte{leafDER}, PrivateKey: leafPrivate}
}
