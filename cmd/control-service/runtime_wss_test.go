package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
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
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

const oldAPI = "runtime-previous-test-key"
const newAPI = "runtime-next-test-key"

func TestManagedRuntimeExternalWSS(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	binary := filepath.Join(dir, "control-service")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	address := "127.0.0.1:" + strconv.Itoa(fixturePort(t))
	origin := "http://" + address
	db := filepath.Join(dir, "config.sqlite")
	if err := configurationstore.Initialize(ctx, db); err != nil {
		t.Fatal(err)
	}
	store, err := configurationstore.Open(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	const password = "native WSS test operator password"
	verifier, err := operatorsecurity.HashPassword([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ConfigureOperator(ctx, verifier, false); err != nil {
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
	putFixture(t, dir, "secrets.json", []byte(`{"tls-cert":"cert.pem","tls-key":"key.pem","client-key":"api"}`))
	certPool := createRuntimeTLSFixture(t, secretRoot)
	putFixture(t, secretRoot, "api", []byte(oldAPI))
	env := append(os.Environ(), "UWP_STORAGE_PATH="+db, "UWP_HTTP_HOST=127.0.0.1",
		"UWP_HTTP_PORT="+strings.Split(address, ":")[1], "UWP_OPERATOR_ORIGIN="+origin,
		runtimeDescriptorEnv+"="+filepath.Join(dir, "descriptor.json"), "UWP_RUNTIME_SECRETS_ROOT="+secretRoot,
		"UWP_RUNTIME_SECRETS_MANIFEST="+filepath.Join(dir, "secrets.json"))
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	launch := func(enableContainment bool) (*os.Process, <-chan error, *bytes.Buffer) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		for _, variable := range env {
			if enableContainment || !strings.HasPrefix(variable, runtimeDescriptorEnv+"=") {
				cmd.Env = append(cmd.Env, variable)
			}
		}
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
	process, stopped, output := launch(true)
	shutdown := func(process *os.Process, stopped <-chan error, output *bytes.Buffer) {
		t.Helper()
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
	request("GET", "/api/v1/workspaces/1/configurations/1/runtime", "", 401)
	request("POST", "/api/v1/workspaces/1/configurations/1/runtime/start", "{}", 401)
	request("POST", "/api/v1/workspaces/1/configurations/1/runtime/stop", "{}", 401)
	signIn()

	const workspace = "/api/v1/workspaces/1"
	const first = workspace + "/configurations/1"
	const second = workspace + "/configurations/2"
	request("POST", "/api/v1/workspaces", `{"name":"External WSS"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"First Runtime"}`, 201)
	request("POST", workspace+"/configurations", `{"name":"Second Runtime"}`, 201)
	portOne, portTwo := fixturePort(t), fixturePort(t)
	for portTwo == portOne {
		portTwo = fixturePort(t)
	}
	publish := func(path, version, host, routing string, port int) {
		t.Helper()
		request("POST", path+"/versions", "", 201)
		versionPath := path + "/versions/" + version
		request("PUT", versionPath+"/listener", `{"host":"`+host+`","port":`+strconv.Itoa(port)+`}`, 200)
		request("PUT", versionPath+"/listener/tls", `{"enabled":true,"certificateRef":"tls-cert","privateKeyRef":"tls-key","minVersion":"1.2"}`, 200)
		request("PUT", versionPath+"/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"client-key"}}]}`, 200)
		if routing != "" {
			request("PUT", versionPath+"/routing", routing, 200)
		}
		request("POST", versionPath+"/publish", "", 200)
	}
	publish(first, "1", "127.0.0.1", "", portOne)
	publish(second, "2", "127.0.0.1", "", portTwo)
	validCSRF := csrf
	csrf = ""
	request("POST", first+"/runtime/start", `{"commandKey":"csrf","versionId":"1"}`, 403)
	csrf = validCSRF
	request("GET", "/api/v1/workspaces/999/configurations/1/runtime", "", 404)

	type command struct{ InstanceID, AttemptID, State, Outcome, Reason string }
	observe := func(config, operation, key string) command {
		t.Helper()
		wait := time.Now().Add(5 * time.Second)
		for {
			res, err := client.Get(origin + config + "/runtime/commands/" + operation + "/" + key)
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
				t.Fatalf("%s did not converge: %#v; status %s", operation, status, request("GET", config+"/runtime", "", 200))
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	submit := func(config, operation, key, extra string) {
		t.Helper()
		request("POST", config+"/runtime/"+operation, `{"commandKey":"`+key+`",`+extra+`}`, 202)
	}
	run := func(config, operation, key, extra string) command {
		t.Helper()
		submit(config, operation, key, extra)
		result := observe(config, operation, key)
		if result.Outcome != "succeeded" {
			t.Fatalf("%s: %#v", operation, result)
		}
		return result
	}
	busyPort, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(portOne))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = busyPort.Close() })
	submit(first, "start", "busy-port", `"versionId":"1"`)
	if result := observe(first, "start", "busy-port"); result.Outcome != "failed" {
		t.Fatalf("occupied port was reported as Running: %#v", result)
	}
	busyPort.Close()
	if err := os.Remove(filepath.Join(secretRoot, "api")); err != nil {
		t.Fatal(err)
	}
	submit(first, "start", "missing-api-key", `"versionId":"1"`)
	if result := observe(first, "start", "missing-api-key"); result.Outcome != "failed" || result.Reason != "secret_unavailable" {
		t.Fatalf("missing API key incorrectly admitted: %#v", result)
	}
	putFixture(t, secretRoot, "api", []byte(oldAPI))
	firstRun := run(first, "start", "first-start", `"versionId":"1"`)
	secondRun := run(second, "start", "second-start", `"versionId":"2"`)
	if firstRun.InstanceID == secondRun.InstanceID || firstRun.AttemptID == "" || secondRun.AttemptID == "" {
		t.Fatalf("missing independent ownership: %#v / %#v", firstRun, secondRun)
	}
	dial := func(port int, key string, roots *x509.CertPool, name string) (*websocket.Conn, *http.Response, error) {
		t.Helper()
		transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: name}}
		t.Cleanup(transport.CloseIdleConnections)
		headers := make(http.Header)
		if key != "" {
			headers.Set("X-API-Key", key)
		}
		short, done := context.WithTimeout(ctx, 2*time.Second)
		defer done()
		return websocket.Dial(short, "wss://127.0.0.1:"+strconv.Itoa(port)+"/ws", &websocket.DialOptions{
			HTTPClient: &http.Client{Transport: transport}, HTTPHeader: headers})
	}
	mustConnect := func(port int, key string) *websocket.Conn {
		t.Helper()
		c, res, err := dial(port, key, certPool, "")
		if err != nil {
			t.Fatalf("valid WSS not available: %v %v", err, res)
		}
		t.Cleanup(func() { _ = c.CloseNow() })
		return c
	}
	for _, failure := range []struct {
		key, name string
		roots     *x509.CertPool
		status    int
	}{
		{oldAPI, "", x509.NewCertPool(), 0}, {oldAPI, "mismatched.example", certPool, 0}, {"wrong", "", certPool, 401}, {"", "", certPool, 401},
	} {
		c, res, err := dial(portOne, failure.key, failure.roots, failure.name)
		if c != nil {
			_ = c.CloseNow()
		}
		if err == nil || failure.status != 0 && (res == nil || res.StatusCode != failure.status) || failure.status == 0 && res != nil {
			t.Fatalf("unexpected accept of invalid WSS handshake: %v %v", err, res)
		}
	}
	echo := func(conn *websocket.Conn, kind websocket.MessageType, payload []byte) {
		t.Helper()
		short, done := context.WithTimeout(ctx, 2*time.Second)
		defer done()
		if err := conn.Write(short, kind, payload); err != nil {
			t.Fatal(err)
		}
		typeRead, data, err := conn.Read(short)
		if err != nil || typeRead != kind || !bytes.Equal(data, payload) {
			t.Fatalf("echo mismatch: %v %d %x", err, typeRead, data)
		}
	}
	a, b := mustConnect(portOne, oldAPI), mustConnect(portTwo, oldAPI)
	echo(a, websocket.MessageText, []byte("loopback text"))
	echo(b, websocket.MessageBinary, []byte{0, 255, 37})
	publish(first, "3", "127.0.0.1", "", portOne)
	const unsupported = workspace + "/configurations/3"
	request("POST", workspace+"/configurations", `{"name":"Unsupported profiles"}`, 201)
	publish(unsupported, "4", "127.0.0.1", `{"defaultHandlerRef":"unresolved"}`, fixturePort(t))
	submit(unsupported, "start", "unresolved", `"versionId":"4"`)
	if result := observe(unsupported, "start", "unresolved"); result.Outcome != "failed" || result.Reason != "handler_unresolved" {
		t.Fatalf("unresolved Handler reached Runtime: %#v", result)
	}
	publish(unsupported, "5", "::ffff:0.0.0.0", "", fixturePort(t))
	request("POST", unsupported+"/runtime/start", `{"commandKey":"mapped-wildcard","versionId":"5"}`, 422)
	request("POST", first+"/runtime/start", `{"commandKey":"first-start","versionId":"1"}`, 200)
	request("POST", first+"/runtime/start", `{"commandKey":"first-start","versionId":"3"}`, 409)
	request("POST", first+"/runtime/start", `{"commandKey":"archived","versionId":"1"}`, 422)
	var facts struct{ RunningVersionID, AttemptID, Address, Protocol string }
	if err := json.Unmarshal(request("GET", first+"/runtime", "", 200), &facts); err != nil ||
		facts.RunningVersionID != "1" || facts.AttemptID != firstRun.AttemptID ||
		facts.Address != "127.0.0.1:"+strconv.Itoa(portOne) || facts.Protocol != "wss" {
		t.Fatalf("publishing changed live Runtime facts: %#v %v", facts, err)
	}
	request("POST", first+"/runtime/start", `{"commandKey":"replacement","versionId":"3"}`, 409)
	echo(a, websocket.MessageText, []byte("current attempt survived Publish"))
	putFixture(t, secretRoot, "api", []byte(newAPI))
	_ = mustConnect(portOne, oldAPI)
	if c, res, err := dial(portOne, newAPI, certPool, ""); c != nil || err == nil || res == nil || res.StatusCode != 401 {
		t.Fatalf("running attempt consumed changed key: %v %v", err, res)
	}

	run(first, "stop", "first-stop", `"instanceId":"`+firstRun.InstanceID+`","expectedAttemptId":"`+firstRun.AttemptID+`"`)
	short, done := context.WithTimeout(ctx, 2*time.Second)
	_, _, readErr := a.Read(short)
	done()
	if readErr == nil || short.Err() == context.DeadlineExceeded {
		t.Fatalf("Stop did not close client: %v", readErr)
	}
	echo(b, websocket.MessageText, []byte("unrelated instance survived"))
	restart := run(first, "start", "first-restart", `"versionId":"3","instanceId":"`+firstRun.InstanceID+`"`)
	if restart.InstanceID != firstRun.InstanceID || restart.AttemptID == firstRun.AttemptID {
		t.Fatalf("incorrect restart IDs: %#v %#v", firstRun, restart)
	}
	_ = mustConnect(portOne, newAPI)
	request("POST", first+"/runtime/stop", `{"commandKey":"old-stop","instanceId":"`+firstRun.InstanceID+`","expectedAttemptId":"`+firstRun.AttemptID+`"}`, 409)
	if browser := os.Getenv("UWP_TASK162_BROWSER"); browser != "" {
		port := fixturePort(t)
		for port == portOne || port == portTwo {
			port = fixturePort(t)
		}
		runRuntimeBrowser(t, ctx, browser, origin, password, port, func() {
			connection := mustConnect(port, newAPI)
			echo(connection, websocket.MessageText, []byte("browser-started Runtime"))
			echo(connection, websocket.MessageBinary, []byte{0, 128, 255})
		})
	}
	shutdown(process, stopped, output)
	for _, port := range []int{portOne, portTwo} {
		socket, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err != nil {
			t.Fatalf("shutdown did not release %d: %v", port, err)
		}
		socket.Close()
	}

	process, stopped, output = launch(false)
	request("GET", first+"/runtime", "", 401)
	signIn()
	request("GET", first+"/runtime/commands/start/first-restart", "", 200)
	request("POST", first+"/runtime/start", `{"commandKey":"first-restart","versionId":"3"}`, 200)
	request("POST", first+"/runtime/start", `{"commandKey":"no-owner","versionId":"3"}`, 503)
	shutdown(process, stopped, output)

	process, stopped, _ = launch(true)
	signIn()
	beforeCrash := run(first, "start", "before-crash", `"versionId":"3"`)
	if err := process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-stopped
	process, stopped, output = launch(true)
	request("GET", first+"/runtime", "", 401)
	signIn()
	var blocked struct {
		Blocked                             bool
		AttemptID, Reason, RunningVersionID string
	}
	if err := json.Unmarshal(request("GET", first+"/runtime", "", 200), &blocked); err != nil ||
		!blocked.Blocked || blocked.AttemptID != beforeCrash.AttemptID || blocked.Reason != "unresolved_prior_execution" || blocked.RunningVersionID != "" {
		t.Fatalf("incorrect restarted crash barrier: %#v %v", blocked, err)
	}
	request("POST", first+"/runtime/start", `{"commandKey":"after-crash","versionId":"3"}`, 503)
	request("POST", first+"/runtime/stop", `{"commandKey":"crash-stop","instanceId":"`+beforeCrash.InstanceID+`","expectedAttemptId":"`+beforeCrash.AttemptID+`"}`, 503)
	_ = run(second, "start", "independent-after-crash", `"versionId":"2"`)
	echo(mustConnect(portTwo, newAPI), websocket.MessageText, []byte("independent after crash"))
	shutdown(process, stopped, output)
}

func runRuntimeBrowser(t *testing.T, ctx context.Context, browser, origin, password string, port int, checkWSS func()) {
	t.Helper()
	dir := t.TempDir()
	ui := exec.CommandContext(ctx, "node", "testdata/runtime-browser.js", browser, origin, strconv.Itoa(port), dir)
	ui.Env = append(os.Environ(), "UWP_TEST_OPERATOR_PASSWORD="+password)
	output := new(bytes.Buffer)
	ui.Stdout, ui.Stderr = output, output
	if err := ui.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- ui.Wait(); close(done) }()
	t.Cleanup(func() { _ = ui.Process.Kill(); <-done })
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(55 * time.Second)
	for ready := false; !ready; {
		select {
		case err := <-done:
			t.Fatalf("browser exited before WSS observation: %v\n%s", err, output)
		case <-deadline:
			_ = ui.Process.Kill()
			<-done
			t.Fatalf("browser never confirmed Runtime Running\n%s", output)
		case <-ticker.C:
			_, err := os.Stat(filepath.Join(dir, "running"))
			ready = err == nil
		}
	}
	checkWSS()
	putFixture(t, dir, "echoed", nil)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("browser workflow: %v\n%s", err, output)
		}
		t.Log(output.String())
	case <-time.After(22 * time.Second):
		t.Fatal("browser did not confirm Runtime Stop")
	}
	socket, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatalf("browser Stop did not release listener: %v", err)
	}
	socket.Close()
}

func fixturePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func putFixture(t *testing.T, dir, name string, value []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), value, 0o600); err != nil {
		t.Fatal(err)
	}
}

func createRuntimeTLSFixture(t *testing.T, dir string) *x509.CertPool {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	material := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	putFixture(t, dir, "cert.pem", material)
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	putFixture(t, dir, "key.pem", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private}))
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(material) {
		t.Fatal("trust fixture")
	}
	return roots
}
