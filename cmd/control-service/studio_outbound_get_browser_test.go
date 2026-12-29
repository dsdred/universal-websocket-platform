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

type studioOutboundReady struct {
	OK               bool   `json:"ok"`
	WorkspaceID      string `json:"workspaceId"`
	ConfigurationID  string `json:"configurationId"`
	VersionID        string `json:"versionId"`
	RunningVersionID string `json:"runningVersionId"`
	InstanceID       string `json:"instanceId"`
	AttemptID        string `json:"attemptId"`
	Starts           int    `json:"starts"`
}

type studioOutboundMarker struct {
	OK         bool   `json:"ok"`
	InstanceID string `json:"instanceId"`
	AttemptID  string `json:"attemptId"`
	VersionID  string `json:"versionId"`
	Count      int    `json:"count"`
}

type studioOutboundBrowserSummary struct {
	OK           bool `json:"ok"`
	PUTs         int  `json:"puts"`
	PublishPosts int  `json:"publishPosts"`
	Starts       int  `json:"starts"`
	Stops        int  `json:"stops"`
	External     int  `json:"external"`
	Published    bool `json:"published"`
	Running      bool `json:"running"`
	Marker       bool `json:"marker"`
	Stopped      bool `json:"stopped"`
}

// TestStudioOutboundGETBrowser proves one Studio authoring path publishes and starts a GET handler, then one independent WSS text causes one upstream GET.
type studioOutboundRuntimeObservation struct {
	State          string `json:"state"`
	InstanceID     string `json:"instanceId"`
	AttemptID      string `json:"attemptId"`
	RunningVersion string `json:"runningVersionId"`
	LastCommand    *struct {
		Operation  string `json:"operation"`
		State      string `json:"state"`
		Outcome    string `json:"outcome"`
		InstanceID string `json:"instanceId"`
		AttemptID  string `json:"attemptId"`
	} `json:"lastCommand"`
}

func studioOutboundRuntimeMatches(raw []byte, ready studioOutboundReady, state, operation string) bool {
	var current studioOutboundRuntimeObservation
	if json.Unmarshal(raw, &current) != nil || current.State != state || current.InstanceID != ready.InstanceID || current.LastCommand == nil {
		return false
	}
	command := current.LastCommand
	if command.Operation != operation || command.State != "terminal" || command.Outcome != "succeeded" || command.InstanceID != ready.InstanceID || command.AttemptID != ready.AttemptID {
		return false
	}
	return state != "running" || current.AttemptID == ready.AttemptID && current.RunningVersion == ready.VersionID
}

type studioOutboundLockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *studioOutboundLockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}
func (b *studioOutboundLockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestStudioOutboundGETBrowser(t *testing.T) {
	browser := strings.TrimSpace(os.Getenv("UWP_TASK164_BROWSER"))
	if browser == "" {
		t.Skip("UWP_TASK164_BROWSER absent")
	}
	if !filepath.IsAbs(browser) {
		t.Fatal("UWP_TASK164_BROWSER must be absolute")
	}
	info, err := os.Stat(browser)
	if err != nil || info.IsDir() {
		t.Skip("browser binary absent")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node absent")
	}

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

	const (
		apiKey          = "runtime-outbound-get-key"
		password        = "studio outbound browser operator passphrase"
		basicUser       = "get-service"
		basicPass       = "native-outbound-get-basic-secret"
		basicRef        = "outbound/basic"
		outboundPath    = "/inventory"
		queryName       = "studioWarehouse"
		queryValue      = "lot-north-44"
		upstreamBody    = `{"ok":true}`
		workspaceID     = "1"
		configurationID = "1"
	)
	secrets := []string{password, basicUser, basicPass, apiKey, basicRef, queryName, queryValue}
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
		item := recordedRequest{method: r.Method, path: r.URL.Path, rawQuery: r.URL.RawQuery, user: user, basicOK: basicOK && pass == basicPass}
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
	secrets = append(secrets, endpoint)
	secrets = append(secrets, endpoint, privateIP.String())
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
		t.Fatalf("qualified v4 migration command: %v %s", err, redactSecrets(string(result), secrets))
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
				t.Fatalf("process exited: %v %s", err, redactSecrets(output.String(), secrets))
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
			t.Fatalf("%s %s: %d %v %s", method, path, res.StatusCode, err, redactSecrets(string(data), secrets))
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
	request("POST", "/api/v1/workspaces", `{"name":"Studio Outbound GET"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Studio Outbound GET Runtime"}`, 201)
	createdBody := request("POST", configPath+"/versions", "", 201)
	var created struct {
		ID        json.Number `json:"id"`
		CreatedAt string      `json:"createdAt"`
	}
	if err := json.Unmarshal(createdBody, &created); err != nil || created.ID.String() == "" || created.CreatedAt == "" {
		t.Fatal("draft version identity missing")
	}
	versionID := created.ID.String()
	versionPath := configPath + "/versions/" + versionID
	request("PUT", versionPath+"/listener", `{"host":"127.0.0.1","port":`+strconv.Itoa(wssPort)+`}`, 200)
	request("PUT", versionPath+"/listener/tls", `{"enabled":true,"certificateRef":"tls-cert","privateKeyRef":"tls-key","minVersion":"1.2"}`, 200)
	request("PUT", versionPath+"/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"client-key"}}]}`, 200)

	draftURL := origin + "/?workspaceId=" + url.QueryEscape(workspaceID) +
		"&configurationId=" + url.QueryEscape(configurationID) +
		"&versionId=" + url.QueryEscape(versionID) +
		"&createdAt=" + url.QueryEscape(created.CreatedAt)
	uiDir := t.TempDir()
	readyPath := filepath.Join(uiDir, "ready.json")
	markerPath := filepath.Join(uiDir, "wss-verified.json")
	summaryPath := filepath.Join(uiDir, "summary.json")
	script := filepath.Join("testdata", "studio-outbound-get-browser.js")
	ui := exec.CommandContext(ctx, "node", script, browser, origin, uiDir)
	ui.Env = append(os.Environ(),
		"UWP_TEST_OPERATOR_PASSWORD="+password,
		"UWP_TEST_DRAFT_URL="+draftURL,
		"UWP_TEST_ENDPOINT="+endpoint,
		"UWP_TEST_QUERY_NAME="+queryName,
		"UWP_TEST_QUERY_VALUE="+queryValue,
		"UWP_TEST_BASIC_REF="+basicRef,
	)
	var uiOutput studioOutboundLockedBuffer
	ui.Stdout, ui.Stderr = &uiOutput, &uiOutput
	if err := ui.Start(); err != nil {
		t.Fatal(err)
	}
	uiDone := make(chan error, 1)
	go func() {
		uiDone <- ui.Wait()
		close(uiDone)
	}()
	t.Cleanup(func() {
		if ui.Process != nil {
			_ = ui.Process.Kill()
		}
		<-uiDone
	})

	var readyRaw []byte
	readyDeadline := time.Now().Add(90 * time.Second)
	for {
		select {
		case err := <-uiDone:
			t.Fatalf("studio-outbound browser exited before ready: %v %s", err, outboundBrowserDiagnostic(uiOutput.String(), secrets))
		default:
		}
		raw, err := os.ReadFile(readyPath)
		if err == nil {
			readyRaw = raw
			break
		}
		if time.Now().After(readyDeadline) {
			t.Fatal(outboundBrowserDiagnostic(uiOutput.String(), secrets))
		}
		time.Sleep(50 * time.Millisecond)
	}
	if secretExposed(string(readyRaw), secrets) {
		t.Fatal("ready disclosed secret material")
	}
	var ready studioOutboundReady
	readyDec := json.NewDecoder(bytes.NewReader(readyRaw))
	readyDec.DisallowUnknownFields()
	if err := readyDec.Decode(&ready); err != nil {
		t.Fatal("ready unreadable")
	}
	if !ready.OK || ready.Starts != 1 || ready.WorkspaceID != workspaceID || ready.ConfigurationID != configurationID || ready.VersionID != versionID || ready.RunningVersionID != versionID || ready.InstanceID == "" || ready.AttemptID == "" {
		t.Fatal("ready identity mismatch")
	}
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatal("marker existed before independent proof")
	}
	if requests.Load() != 0 {
		t.Fatal("outbound HTTPS before WSS message")
	}

	versions := request("GET", configPath+"/versions", "", 200)
	assertOutboundProjectionHidden(t, versions, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	configuration := request("GET", configPath, "", 200)
	assertOutboundProjectionHidden(t, configuration, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	runtimeBody := request("GET", configPath+"/runtime", "", 200)
	assertOutboundProjectionHidden(t, runtimeBody, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	if !studioOutboundRuntimeMatches(runtimeBody, ready, "running", "start") {
		t.Fatal("runtime status is not the ready running identity")
	}
	if secretExposed(string(versions), secrets) || secretExposed(string(configuration), secrets) || secretExposed(string(runtimeBody), secrets) {
		t.Fatal("generic projection disclosed synthetic material")
	}
	summarySource := string(versions) + string(configuration)
	if !strings.Contains(summarySource, `"handlerSummary":{"type":"http-request-reply","count":1}`) {
		t.Fatal("published safe projection missing handler summary")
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
		t.Fatalf("upstream GET count=%d", requests.Load())
	}
	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		t.Fatal("marker existed before independent proof")
	}
	writeAtomicJSON(t, uiDir, "wss-verified.json", studioOutboundMarker{OK: true, InstanceID: ready.InstanceID, AttemptID: ready.AttemptID, VersionID: ready.VersionID, Count: 1})

	var uiErr error
	select {
	case uiErr = <-uiDone:
	case <-time.After(90 * time.Second):
		t.Fatal("studio-outbound browser timed out")
	}
	if uiErr != nil {
		t.Fatal(outboundBrowserDiagnostic(uiOutput.String(), secrets))
	}
	summaryRaw, err := os.ReadFile(summaryPath)
	if err != nil {
		t.Fatal(outboundBrowserDiagnostic(uiOutput.String(), secrets))
	}
	if secretExposed(string(summaryRaw), secrets) || secretExposed(uiOutput.String(), secrets) {
		t.Fatal("summary or console disclosed secret material")
	}
	var summary studioOutboundBrowserSummary
	summaryDec := json.NewDecoder(bytes.NewReader(summaryRaw))
	summaryDec.DisallowUnknownFields()
	if err := summaryDec.Decode(&summary); err != nil {
		t.Fatal("summary unreadable")
	}
	if !summary.OK || summary.PUTs != 1 || summary.PublishPosts != 1 || summary.Starts != 1 || summary.Stops != 1 || summary.External != 0 || !summary.Published || !summary.Running || !summary.Marker || !summary.Stopped {
		t.Fatalf("summary puts=%d publish=%d starts=%d stops=%d external=%d", summary.PUTs, summary.PublishPosts, summary.Starts, summary.Stops, summary.External)
	}

	stopDeadline := time.Now().Add(8 * time.Second)
	var stoppedRuntime []byte
	for {
		stoppedRuntime = request("GET", configPath+"/runtime", "", 200)
		if studioOutboundRuntimeMatches(stoppedRuntime, ready, "stopped", "stop") {
			break
		}
		if time.Now().After(stopDeadline) {
			t.Fatal("stopped runtime identity mismatch")
		}
		time.Sleep(25 * time.Millisecond)
	}
	assertOutboundProjectionHidden(t, stoppedRuntime, endpoint, privateIP.String(), queryName, basicPass, apiKey)
	if secretExposed(string(stoppedRuntime), secrets) {
		t.Fatal("stopped projection disclosed synthetic material")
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
			t.Fatalf("shutdown: %v\n%s", err, redactSecrets(output.String(), secrets))
		}
	case <-time.After(12 * time.Second):
		t.Fatal("managed shutdown timed out")
	}
	if requests.Load() != 1 {
		t.Fatalf("shutdown duplicated outbound HTTPS: %d", requests.Load())
	}
}

func writeAtomicJSON(t *testing.T, dir, name string, value any) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func secretExposed(text string, secrets []string) bool {
	for _, secret := range secrets {
		if secret != "" && strings.Contains(text, secret) {
			return true
		}
	}
	return false
}

func redactSecrets(text string, secrets []string) string {
	for _, secret := range secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[redacted]")
		}
	}
	return text
}

func outboundBrowserDiagnostic(output string, secrets []string) string {
	output = redactSecrets(output, secrets)
	var kept []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			kept = append(kept, line)
		}
	}
	if len(kept) > 12 {
		kept = kept[len(kept)-12:]
	}
	if len(kept) == 0 {
		return "studio-outbound browser failed"
	}
	return strings.Join(kept, "; ")
}
