package runtimepilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"unicode/utf8"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
	"github.com/dsdred/universal-websocket-platform/internal/httpoutbound"
	"github.com/dsdred/universal-websocket-platform/internal/secretresolver"
)

const maximumOutboundPolicyBytes = 64 << 10

// errOutboundPolicy is the safe startup category for a rejected deployment
// policy. It contains no endpoint, address, reference or document text.
var errOutboundPolicy = errors.New("outbound policy rejected")

type outboundPolicyDocument struct {
	Schema        string                 `json:"schema"`
	Version       uint32                 `json:"version"`
	DNS           string                 `json:"dns"`
	Denied        []string               `json:"denied"`
	TrustProfiles []outboundTrustProfile `json:"trustProfiles"`
	Grants        []outboundGrant        `json:"grants"`
}

type outboundTrustProfile struct {
	Name           string `json:"name"`
	CertificateRef string `json:"certificateRef"`
}

type outboundGrant struct {
	WorkspaceID     uint64                                     `json:"workspaceId"`
	ConfigurationID uint64                                     `json:"configurationId"`
	URL             string                                     `json:"url"`
	Query           []configurationversion.FixedQueryParameter `json:"query"`
	Method          string                                     `json:"method"`
	Allowed         []string                                   `json:"allowed"`
	TrustProfile    string                                     `json:"trustProfile"`
	CredentialRef   string                                     `json:"credentialRef"`
}

type parsedOutboundPolicy struct {
	policy       *httpoutbound.Policy
	certificates map[string]string
}

func loadOutboundPolicy(ctx context.Context, deployment *secretresolver.Deployment, policyRef string) (parsedOutboundPolicy, error) {
	if deployment == nil || secretresolver.ValidateReference(policyRef) != nil {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	if err := ctx.Err(); err != nil {
		return parsedOutboundPolicy{}, err
	}
	pinned, err := deployment.Pin(ctx, policyRef)
	if err != nil {
		return parsedOutboundPolicy{}, err
	}
	secret, err := pinned.Resolve(ctx, policyRef)
	if err != nil {
		return parsedOutboundPolicy{}, err
	}
	defer clear(secret.Value)
	if len(secret.Value) > maximumOutboundPolicyBytes {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	return parseOutboundPolicy(secret.Value)
}

func parseOutboundPolicy(raw []byte) (parsedOutboundPolicy, error) {
	if err := rejectAmbiguousJSON(raw); err != nil {
		return parsedOutboundPolicy{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimSpace(raw)))
	decoder.DisallowUnknownFields()
	var document outboundPolicyDocument
	if err := decoder.Decode(&document); err != nil {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	if document.Schema != "uwp.outbound-policy" || document.Version != 1 {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	peer, err := netip.ParseAddrPort(document.DNS)
	if err != nil {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	resolver, err := httpoutbound.NewDNSResolver(peer)
	if err != nil {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	denied, err := parsePrefixes(document.Denied)
	if err != nil {
		return parsedOutboundPolicy{}, err
	}
	certificates := make(map[string]string, len(document.TrustProfiles))
	for _, profile := range document.TrustProfiles {
		if profile.Name == "" || certificates[profile.Name] != "" || secretresolver.ValidateReference(profile.CertificateRef) != nil {
			return parsedOutboundPolicy{}, errOutboundPolicy
		}
		certificates[profile.Name] = profile.CertificateRef
	}
	grants := make([]httpoutbound.Grant, 0, len(document.Grants))
	for _, grant := range document.Grants {
		if certificates[grant.TrustProfile] == "" || grant.CredentialRef != "" && secretresolver.ValidateReference(grant.CredentialRef) != nil {
			return parsedOutboundPolicy{}, errOutboundPolicy
		}
		allowed, err := parsePrefixes(grant.Allowed)
		if err != nil {
			return parsedOutboundPolicy{}, err
		}
		grants = append(grants, httpoutbound.Grant{
			Scope:         httpoutbound.Scope{WorkspaceID: grant.WorkspaceID, ConfigurationID: grant.ConfigurationID},
			URL:           grant.URL,
			Query:         grant.Query,
			Method:        grant.Method,
			Allowed:       allowed,
			TrustProfile:  grant.TrustProfile,
			CredentialRef: grant.CredentialRef,
		})
	}
	policy, err := httpoutbound.NewPolicy(grants, denied, resolver)
	if err != nil {
		return parsedOutboundPolicy{}, errOutboundPolicy
	}
	return parsedOutboundPolicy{policy: policy, certificates: certificates}, nil
}

func parsePrefixes(values []string) ([]netip.Prefix, error) {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefix, err := netip.ParsePrefix(value)
		if err != nil || prefix != prefix.Masked() {
			return nil, errOutboundPolicy
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes, nil
}

func rejectAmbiguousJSON(raw []byte) error {
	if len(bytes.TrimSpace(raw)) == 0 || !utf8.Valid(raw) {
		return errOutboundPolicy
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if err := walkJSON(decoder, 0); err != nil {
		return errOutboundPolicy
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errOutboundPolicy
	}
	return nil
}

func walkJSON(decoder *json.Decoder, depth int) error {
	if depth > 8 {
		return errOutboundPolicy
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := make(map[string]struct{})
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok {
				return errOutboundPolicy
			}
			if _, duplicate := seen[name]; duplicate {
				return errOutboundPolicy
			}
			seen[name] = struct{}{}
			if err := walkJSON(decoder, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for decoder.More() {
			if err := walkJSON(decoder, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = decoder.Token()
	return err
}
