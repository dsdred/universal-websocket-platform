package main

import (
	"errors"
	"os"

	"github.com/dsdred/universal-websocket-platform/internal/message"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimepilot"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

func runtimeDependencies() (*runtime.DependencyBindings, error) {
	empty, err := secretresolver.NewMemory(nil)
	if err != nil {
		return nil, err
	}
	deps := &runtime.DependencyBindings{SecretResolver: empty, LegacyMessageHandler: message.NewEchoHandler()}
	root, rootSet := os.LookupEnv("UWP_RUNTIME_SECRETS_ROOT")
	manifest, manifestSet := os.LookupEnv("UWP_RUNTIME_SECRETS_MANIFEST")
	if !rootSet && !manifestSet {
		return deps, nil
	}
	if !rootSet || !manifestSet {
		return nil, errors.New("incomplete Runtime secret deployment")
	}
	deployment, err := secretresolver.NewDeployment(root, manifest)
	if err != nil {
		return nil, err
	}
	deps.PrepareSecrets = runtimepilot.AttemptSecrets(deployment)
	return deps, nil
}
