package main

import (
	"errors"
	"os"
	"strings"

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
	deps := &runtime.DependencyBindings{
		SecretResolver: empty, LegacyMessageHandler: message.NewEchoHandler(),
		OutboundLimiter: runtime.NewOutboundLimiter(),
	}
	root, rootSet := os.LookupEnv("UWP_RUNTIME_SECRETS_ROOT")
	manifest, manifestSet := os.LookupEnv("UWP_RUNTIME_SECRETS_MANIFEST")
	policyRef, policySet := os.LookupEnv("UWP_RUNTIME_OUTBOUND_POLICY")
	if !rootSet && !manifestSet && !policySet {
		return deps, nil
	}
	if !rootSet || !manifestSet || policySet && strings.TrimSpace(policyRef) == "" {
		return nil, errors.New("incomplete Runtime secret deployment")
	}
	deployment, err := secretresolver.NewDeployment(root, manifest)
	if err != nil {
		return nil, err
	}
	deps.PrepareSecrets = runtimepilot.AttemptSecrets(deployment)
	if policySet {
		deps.PrepareHandlers = runtimepilot.PrepareOutbound(deployment, policyRef)
	}
	return deps, nil
}
