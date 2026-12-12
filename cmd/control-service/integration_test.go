package main

import (
	"bytes"
	"context"

	"encoding/json"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestControlServiceBinaryRestart(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "control-service")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Control Service: %v\n%s", err, output)
	}
	port, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := port.Addr().String()
	port.Close()
	database := filepath.Join(dir, "configuration.sqlite")
	origin := "http://" + address
	env := append(os.Environ(), "UWP_OPERATOR_ORIGIN="+origin, "UWP_STORAGE_PATH="+database, "UWP_HTTP_HOST=127.0.0.1", "UWP_HTTP_PORT="+strings.Split(address, ":")[1])
	capture := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Env = env
		return cmd.CombinedOutput()
	}
	if output, err := capture(); err == nil {
		t.Fatalf("normal startup created a missing database: %s", output)
	}
	if output, err := capture("--init-storage"); err != nil {
		t.Fatalf("initialize: %v\n%s", err, output)
	}

	if output, err := capture(); err == nil || !strings.Contains(string(output), "operator init") {
		t.Fatalf("uninitialized operator start: %v %s", err, output)
	}
	if output, err := capture("operator", "init"); err == nil || !strings.Contains(string(output), "interactive terminal") {
		t.Fatalf("operator init accepted non-terminal: %v %s", err, output)
	}
	store, err := configurationstore.Open(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	password := "restart fixture operator passphrase"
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
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 2 * time.Second, Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var csrf string
	request := func(method, path, data string, status int) (string, http.Header) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, origin+path, strings.NewReader(data))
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
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: got HTTP %d: %s", method, path, res.StatusCode, body)
		}
		return string(body), res.Header
	}
	login := func() {
		t.Helper()
		form, _ := request("GET", "/login", "", 200)
		found := regexp.MustCompile("name=\"csrf\" value=\"([A-Za-z0-9_-]+)\"").FindStringSubmatch(form)
		if len(found) != 2 {
			t.Fatal("missing pre-login challenge")
		}
		fields := url.Values{"password": {password}, "csrf": {found[1]}}
		req, err := http.NewRequestWithContext(ctx, "POST", origin+"/login", strings.NewReader(fields.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != 303 {
			t.Fatalf("operator login: %d", response.StatusCode)
		}
		if strings.HasPrefix(origin, "https://") {
			foundSecure := false
			for _, cookie := range response.Cookies() {
				if cookie.Name == "__Host-uwp-operator" && cookie.Secure && cookie.HttpOnly && cookie.Path == "/" && cookie.Domain == "" && cookie.SameSite == http.SameSiteStrictMode {
					foundSecure = true
				}
			}
			if !foundSecure {
				t.Fatal("proxied login omitted security cookie attributes")
			}
		}
		data, _ := request("GET", "/api/v1/operator/session", "", 200)
		var session struct{ CSRF string }
		if err := json.Unmarshal([]byte(data), &session); err != nil || session.CSRF == "" {
			t.Fatalf("session response: %v", err)
		}
		csrf = session.CSRF
	}
	start := func() (*exec.Cmd, *bytes.Buffer, <-chan error) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		cmd.Env = env
		configureNativeChild(cmd)
		out := &bytes.Buffer{}
		cmd.Stdout = out
		cmd.Stderr = out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		stopped := make(chan error, 1)
		go func() { stopped <- cmd.Wait(); close(stopped) }()
		t.Cleanup(func() { _ = cmd.Process.Kill(); <-stopped })
		deadline := time.NewTimer(12 * time.Second)
		defer deadline.Stop()
		probe := time.NewTicker(50 * time.Millisecond)
		defer probe.Stop()
		for {
			select {
			case err := <-stopped:
				t.Fatalf("Control Service exited before health: %v\n%s", err, out)
			case <-deadline.C:
				_ = cmd.Process.Kill()
				<-stopped
				t.Fatalf("Control Service health timeout: %s", out)
			case <-probe.C:
				response, err := client.Get(origin + "/health")
				if err != nil {
					continue
				}
				response.Body.Close()
				if response.StatusCode == http.StatusOK {
					return cmd, out, stopped
				}
			}
		}
	}
	stop := func(cmd *exec.Cmd, out *bytes.Buffer, stopped <-chan error) {
		t.Helper()
		if err := interruptNativeChild(cmd.Process); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-stopped:
			if err != nil || !strings.Contains(out.String(), "stopped gracefully") {
				t.Fatalf("graceful exit: %v\n%s", err, out)
			}
		case <-time.After(12 * time.Second):
			t.Fatal("graceful exit timed out")
		}
	}
	cmd, out, stopped := start()
	const workspaces = "/api/v1/workspaces"
	const configuration = workspaces + "/1/configurations/1"
	const versions = configuration + "/versions"
	request("GET", workspaces, "", 401)
	login()
	request("POST", workspaces, `{"name":"Restart workspace"}`, 201)
	request("POST", workspaces+"/1/configurations", `{"name":"Restart configuration"}`, 201)
	request("POST", versions, "", 201)
	request("PUT", versions+"/1/listener", `{"host":"localhost","port":19883}`, 200)
	request("POST", versions+"/1/publish", "", 200)
	request("POST", versions, "", 201)
	first, headers := request("GET", configuration, "", 200)
	history, _ := request("GET", versions, "", 200)
	if output, err := capture("--init-storage"); err == nil {
		t.Fatalf("second init succeeded: %s", output)
	}
	stop(cmd, out, stopped)

	containmentRoot := filepath.Join(dir, "containment")
	if err := os.Mkdir(containmentRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	descriptor, err := capture("runtime-containment", "init", containmentRoot)
	if err != nil || !json.Valid(descriptor) {
		t.Fatalf("offline containment init: %v", err)
	}
	if _, err := capture("runtime-containment", "init", containmentRoot); err == nil {
		t.Fatal("containment reprovisioning succeeded")
	}
	descriptorPath := filepath.Join(dir, "containment.json")
	env = append(env, runtimeDescriptorEnv+"="+descriptorPath)
	if output, err := capture(); err == nil || !strings.Contains(string(output), "Runtime containment unavailable") {
		t.Fatalf("startup with missing Runtime descriptor: %v %s", err, output)
	}
	if err := os.WriteFile(descriptorPath, descriptor, 0o600); err != nil {
		t.Fatal(err)
	}
	candidateAlias := filepath.Join(containmentRoot, "candidate-descriptor.json")
	if err := os.Link(descriptorPath, candidateAlias); err != nil {
		t.Fatal(err)
	}
	if output, err := capture(); err == nil || !strings.Contains(string(output), "Runtime containment unavailable") {
		t.Fatalf("hard-linked Runtime descriptor accepted: %v %s", err, output)
	}
	if err := os.Remove(candidateAlias); err != nil {
		t.Fatal(err)
	}
	cmd, out, stopped = start()
	duplicateDB := filepath.Join(dir, "duplicate.sqlite")
	if err := configurationstore.Initialize(ctx, duplicateDB); err != nil {
		t.Fatal(err)
	}
	duplicateStore, err := configurationstore.Open(ctx, duplicateDB)
	if err != nil {
		t.Fatal(err)
	}
	if err := duplicateStore.ConfigureOperator(ctx, verifier, false); err != nil {
		t.Fatal(err)
	}
	if err := duplicateStore.Close(); err != nil {
		t.Fatal(err)
	}
	contender := exec.CommandContext(ctx, binary)
	contender.Env = append(append([]string(nil), env...), "UWP_STORAGE_PATH="+duplicateDB)
	if output, err := contender.CombinedOutput(); err == nil || !strings.Contains(string(output), "Runtime containment unavailable") {
		t.Fatalf("second process showed Runtime authority: %v %s", err, output)
	}
	request("GET", workspaces, "", 401)
	login()
	second, reopenedHeaders := request("GET", configuration, "", 200)
	reopenedHistory, _ := request("GET", versions, "", 200)
	if first != second || history != reopenedHistory {
		t.Fatal("restart changed Configuration or version history")
	}
	if tag := reopenedHeaders.Get("ETag"); tag == "" || tag == headers.Get("ETag") {
		t.Fatal("ETag was not refreshed on restart")
	}
	created, _ := request("POST", versions, "", 201)
	if !strings.Contains(created, `"id":3`) || !strings.Contains(created, `"number":3`) {
		t.Fatalf("version counters after restart: %s", created)
	}
	request("GET", "/", "", 200)
	request("GET", "/dashboard", "", 200)

	const runtimePath = configuration + "/runtime"
	if status, _ := request("GET", runtimePath, "", 200); !strings.Contains(status, `"state":"stopped"`) {
		t.Fatalf("new Configuration Runtime state = %s", status)
	}
	request("POST", runtimePath+"/start", `{"commandKey":"draft-start","versionId":"3"}`, 422)
	request("PUT", versions+"/3/listener", `{"host":"127.0.0.1","port":19883}`, 200)
	request("PUT", versions+"/3/listener/tls", `{"enabled":true,"certificateRef":"missing-cert","privateKeyRef":"missing-key","minVersion":"1.2"}`, 200)
	request("PUT", versions+"/3/authentication", `{"enabled":true,"providers":[{"name":"key","type":"api-key","enabled":true,"priority":1,"apiKey":{"header":"X-API-Key","secretRef":"missing-api-key"}}]}`, 200)
	request("POST", versions+"/3/publish", "", 200)

	accepted, _ := request("POST", runtimePath+"/start", `{"commandKey":"runtime-proof","versionId":"3"}`, 202)
	if !strings.Contains(accepted, `"state":"pending"`) {
		t.Fatalf("Runtime claim not confirmed: %s", accepted)
	}
	commandURL := runtimePath + "/commands/start/runtime-proof"
	deadline := time.Now().Add(4 * time.Second)
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+commandURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode == 200 {
			if !strings.Contains(string(body), `"outcome":"failed"`) || !strings.Contains(string(body), `"reason":"secret_unavailable"`) {
				t.Fatalf("Runtime preparation expected an exact safe failure: %s", body)
			}
			break
		}
		if res.StatusCode != 202 || time.Now().After(deadline) {
			t.Fatalf("Runtime operation did not converge: %d %s", res.StatusCode, body)
		}
		time.Sleep(25 * time.Millisecond)
	}
	request("POST", runtimePath+"/start", `{"commandKey":"runtime-proof","versionId":"3"}`, 200)

	request("POST", "/logout", "", 204)
	request("GET", runtimePath, "", 401)
	request("GET", workspaces, "", 401)
	stop(cmd, out, stopped)

	upstream, err := url.Parse("http://" + address)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(upstream))
	defer proxy.Close()
	origin = proxy.URL
	env = append(env, "UWP_OPERATOR_ORIGIN="+origin)
	client.Transport = proxy.Client().Transport
	cmd, out, stopped = start()
	request("GET", workspaces, "", 401)
	login()
	request("GET", configuration, "", 200)
	request("POST", "/logout", "", 204)
	request("GET", configuration, "", 401)
	stop(cmd, out, stopped)
}
