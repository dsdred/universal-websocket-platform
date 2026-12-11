package configurationstore

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

// The child uses the same transaction, domain service and HTTP registrations as
// Control Service. Process termination deliberately bypasses Store.Close.
func TestPublicationCrashChild(t *testing.T) {
	phase := os.Getenv("UWP_TEST_CRASH_PHASE")
	if phase == "" {
		return
	}
	f := openFixture(t, os.Getenv("UWP_TEST_CRASH_DB"))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(listener.Addr())
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch phase {
		case "before-commit":
			err := inTransaction(r.Context(), f.store, func(tx *sql.Tx) error {
				repos := f.store.repositories(r.Context(), tx)
				service := configurationversion.NewService(repos.versions, repos.configurations, time.Now)
				if _, err := service.Publish(r.Context(), 1, 1, 2); err != nil {
					return err
				}
				fmt.Println("ready-to-kill")
				<-r.Context().Done()
				return r.Context().Err()
			})
			if err != nil {
				http.Error(w, err.Error(), 500)
			}
		case "after-commit":
			recorder := httptest.NewRecorder()
			f.server.ServeHTTP(recorder, r)
			if recorder.Code != http.StatusOK {
				http.Error(w, recorder.Body.String(), recorder.Code)
				return
			}
			fmt.Println("ready-to-kill")
			<-r.Context().Done()
		case "after-response":
			f.server.ServeHTTP(w, r)
		}
	})
	if err := http.Serve(listener, handler); err != nil {
		t.Fatal(err)
	}
}

func TestPublicationAcrossProcessTermination(t *testing.T) {
	for _, phase := range []string{"before-commit", "after-commit", "after-response"} {
		t.Run(phase, func(t *testing.T) {
			f, path := createFixture(t)
			seed(t, f)
			wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
			wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
			wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
			if err := f.store.Close(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPublicationCrashChild$")
			cmd.Env = append(os.Environ(), "UWP_TEST_CRASH_PHASE="+phase, "UWP_TEST_CRASH_DB="+path)
			output, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			waited := false
			defer func() {
				if !waited {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			lines := make(chan string, 2)
			go func() {
				defer close(lines)
				scanner := bufio.NewScanner(output)
				for scanner.Scan() {
					select {
					case lines <- scanner.Text():
					case <-ctx.Done():
						return
					}
				}
			}()
			readLine := func() string {
				t.Helper()
				select {
				case line, ok := <-lines:
					if !ok {
						t.Fatal("crash child exited without its checkpoint")
					}
					return line
				case <-ctx.Done():
					t.Fatal("crash child checkpoint timed out")
					return ""
				}
			}
			address := readLine()
			request, err := http.NewRequestWithContext(ctx, "POST", "http://"+address+versionsPath+"/2/publish", nil)
			if err != nil {
				t.Fatal(err)
			}
			responses := make(chan error, 1)
			go func() {
				response, err := http.DefaultClient.Do(request)
				if err != nil {
					responses <- err
					return
				}
				_, _ = io.Copy(io.Discard, response.Body)
				_ = response.Body.Close()
				if phase == "after-response" && response.StatusCode != http.StatusOK {
					err = fmt.Errorf("Publish returned %d", response.StatusCode)
				}
				responses <- err
			}()
			if phase == "after-response" {
				if err := <-responses; err != nil {
					t.Fatal(err)
				}
			} else if line := readLine(); line != "ready-to-kill" {
				t.Fatalf("unexpected child checkpoint %q", line)
			}
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait()
			waited = true

			reopened := openFixture(t, path)
			defer reopened.store.Close()
			var history []configurationversion.ConfigurationVersion
			body := wantResponse(t, reopened.request("GET", versionsPath, "", ""), 200)
			if err := json.Unmarshal([]byte(body), &history); err != nil || len(history) != 2 {
				t.Fatalf("history: %s (%v)", body, err)
			}
			oldState, newState := configurationversion.Archived, configurationversion.Published
			if phase == "before-commit" {
				oldState, newState = configurationversion.Published, configurationversion.Draft
			}
			if history[0].State != oldState || history[1].State != newState {
				t.Fatalf("unexpected complete publication history after %s: %s", phase, body)
			}
		})
	}
}
