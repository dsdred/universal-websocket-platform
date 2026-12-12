package secretresolver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDeploymentPinConfinesAndCopies(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("deployment is available on Linux and Windows")
	}
	base := t.TempDir()
	root := filepath.Join(base, "private")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	manifest, key := filepath.Join(base, "map.json"), filepath.Join(root, "key")
	write(manifest, `{"tls/key":"key"}`)
	write(key, "first")
	d, err := NewDeployment(root, manifest)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pin := func() Resolver {
		t.Helper()
		resolver, err := d.Pin(ctx, "tls/key")
		if err != nil {
			t.Fatal(err)
		}
		return resolver
	}
	old := pin()
	write(key, "next")
	for _, fixture := range []struct {
		source Resolver
		want   string
	}{{old, "first"}, {pin(), "next"}} {
		value, err := fixture.source.Resolve(ctx, "tls/key")
		if err != nil || string(value.Value) != fixture.want {
			t.Fatalf("snapshot differed: %v", err)
		}
		clear(value.Value)
		again, err := fixture.source.Resolve(ctx, "tls/key")
		if err != nil || string(again.Value) != fixture.want {
			t.Fatal("consumer mutated pinned bytes")
		}
	}
	if err := os.Link(key, filepath.Join(base, "key-alias")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Pin(ctx, "tls/key"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("hard-linked material: %v", err)
	}
	for _, data := range []string{
		`{"tls/key":"../key"}`, `{"tls/key":"nested/../../key"}`,
		`{"tls/key":"C:/key"}`, `{"tls/key":"key:stream"}`, `{"tls/key":"key","tls/key":"other"}`,
	} {
		write(manifest, data)
		if _, err := NewDeployment(root, manifest); !errors.Is(err, ErrInvalidSecretReference) {
			t.Fatalf("invalid manifest path accepted: %v", err)
		}
	}
}
