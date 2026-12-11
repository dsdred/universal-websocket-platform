package configurationstore

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/configuration"
	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationloadsource"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
)

func TestRelatedOperationsSerialize(t *testing.T) {
	t.Run("CreateConfiguration/deleteWorkspace", func(t *testing.T) {
		f, _ := createFixture(t)
		wantResponse(t, f.request("POST", workspacePath, `{"name":"Workspace"}`, ""), 201)
		create, remove := concurrent(func() int {
			return f.request("POST", workspacePath+"/1/configurations", `{"name":"Configuration"}`, "").Code
		}, func() int { return f.request("DELETE", workspacePath+"/1", "", "").Code })
		if (create != 201 || remove != 409) && (create != 404 || remove != 204) {
			t.Fatalf("create=%d delete=%d", create, remove)
		}
	})
	t.Run("CreateVersion/deleteConfiguration", func(t *testing.T) {
		f, _ := createFixture(t)
		seed(t, f)
		create, remove := concurrent(func() int { return f.request("POST", versionsPath, "", "").Code }, func() int { return f.request("DELETE", configurationPath, "", "").Code })
		if (create != 201 && create != 404) || remove != 204 {
			t.Fatalf("create=%d delete=%d", create, remove)
		}
		requireNoVersions(t, f)
	})
	t.Run("Publish/deleteConfiguration", func(t *testing.T) {
		f, _ := createFixture(t)
		seed(t, f)
		wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
		publish, remove := concurrent(func() int { return f.request("POST", versionsPath+"/1/publish", "", "").Code }, func() int { return f.request("DELETE", configurationPath, "", "").Code })
		if (publish != 200 && publish != 404) || remove != 204 {
			t.Fatalf("publish=%d delete=%d", publish, remove)
		}
		requireNoVersions(t, f)
	})
	t.Run("DraftUpdate/Publish", func(t *testing.T) {
		f, _ := createFixture(t)
		seed(t, f)
		wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
		edit, publish := concurrent(func() int {
			return f.request("PUT", versionsPath+"/1/listener", `{"host":"localhost","port":19899}`, "").Code
		}, func() int { return f.request("POST", versionsPath+"/1/publish", "", "").Code })
		if (edit != 200 && edit != 409) || publish != 200 {
			t.Fatalf("edit=%d publish=%d", edit, publish)
		}
		got, err := f.store.LoadExact(1, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		wantPort := uint16(8080)
		if edit == 200 {
			wantPort = 19899
		}
		if got.ConfigurationVersion.Listener.Port != wantPort {
			t.Fatalf("published listener: %+v", got.ConfigurationVersion.Listener)
		}
	})
	t.Run("ScopedGet/deleteConfiguration", func(t *testing.T) {
		f, _ := createFixture(t)
		seed(t, f)
		get, remove := concurrent(func() int {
			response := f.request("GET", configurationPath, "", "")
			if response.Code == 200 && response.Header().Get("ETag") == "" {
				return 0
			}
			return response.Code
		}, func() int { return f.request("DELETE", configurationPath, "", "").Code })
		if (get != 200 && get != 404) || remove != 204 {
			t.Fatalf("get=%d delete=%d", get, remove)
		}
	})
}

func requireNoVersions(t *testing.T, f fixture) {
	t.Helper()
	ctx := context.Background()
	var count int
	err := inTransaction(ctx, f.store, func(tx *sql.Tx) error { return tx.QueryRow("SELECT count(*) FROM versions").Scan(&count) })
	if err != nil || count != 0 {
		t.Fatalf("versions=%d, error=%v", count, err)
	}
}

func TestSourceEquivalenceAcrossPublishAndDelete(t *testing.T) {
	f, _ := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("PUT", versionsPath+"/1/listener", `{"host":"localhost","port":18911}`, ""), 200)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	initial, err := f.store.LoadExact(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	configurations := configuration.NewMemoryConfigurationRepository()
	versions := configurationversion.NewMemoryConfigurationVersionRepository()
	if _, err := configurations.Create(initial.Configuration); err != nil {
		t.Fatal(err)
	}
	if _, err := versions.Create(initial.ConfigurationVersion); err != nil {
		t.Fatal(err)
	}
	memory := configurationloadsource.NewMemorySource(configurations, versions)
	req, err := configurationloader.NewLoadRequest(1, 1, 1, "runtime-1", "attempt-1")
	if err != nil {
		t.Fatal(err)
	}
	build := func(source configurationloader.Source) runtimeconfig.Snapshot {
		t.Helper()
		value, err := configurationloader.New(source).Load(req)
		if err != nil {
			t.Fatal(err)
		}
		snapshot, diagnostics := runtimeconfig.NewBuilder().Build(value)
		if len(diagnostics) != 0 {
			t.Fatalf("Builder diagnostics: %+v", diagnostics)
		}
		return snapshot
	}
	if a, b := build(memory), build(f.store); !reflect.DeepEqual(a, b) {
		t.Fatalf("Snapshots differ: %+v / %+v", a, b)
	}
	read := func(versionID uint64, allowed error) int {
		observation, err := f.store.LoadExact(1, 1, versionID)
		if errors.Is(err, allowed) {
			return 404
		}
		if err != nil || observation.ConfigurationVersion.ID != versionID || observation.ConfigurationVersion.State != configurationversion.Published {
			return 0
		}
		return 200
	}
	a, b := concurrent(func() int { return read(1, configurationloader.ErrVersionNotPublished) }, func() int { return f.request("POST", versionsPath+"/2/publish", "", "").Code })
	if (a != 200 && a != 404) || b != 200 {
		t.Fatalf("LoadExact / Publish: %d / %d", a, b)
	}
	a, b = concurrent(func() int { return read(2, configurationloader.ErrSourceNotFound) }, func() int { return f.request("DELETE", configurationPath, "", "").Code })
	if (a != 200 && a != 404) || b != 204 {
		t.Fatalf("LoadExact / Delete: %d / %d", a, b)
	}
}

func TestStampedSchemaMissingIndexIsRejected(t *testing.T) {
	f, path := createFixture(t)
	ctx := context.Background()
	if err := inTransaction(ctx, f.store, func(tx *sql.Tx) error { _, err := tx.Exec("DROP INDEX one_published_version"); return err }); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, path); err == nil {
		t.Fatal("database with missing index was accepted")
	}
}

func TestLocalOwnershipAliases(t *testing.T) {
	f, path := createFixture(t)
	ctx := context.Background()
	for _, alias := range ownershipAliases(t, path) {
		if store, err := Open(ctx, alias); err == nil {
			_ = store.Close()
			t.Fatalf("second owner through %s", alias)
		}
	}
	hardlink := filepath.Join(filepath.Dir(path), "second-name.sqlite")
	if err := os.Link(path, hardlink); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	if store, err := Open(ctx, hardlink); err == nil {
		_ = store.Close()
		t.Fatal("hardlink opened an unsupported multi-link database")
	}
}
