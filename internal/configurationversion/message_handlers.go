package configurationversion

import (
	"cmp"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HandlerType identifies a declared Runtime Message Handler variant.
type HandlerType string

// HandlerTypeHTTPRequestReply selects the HTTP Request–Reply variant.
const HandlerTypeHTTPRequestReply HandlerType = "http-request-reply"

// HandlerDefinition defines one typed Handler binding by ID.
type HandlerDefinition struct {
	ID               string                    `json:"id"`
	Type             HandlerType               `json:"type"`
	HTTPRequestReply *HTTPRequestReplySettings `json:"httpRequestReply,omitempty"`
}

// HTTPRequestReplySettings is the declarative HTTPS request–reply variant.
type HTTPRequestReplySettings struct {
	URL         string                `json:"url"`
	Method      string                `json:"method"`
	Query       []FixedQueryParameter `json:"query,omitempty"`
	ContentType string                `json:"contentType,omitempty"`
	Accept      string                `json:"accept,omitempty"`
	TimeoutMS   *uint32               `json:"timeoutMs,omitempty"`
	Auth        *HTTPHandlerAuth      `json:"auth,omitempty"`
}

// FixedQueryParameter is a literal GET parameter, independent of input messages.
type FixedQueryParameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// HTTPHandlerAuth identifies the outbound authentication mode and opaque reference.
type HTTPHandlerAuth struct {
	Mode      string `json:"mode"`
	SecretRef string `json:"secretRef,omitempty"`
}

const (
	legacyHandlerRef   = "legacy"
	maximumHandlers    = 16
	maximumEndpointLen = 2048
	defaultTimeoutMS   = 3000
)

// CloneHandlerDefinitions copies the declaration list and all its mutable children.
func CloneHandlerDefinitions(handlers []HandlerDefinition) []HandlerDefinition {
	copy := slices.Clone(handlers)
	for index := range copy {
		if variant := copy[index].HTTPRequestReply; variant != nil {
			settings := *variant
			settings.Query = slices.Clone(settings.Query)
			if settings.TimeoutMS != nil {
				timeout := *settings.TimeoutMS
				settings.TimeoutMS = &timeout
			}
			if settings.Auth != nil {
				auth := *settings.Auth
				settings.Auth = &auth
			}
			copy[index].HTTPRequestReply = &settings
		}
	}
	return copy
}

// NormalizeMessageHandlers validates and detaches the complete Handler/Routing pair.
// Legacy pairs without declarations retain DP-005 shape-only validation.
func NormalizeMessageHandlers(handlers []HandlerDefinition, routing *RoutingSettings) ([]HandlerDefinition, *RoutingSettings, error) {
	return normalizeMessageHandlers(DefaultRoutingValidator{}, handlers, routing, false)
}

func normalizeMessageHandlers(validator RoutingValidator, handlers []HandlerDefinition, routing *RoutingSettings, clearing bool) ([]HandlerDefinition, *RoutingSettings, error) {
	normalizedRouting, err := validator.Validate(routing)
	if err != nil {
		return nil, nil, err
	}
	if len(handlers) == 0 && !clearing {
		return nil, normalizedRouting, nil
	}
	if len(handlers) > maximumHandlers {
		return nil, nil, handlerValidationError("handlers", "must not contain more than 16 Handlers")
	}
	if normalizedRouting == nil && len(handlers) != 0 {
		return nil, nil, handlerValidationError("routing", "must be present with Handler declarations")
	}

	normalized := CloneHandlerDefinitions(handlers)
	bindings := make(map[string]bool, len(normalized))
	for index := range normalized {
		definition := &normalized[index]
		definition.ID = strings.TrimSpace(definition.ID)
		if !validRoutingIdentifier(definition.ID) || definition.ID == legacyHandlerRef {
			return nil, nil, handlerValidationError("handlers.id", "must be a valid, non-reserved Handler identifier")
		}
		if _, exists := bindings[definition.ID]; exists {
			return nil, nil, handlerValidationError("handlers.id", "must be unique")
		}
		bindings[definition.ID] = false
		if definition.Type != HandlerTypeHTTPRequestReply || definition.HTTPRequestReply == nil {
			return nil, nil, handlerValidationError("handlers.type", "must select a supported Handler variant")
		}
		if err := normalizeHTTPRequestReply(definition.HTTPRequestReply); err != nil {
			return nil, nil, err
		}
	}
	if err := validateHandlerBindings(normalizedRouting, bindings); err != nil {
		return nil, nil, err
	}
	if len(normalized) == 0 {
		normalized = nil
	}
	return normalized, normalizedRouting, nil
}

func validateHandlerBindings(routing *RoutingSettings, bindings map[string]bool) error {
	if routing == nil {
		return nil
	}
	bind := func(ref string) bool {
		if ref == legacyHandlerRef {
			return true
		}
		if _, exists := bindings[ref]; !exists {
			return false
		}
		bindings[ref] = true
		return true
	}
	for _, route := range routing.Routes {
		if route.Enabled && !bind(route.HandlerRef) {
			return handlerValidationError("routing.routes.handlerRef", "must select a declared or built-in Handler")
		}
	}
	if routing.DefaultHandlerRef != "" && !bind(routing.DefaultHandlerRef) {
		return handlerValidationError("routing.defaultHandlerRef", "must select a declared or built-in Handler")
	}
	for _, used := range bindings {
		if !used {
			return handlerValidationError("handlers", "every Handler must be used by an enabled Route or the default")
		}
	}
	return nil
}

func normalizeHTTPRequestReply(settings *HTTPRequestReplySettings) error {
	prefix := "handlers.httpRequestReply."
	switch settings.Method {
	case "GET":
		if settings.ContentType != "" {
			return handlerValidationError(prefix+"contentType", "is only permitted for POST")
		}
	case "POST":
		if len(settings.Query) != 0 {
			return handlerValidationError(prefix+"query", "is only permitted for GET")
		}
	default:
		return handlerValidationError(prefix+"method", "must be GET or POST")
	}
	if !validHandlerMediaType(settings.ContentType) {
		return handlerValidationError(prefix+"contentType", "must select a supported media type")
	}
	if !validHandlerMediaType(settings.Accept) {
		return handlerValidationError(prefix+"accept", "must select a supported media type")
	}

	endpoint, err := CanonicalHandlerEndpoint(settings.URL, settings.Query)
	if err != nil {
		return err
	}
	endpoint.RawQuery = ""
	settings.URL = endpoint.String()
	slices.SortFunc(settings.Query, func(first, second FixedQueryParameter) int {
		return cmp.Compare(first.Name, second.Name)
	})

	if settings.TimeoutMS == nil {
		timeout := uint32(defaultTimeoutMS)
		settings.TimeoutMS = &timeout
	}
	if *settings.TimeoutMS < 100 || *settings.TimeoutMS > 10000 {
		return handlerValidationError(prefix+"timeoutMs", "must be between 100 and 10000")
	}
	if settings.Auth == nil {
		return nil
	}
	switch settings.Auth.Mode {
	case "none":
		if settings.Auth.SecretRef != "" {
			return handlerValidationError(prefix+"auth.secretRef", "is only permitted for Basic authentication")
		}
	case "basic":
		return validateSecretReference(settings.Auth.SecretRef, prefix+"auth.secretRef")
	default:
		return handlerValidationError(prefix+"auth.mode", "must be none or basic")
	}
	return nil
}

func validHandlerMediaType(value string) bool {
	switch value {
	case "", "application/json", "text/plain; charset=utf-8", "application/octet-stream":
		return true
	default:
		return false
	}
}

// CanonicalHandlerEndpoint validates and canonicalizes a static HTTPS target and
// fixed query. Both authoring and deployment policy use this same parser.
func CanonicalHandlerEndpoint(rawURL string, query []FixedQueryParameter) (url.URL, error) {
	prefix := "handlers.httpRequestReply."
	invalidURL := handlerValidationError(prefix+"url", "must be a canonical static HTTPS URL")
	if len(rawURL) > maximumEndpointLen || strings.ContainsAny(rawURL, "%?#\\{}") {
		return url.URL{}, invalidURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" ||
		parsed.Opaque != "" || parsed.User != nil || parsed.EscapedPath() != parsed.Path {
		return url.URL{}, invalidURL
	}
	host, port, ok := endpointAuthority(parsed)
	if !ok {
		return url.URL{}, invalidURL
	}
	path := parsed.Path
	if path == "" {
		path = "/"
	}
	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if segment == "." || segment == ".." {
			return url.URL{}, invalidURL
		}
	}
	if strings.Contains(path, "//") {
		return url.URL{}, invalidURL
	}
	if len(query) > 8 {
		return url.URL{}, handlerValidationError(prefix+"query", "must not contain more than eight parameters")
	}
	values := make(url.Values, len(query))
	for _, pair := range query {
		if !validRoutingIdentifier(pair.Name) || len(pair.Name) > 64 || values.Has(pair.Name) ||
			len(pair.Value) > 256 || !utf8.ValidString(pair.Value) || strings.ContainsFunc(pair.Value, unicode.IsControl) {
			return url.URL{}, handlerValidationError(prefix+"query", "must contain unique identifiers and bounded UTF-8 values")
		}
		values.Set(pair.Name, pair.Value)
	}
	queryString := strings.ReplaceAll(values.Encode(), "+", "%20")
	endpoint := url.URL{Scheme: "https", Host: net.JoinHostPort(host, port), Path: path, RawQuery: queryString}
	if len(endpoint.String()) > maximumEndpointLen {
		return url.URL{}, handlerValidationError(prefix+"url", "must not exceed 2048 bytes with the fixed query")
	}
	return endpoint, nil
}

func endpointAuthority(endpoint *url.URL) (string, string, bool) {
	host := endpoint.Hostname()
	port := endpoint.Port()
	address, ipErr := netip.ParseAddr(host)
	if ipErr == nil {
		// An IPv6 literal must be bracketed, and a DNS name or IPv4 literal must not be.
		if strings.HasPrefix(endpoint.Host, "[") != address.Is6() {
			return "", "", false
		}
		host = address.Unmap().String()
	} else {
		// A string of digits/dots is an IPv4 lookalike, not a DNS identity.
		if !validHostname(host) || strings.Trim(host, "0123456789.") == "" || strings.HasPrefix(endpoint.Host, "[") {
			return "", "", false
		}
		host = strings.ToLower(strings.TrimSuffix(host, "."))
	}
	if port == "" {
		if strings.HasSuffix(endpoint.Host, ":") {
			return "", "", false
		}
		return host, "443", true
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return "", "", false
	}
	return host, strconv.FormatUint(number, 10), true
}

func handlerValidationError(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}
