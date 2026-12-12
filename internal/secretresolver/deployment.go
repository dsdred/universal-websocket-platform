package secretresolver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const maxManifestBytes = 64 << 10
const maxSecretBytes = 1 << 20

// Deployment stores the administrator-supplied locations. A launch reads them
// afresh and hands the Host a resolver detached from deployment files.
type Deployment struct {
	root     string
	manifest string
}

// NewDeployment validates the declared source locations without resolving any
// secret. Both paths are supplied by the service administrator.
func NewDeployment(root, manifest string) (*Deployment, error) {
	if !filepath.IsAbs(root) || !filepath.IsAbs(manifest) {
		return nil, ErrInvalidSecretReference
	}
	d := &Deployment{root: filepath.Clean(root), manifest: filepath.Clean(manifest)}
	if _, err := d.references(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Deployment) references() (map[string]string, error) {
	observation, err := os.Lstat(d.manifest)
	if err != nil || !observation.Mode().IsRegular() {
		return nil, ErrInvalidSecretReference
	}
	manifest, err := openManifest(d.manifest)
	if err != nil {
		return nil, ErrSecretNotFound
	}
	defer manifest.Close()
	info, err := manifest.Stat()
	if err != nil || !info.Mode().IsRegular() ||
		!os.SameFile(info, observation) || info.Size() > maxManifestBytes || !singleLink(manifest) {
		return nil, ErrInvalidSecretReference
	}
	limited := &io.LimitedReader{R: manifest, N: maxManifestBytes + 1}
	decoder := json.NewDecoder(limited)
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, ErrInvalidSecretReference
	}
	entries := make(map[string]string)
	for decoder.More() {
		token, err := decoder.Token()
		ref, ok := token.(string)
		var file string
		normalized, refErr := normalizeReference(ref)
		if err != nil || !ok || refErr != nil || normalized != ref || decoder.Decode(&file) != nil ||
			!safeRelative(file) || entries[ref] != "" {
			return nil, ErrInvalidSecretReference
		}
		entries[ref] = file
	}
	end, err := decoder.Token()
	if err != nil || end != json.Delim('}') || !errors.Is(decoder.Decode(new(json.RawMessage)), io.EOF) || limited.N == 0 {
		return nil, ErrInvalidSecretReference
	}
	return entries, nil
}

func safeRelative(name string) bool {
	return name != "" && name != "." && path.Clean(name) == name && filepath.IsLocal(name) &&
		!strings.ContainsAny(name, "\\:") && !strings.HasPrefix(name, "../")
}

// Pin resolves precisely the required references before Listener startup and
// retains only independent in-memory copies.
func (d *Deployment) Pin(ctx context.Context, refs ...string) (Resolver, error) {
	entries, err := d.references()
	if err != nil {
		return nil, err
	}
	before, err := os.Lstat(d.root)
	if err != nil || !before.IsDir() {
		return nil, ErrSecretNotFound
	}
	root, err := os.OpenRoot(d.root)
	if err != nil {
		return nil, ErrSecretNotFound
	}
	defer root.Close()
	actual, err := root.Stat(".")
	if err != nil || !os.SameFile(before, actual) {
		return nil, ErrSecretNotFound
	}
	values := make(map[string][]byte, len(refs))
	defer func() {
		for _, value := range values {
			clear(value)
		}
	}()
	for _, ref := range refs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if _, exists := values[ref]; exists {
			continue
		}
		name := entries[ref]
		if name == "" {
			return nil, ErrSecretNotFound
		}
		value, err := readRootedSecret(root, name)
		if err != nil {
			return nil, err
		}
		values[ref] = value
	}
	return NewMemory(values)
}

func readRootedSecret(root *os.Root, name string) ([]byte, error) {
	parts := strings.Split(name, "/")
	for i := 1; i < len(parts); i++ {
		info, err := root.Lstat(strings.Join(parts[:i], "/"))
		if err != nil || !info.IsDir() {
			return nil, ErrSecretNotFound
		}
	}
	observation, err := root.Lstat(name)
	if err != nil || !observation.Mode().IsRegular() {
		return nil, ErrSecretNotFound
	}
	file, err := openRootedFile(root, name)
	if err != nil {
		return nil, ErrSecretNotFound
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, observation) || !singleLink(file) || info.Size() > maxSecretBytes {
		return nil, ErrSecretNotFound
	}
	value, err := io.ReadAll(io.LimitReader(file, maxSecretBytes+1))
	if err != nil || len(value) > maxSecretBytes {
		clear(value)
		return nil, ErrSecretNotFound
	}
	if len(value) == 0 {
		return nil, ErrEmptySecret
	}
	return value, nil
}
