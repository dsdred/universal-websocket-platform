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

type studioSourcePreviewBrowserSummary struct {
	OK           bool `json:"ok"`
	PUTs         int  `json:"puts"`
	CopyPosts    int  `json:"copyPosts"`
	PublishPosts int  `json:"publishPosts"`
	External     int  `json:"external"`
	Cleared      bool `json:"cleared"`
}

func TestStudioSourcePreviewBrowser(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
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
	password := "synthetic source preview operator passphrase"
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
	script := filepath.Join("testdata", "studio-source-preview-browser.js")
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
	case <-time.After(135 * time.Second):
		t.Fatal("source-preview-browser: UI child timed out")
	}
	if uiErr != nil {
		t.Fatalf("%s", sourcePreviewBrowserDiagnostic(output.String(), password))
	}
	raw, err := os.ReadFile(filepath.Join(uiDir, "summary.json"))
	if err != nil {
		t.Fatal(sourcePreviewBrowserDiagnostic(output.String(), password))
	}
	if strings.Contains(string(raw), password) {
		t.Fatal("source-preview-browser: summary leaked secret")
	}
	var summary studioSourcePreviewBrowserSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		t.Fatal("source-preview-browser: summary unreadable")
	}
	if !summary.OK || summary.PUTs != 2 || summary.CopyPosts != 2 || summary.PublishPosts != 2 || summary.External != 0 || !summary.Cleared {
		t.Fatalf("source-preview-browser: summary puts=%d copies=%d publishes=%d external=%d cleared=%v", summary.PUTs, summary.CopyPosts, summary.PublishPosts, summary.External, summary.Cleared)
	}
	t.Logf("source-preview-browser: ok puts=%d copies=%d publishes=%d", summary.PUTs, summary.CopyPosts, summary.PublishPosts)
}

func sourcePreviewBrowserDiagnostic(output, secret string) string {
	var kept []string
	for _, line := range strings.Split(output, "\n") {
		if secret != "" && strings.Contains(line, secret) {
			continue
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "source-preview-browser:") {
			kept = append(kept, line)
		}
	}
	if len(kept) == 0 {
		return "source-preview-browser: failed"
	}
	return strings.Join(kept, "; ")
}
