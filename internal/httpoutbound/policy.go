// Package httpoutbound binds one statically declared HTTPS operation to a
// deployment grant and executes it over an attempt-owned single connection.
package httpoutbound

import (
	"errors"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

// Scope identifies the Configuration covered by a deployment grant.
type Scope struct {
	WorkspaceID     uint64
	ConfigurationID uint64
}

// Grant permits one exact operation and constrains its peer and trust profile.
// CredentialRef, if present, must provision the outbound Basic purpose for
// this grant. It is an opaque reference and carries no credential material.
type Grant struct {
	Scope         Scope
	URL           string
	Query         []configurationversion.FixedQueryParameter
	Method        string
	Allowed       []netip.Prefix
	TrustProfile  string
	CredentialRef string
}

type grantKey struct {
	scope  Scope
	url    string
	method string
}

type grantRule struct {
	allowed       []netip.Prefix
	trustProfile  string
	credentialRef string
}

// Policy is a detached, immutable collection of grants and out-of-scope
// networks. The zero value denies all operations.
type Policy struct {
	grants   map[grantKey]grantRule
	denied   []netip.Prefix
	resolver *DNSResolver
}

var (
	errInvalidPolicy     = errors.New("invalid outbound deployment policy")
	errDestinationDenied = errors.New("outbound destination denied")
	errInvalidPins       = errors.New("invalid outbound trust or credential pin")
)

// NewPolicy validates exact grants. Additional denied networks are deployment
// infrastructure, management or other ranges that no grant can override.
func NewPolicy(grants []Grant, denied []netip.Prefix, resolver *DNSResolver) (*Policy, error) {
	policy := &Policy{grants: make(map[grantKey]grantRule, len(grants)), denied: slices.Clone(denied), resolver: resolver}
	if !validPrefixes(policy.denied) {
		return nil, errInvalidPolicy
	}
	for _, grant := range grants {
		if grant.Scope.WorkspaceID == 0 || grant.Scope.ConfigurationID == 0 || strings.TrimSpace(grant.TrustProfile) == "" ||
			len(grant.Allowed) == 0 || len(grant.Allowed) > 32 || !validPrefixes(grant.Allowed) ||
			!validOperation(grant.Method, len(grant.Query)) {
			return nil, errInvalidPolicy
		}
		endpoint, err := configurationversion.CanonicalHandlerEndpoint(grant.URL, grant.Query)
		if err != nil {
			return nil, errInvalidPolicy
		}
		key := grantKey{grant.Scope, endpoint.String(), grant.Method}
		if _, duplicate := policy.grants[key]; duplicate {
			return nil, errInvalidPolicy
		}
		policy.grants[key] = grantRule{slices.Clone(grant.Allowed), grant.TrustProfile, grant.CredentialRef}
	}
	return policy, nil
}

func validPrefixes(prefixes []netip.Prefix) bool {
	for _, prefix := range prefixes {
		if !prefix.IsValid() || prefix != prefix.Masked() || prefix.Addr().Is4In6() {
			return false
		}
	}
	return true
}

func validOperation(method string, queryCount int) bool {
	return method == "GET" || method == "POST" && queryCount == 0
}

// Binding is the checked declarative operation. It performs no network I/O.
// The deployment composition supplies its named CA and credential pins.
type Binding struct {
	target      url.URL
	port        uint16
	method      string
	accept      string
	contentType string
	rule        grantRule
	policy      *Policy
}

// TrustProfile names the deployment CA profile for the binding.
func (b Binding) TrustProfile() string { return b.rule.trustProfile }

// CredentialRef returns the opaque outbound Basic reference, or the empty
// string for a grant that requires no authentication.
func (b Binding) CredentialRef() string { return b.rule.credentialRef }

// Match binds the exact scoped operation and rejects known-denied numeric
// endpoints before listener startup. It does not resolve or probe an upstream.
func (p *Policy) Match(scope Scope, input configurationversion.HTTPRequestReplySettings) (Binding, error) {
	target, err := configurationversion.CanonicalHandlerEndpoint(input.URL, input.Query)
	if p == nil || err != nil || !validOperation(input.Method, len(input.Query)) ||
		!validMediaType(input.Accept) || !validMediaType(input.ContentType) ||
		input.Method == "GET" && input.ContentType != "" {
		return Binding{}, errDestinationDenied
	}
	rule, ok := p.grants[grantKey{scope, target.String(), input.Method}]
	if !ok || !credentialMatches(rule, input.Auth) {
		return Binding{}, errDestinationDenied
	}
	if ip, err := netip.ParseAddr(target.Hostname()); err == nil {
		if !p.peerAllowed(ip, rule.allowed) {
			return Binding{}, errDestinationDenied
		}
	} else if p.resolver == nil || !p.resolver.peer.IsValid() {
		return Binding{}, errDestinationDenied
	}
	port, err := strconv.ParseUint(target.Port(), 10, 16)
	if err != nil || port == 0 {
		return Binding{}, errDestinationDenied
	}
	return Binding{
		target: target, port: uint16(port), method: input.Method, accept: input.Accept,
		contentType: input.ContentType, rule: rule, policy: p,
	}, nil
}

func validMediaType(mediaType string) bool {
	switch mediaType {
	case "", "application/json", "text/plain; charset=utf-8", "application/octet-stream":
		return true
	default:
		return false
	}
}

func credentialMatches(rule grantRule, auth *configurationversion.HTTPHandlerAuth) bool {
	if rule.credentialRef == "" {
		return auth == nil || auth.Mode == "none" && auth.SecretRef == ""
	}
	return auth != nil && auth.Mode == "basic" && auth.SecretRef == rule.credentialRef
}

var specialPeerRanges = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.100.100.200/32"), // cloud metadata
	netip.MustParsePrefix("240.0.0.0/4"),        // reserved and limited broadcast
	netip.MustParsePrefix("::/96"),              // deprecated IPv4-compatible addresses
	netip.MustParsePrefix("64:ff9b::/96"),       // NAT64
	netip.MustParsePrefix("64:ff9b:1::/48"),     // local-use NAT64
	netip.MustParsePrefix("2001::/32"),          // Teredo
	netip.MustParsePrefix("2002::/16"),          // 6to4
	netip.MustParsePrefix("fd00:ec2::254/128"),  // cloud IPv6 metadata
}

func (p *Policy) peerAllowed(ip netip.Addr, allowed []netip.Prefix) bool {
	if ip.Zone() != "" {
		return false
	}
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() &&
		!containsPeer(specialPeerRanges, ip) && !containsPeer(p.denied, ip) && containsPeer(allowed, ip)
}

func containsPeer(prefixes []netip.Prefix, ip netip.Addr) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
