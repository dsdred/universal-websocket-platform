package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainmentcomposition"
)

const runtimeDescriptorEnv = "UWP_RUNTIME_CONTAINMENT_DESCRIPTOR"
const maxRuntimeDescriptorBytes = 8192

var errRuntimeDescriptor = errors.New("invalid or inaccessible Runtime containment descriptor")

func provisionRuntimeContainment(root string, output io.Writer) error {
	descriptor, err := runtimecontainment.Provision(root)
	if err != nil {
		return errRuntimeDescriptor
	}
	return json.NewEncoder(output).Encode(descriptor)
}

func configuredRuntimeContainment(ctx context.Context) (*runtimecontainmentcomposition.GenerationGate, *runtimecontainment.ActiveAuthority, error) {
	path, configured := os.LookupEnv(runtimeDescriptorEnv)
	if !configured {
		return nil, nil, nil
	}
	descriptor, err := readRuntimeDescriptor(path)
	if err != nil {
		return nil, nil, err
	}
	domain, err := runtimecontainment.ParseDomain(descriptor.ExpectedDomain)
	if err != nil {
		return nil, nil, errRuntimeDescriptor
	}
	result := runtimecontainment.AcquireProcessContainment(domain, descriptor)
	gate, err := runtimecontainmentcomposition.NewGenerationGate(ctx, domain, result)
	authority, _ := result.Authority()
	return gate, authority, err
}

func readRuntimeDescriptor(path string) (runtimecontainment.LocalConfig, error) {
	var descriptor runtimecontainment.LocalConfig
	if !filepath.IsAbs(path) {
		return descriptor, errRuntimeDescriptor
	}
	specified, err := os.Lstat(path)
	if err != nil || !specified.Mode().IsRegular() {
		return descriptor, errRuntimeDescriptor
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return descriptor, errRuntimeDescriptor
	}
	file, err := os.Open(resolved)
	if err != nil {
		return descriptor, errRuntimeDescriptor
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !os.SameFile(specified, info) || info.Size() > maxRuntimeDescriptorBytes ||
		runtimecontainment.ValidateDescriptorFile(file) != nil {
		return descriptor, errRuntimeDescriptor
	}
	limit := &io.LimitedReader{R: file, N: maxRuntimeDescriptorBytes + 1}
	decoder := json.NewDecoder(limit)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&descriptor); err != nil {
		return descriptor, errRuntimeDescriptor
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF || limit.N == 0 {
		return descriptor, errRuntimeDescriptor
	}
	root, err := filepath.EvalSymlinks(descriptor.RootDir)
	if err != nil || !filepath.IsAbs(root) {
		return descriptor, errRuntimeDescriptor
	}
	if relative, err := filepath.Rel(root, resolved); err == nil &&
		relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return descriptor, errRuntimeDescriptor
	}
	return descriptor, nil
}
func watchRuntimeContainment(ctx context.Context, gate *runtimecontainmentcomposition.GenerationGate) <-chan struct{} {
	if gate == nil {
		return nil
	}
	lost := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if _, err := gate.Current(ctx); err != nil && ctx.Err() == nil {
					close(lost)
					return
				}
			}
		}
	}()
	return lost
}
