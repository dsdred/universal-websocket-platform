package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

type studioHandlersBrowserSummary struct {
	OK          bool `json:"ok"`
	PUTs        int  `json:"puts"`
	CreatePosts int  `json:"createPosts"`
	External    int  `json:"external"`
	Cleared     bool `json:"cleared"`
}

func TestStudioHandlersBrowser(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	dir := t.TempDir()
	binary := filepath.Join(dir, "control-service")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-mod=readonly", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build control-service: %v\n%s", err, output)
	}

	port := fixturePort(t)
	origin := "http://127.0.0.1:" + strconv.Itoa(port)
	database := filepath.Join(dir, "configuration.sqlite")
	env := append(os.Environ(),
		"UWP_OPERATOR_ORIGIN="+origin,
		"UWP_STORAGE_PATH="+database,
		"UWP_HTTP_HOST=127.0.0.1",
		"UWP_HTTP_PORT="+strconv.Itoa(port),
	)
	initCmd := exec.CommandContext(ctx, binary, "--init-storage")
	initCmd.Env = env
	if _, err := initCmd.CombinedOutput(); err != nil {
		t.Fatalf("initialize storage: %v", err)
	}
	store, err := configurationstore.Open(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	password := "synthetic handlers operator passphrase"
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

	svc := exec.CommandContext(ctx, binary)
	svc.Env = env
	svc.Stdout, svc.Stderr = io.Discard, io.Discard
	configureNativeChild(svc)
	if err := svc.Start(); err != nil {
		t.Fatal(err)
	}
	svcDone := make(chan error, 1)
	go func() {
		svcDone <- svc.Wait()
		close(svcDone)
	}()
	t.Cleanup(func() {
		if svc.Process != nil {
			_ = svc.Process.Kill()
		}
		<-svcDone
	})

	client := &http.Client{Timeout: 400 * time.Millisecond}
	deadline := time.Now().Add(20 * time.Second)
	healthy := false
	for !healthy {
		select {
		case err := <-svcDone:
			t.Fatalf("control-service exited before login: %v", err)
		default:
		}
		resp, err := client.Get(origin + "/login")
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			healthy = resp.StatusCode == http.StatusOK
		}
		if healthy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("control-service login probe timed out")
		}
		time.Sleep(50 * time.Millisecond)
	}

	uiDir := t.TempDir()
	script := filepath.Join("testdata", "studio-handlers-browser.js")
	ui := exec.CommandContext(ctx, "node", script, browser, origin, uiDir)
	ui.Env = append(os.Environ(), "UWP_TEST_OPERATOR_PASSWORD="+password)
	var output bytes.Buffer
	ui.Stdout, ui.Stderr = &output, &output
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

	var uiErr error
	select {
	case uiErr = <-uiDone:
	case <-time.After(110 * time.Second):
		t.Fatal("handlers-browser: UI child timed out")
	}
	if uiErr != nil {
		t.Fatalf("%s", browserDiagnostic(output.String(), password))
	}
	raw, err := os.ReadFile(filepath.Join(uiDir, "summary.json"))
	if err != nil {
		t.Fatal(browserDiagnostic(output.String(), password))
	}
	if strings.Contains(string(raw), password) {
		t.Fatal("handlers-browser: summary leaked secret")
	}
	var summary studioHandlersBrowserSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		t.Fatal("handlers-browser: summary unreadable")
	}
	if !summary.OK || summary.PUTs != 4 || summary.CreatePosts != 3 || summary.External != 0 || !summary.Cleared {
		t.Fatalf("handlers-browser: summary puts=%d creates=%d external=%d cleared=%v", summary.PUTs, summary.CreatePosts, summary.External, summary.Cleared)
	}
	t.Logf("handlers-browser: ok puts=%d creates=%d", summary.PUTs, summary.CreatePosts)
}

func browserDiagnostic(output, secret string) string {
	var kept []string
	for _, line := range strings.Split(output, "\n") {
		if secret != "" && strings.Contains(line, secret) {
			continue
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "handlers-browser:") {
			kept = append(kept, line)
		}
	}
	if len(kept) == 0 {
		return "handlers-browser: failed"
	}
	return strings.Join(kept, "; ")
}
