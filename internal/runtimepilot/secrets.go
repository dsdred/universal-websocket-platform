package runtimepilot

import (
	"context"

	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

// AttemptSecrets preflights exact TLS and API-key material before the Host can
// bind. The same pinned bytes feed TLS and later WebSocket handshakes.
func AttemptSecrets(deployment *secretresolver.Deployment) func(context.Context, runtimeconfig.Snapshot) (secretresolver.Resolver, error) {
	return func(ctx context.Context, snapshot runtimeconfig.Snapshot) (secretresolver.Resolver, error) {
		tls := snapshot.Listener().TLS
		for _, provider := range snapshot.Authentication().Providers {
			if provider.Enabled && provider.APIKey != nil {
				pinned, err := deployment.Pin(ctx, tls.CertificateRef, tls.PrivateKeyRef, provider.APIKey.SecretRef)
				if err != nil {
					return nil, err
				}
				key, err := pinned.Resolve(ctx, provider.APIKey.SecretRef)
				if err != nil {
					return nil, err
				}
				defer clear(key.Value)
				if len(key.Value) > 4096 {
					return nil, secretresolver.ErrInvalidSecretReference
				}
				for _, c := range key.Value {
					if c < 0x21 || c >= 0x7f {
						return nil, secretresolver.ErrInvalidSecretReference
					}
				}
				return pinned, nil
			}
		}
		return nil, errProfile
	}
}
