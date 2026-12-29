package runtimepilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/httpreply"
	"github.com/dsdred/universal-websocket-platform/internal/message"
	"github.com/dsdred/universal-websocket-platform/internal/runtime"
	"github.com/dsdred/universal-websocket-platform/internal/runtimeconfig"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

const maximumCredentialBundleBytes = 8 << 10

// PrepareOutbound reloads the versioned deployment policy and pins its CA and
// Basic material for one Attempt. It performs no DNS query or HTTP request.
// The returned handlers close over that attempt-local material.
func PrepareOutbound(deployment *secretresolver.Deployment, policyRef string) runtime.PrepareHandlers {
	return func(ctx context.Context, snapshot runtimeconfig.Snapshot, _ secretresolver.Resolver, admit func(string) httpreply.AdmitFunc) (map[string]message.Handler, error) {
		definitions := snapshot.HandlerDefinitions()
		if len(definitions) == 0 {
			return map[string]message.Handler{}, nil
		}
		if admit == nil {
			return nil, errOutboundPolicy
		}
		loaded, err := loadOutboundPolicy(ctx, deployment, policyRef)
		if err != nil {
			return nil, err
		}
		scope := httpoutbound.Scope{
			WorkspaceID: snapshot.Provenance().WorkspaceID, ConfigurationID: snapshot.Provenance().ConfigurationID,
		}
		reserved := inboundReferences(snapshot)
		reserved[policyRef] = struct{}{}
		bindings := make([]httpoutbound.Binding, len(definitions))
		timeouts := make([]time.Duration, len(definitions))
		needed := make([]string, 0, len(definitions)*2)
		seen := make(map[string]struct{})
		for index, definition := range definitions {
			settings := definition.HTTPRequestReply
			if settings == nil {
				return nil, errOutboundPolicy
			}
			binding, err := loaded.policy.Match(scope, *settings)
			if err != nil {
				return nil, errOutboundPolicy
			}
			certificateRef := loaded.certificates[binding.TrustProfile()]
			credentialRef := binding.CredentialRef()
			if certificateRef == "" || reservedRef(reserved, certificateRef) || reservedRef(reserved, credentialRef) {
				return nil, errOutboundPolicy
			}
			bindings[index] = binding
			timeout := 3 * time.Second
			if settings.TimeoutMS != nil {
				timeout = time.Duration(*settings.TimeoutMS) * time.Millisecond
			}
			timeouts[index] = timeout
			for _, ref := range []string{certificateRef, credentialRef} {
				if ref == "" {
					continue
				}
				if _, exists := seen[ref]; exists {
					continue
				}
				seen[ref] = struct{}{}
				needed = append(needed, ref)
			}
		}
		pinned, err := deployment.Pin(ctx, needed...)
		if err != nil {
			return nil, err
		}
		material := make(map[string][]byte, len(needed))
		defer func() {
			for _, value := range material {
				clear(value)
			}
		}()
		for _, ref := range needed {
			secret, err := pinned.Resolve(ctx, ref)
			if err != nil {
				return nil, err
			}
			material[ref] = secret.Value
		}
		handlers := make(map[string]message.Handler, len(definitions))
		for index, definition := range definitions {
			binding := bindings[index]
			certificate := material[loaded.certificates[binding.TrustProfile()]]
			var credentials *httpoutbound.BasicCredentials
			if binding.CredentialRef() != "" {
				decoded, err := decodeBasicBundle(material[binding.CredentialRef()])
				if err != nil {
					return nil, err
				}
				credentials = &decoded
			}
			operation, err := binding.Pin(bytes.Clone(certificate), credentials)
			if err != nil {
				return nil, errOutboundPolicy
			}
			handler, err := httpreply.New(definition.HTTPRequestReply.Method, timeouts[index], operation, admit(definition.ID))
			if err != nil {
				return nil, errOutboundPolicy
			}
			handlers[definition.ID] = handler
		}
		return handlers, nil
	}
}

func inboundReferences(snapshot runtimeconfig.Snapshot) map[string]struct{} {
	refs := make(map[string]struct{})
	listener := snapshot.Listener().TLS
	reserve(refs, listener.CertificateRef)
	reserve(refs, listener.PrivateKeyRef)
	for _, provider := range snapshot.Authentication().Providers {
		if provider.APIKey != nil {
			reserve(refs, provider.APIKey.SecretRef)
		}
		if provider.Basic != nil {
			reserve(refs, provider.Basic.SecretRef)
		}
		if provider.JWT != nil {
			for _, key := range provider.JWT.SigningKeys {
				reserve(refs, key.SecretRef)
			}
		}
	}
	return refs
}

func reserve(refs map[string]struct{}, ref string) {
	if ref != "" {
		refs[ref] = struct{}{}
	}
}

func reservedRef(refs map[string]struct{}, ref string) bool {
	if ref == "" {
		return false
	}
	_, reserved := refs[ref]
	return reserved
}

func decodeBasicBundle(raw []byte) (httpoutbound.BasicCredentials, error) {
	if len(raw) > maximumCredentialBundleBytes || rejectAmbiguousJSON(raw) != nil {
		return httpoutbound.BasicCredentials{}, errOutboundPolicy
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimSpace(raw)))
	var bundle map[string]*string
	if err := decoder.Decode(&bundle); err != nil || len(bundle) != 2 {
		return httpoutbound.BasicCredentials{}, errOutboundPolicy
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return httpoutbound.BasicCredentials{}, errOutboundPolicy
	}
	username, password := bundle["username"], bundle["password"]
	if username == nil || password == nil {
		return httpoutbound.BasicCredentials{}, errOutboundPolicy
	}
	return httpoutbound.BasicCredentials{Username: *username, Password: *password}, nil
}
