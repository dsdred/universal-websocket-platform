package configurationversion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	httpapi "github.com/dsdred/universal-websocket-platform/internal/http"
)

type versionOperations interface {
	Create(ctx context.Context, workspaceID, configurationID uint64) (ConfigurationVersion, error)
	CreateFromVersion(ctx context.Context, workspaceID, configurationID, sourceID uint64) (ConfigurationVersion, error)
	ReadMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64) (MessageHandlerSettings, error)
	UpdateMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64, settings MessageHandlerSettings) (MessageHandlerSettings, error)
	UpdateRouting(ctx context.Context, workspaceID, configurationID, versionID uint64, settings *RoutingSettings) (ConfigurationVersion, error)
	UpdateAuthentication(ctx context.Context, workspaceID, configurationID, versionID uint64, settings AuthenticationSettings) (ConfigurationVersion, error)
	UpdateTimeouts(ctx context.Context, workspaceID, configurationID, versionID uint64, settings TimeoutSettings) (ConfigurationVersion, error)
	UpdateTLS(ctx context.Context, workspaceID, configurationID, versionID uint64, settings TLSSettings) (ConfigurationVersion, error)
	UpdateListener(ctx context.Context, workspaceID, configurationID, versionID uint64, settings ListenerSettings) (ConfigurationVersion, error)
	Archive(ctx context.Context, workspaceID, configurationID, versionID uint64) (ConfigurationVersion, error)
	Publish(ctx context.Context, workspaceID, configurationID, versionID uint64) (ConfigurationVersion, error)
	List(ctx context.Context, workspaceID, configurationID uint64) ([]ConfigurationVersion, error)
}

// Handler exposes Configuration Version operations over HTTP.
type Handler struct {
	service versionOperations
}

type timeoutSettingsRequest struct {
	HandshakeSeconds *uint32 `json:"handshakeSeconds"`
	ReadSeconds      *uint32 `json:"readSeconds"`
	WriteSeconds     *uint32 `json:"writeSeconds"`
	IdleSeconds      *uint32 `json:"idleSeconds"`
}

const (
	defaultAPIKeyHeader        = "X-API-Key"
	defaultJWTClockSkewSeconds = 60
	defaultBasicRealm          = "Universal WebSocket Platform"
)

type authenticationSettingsRequest struct {
	Enabled   bool                            `json:"enabled"`
	Providers []authenticationProviderRequest `json:"providers"`
}

type routingSettingsRequest struct {
	Routes            []routeRequest `json:"routes"`
	DefaultHandlerRef string         `json:"defaultHandlerRef,omitempty"`
}

type routeRequest struct {
	ID         string           `json:"id"`
	Enabled    bool             `json:"enabled"`
	Priority   uint32           `json:"priority"`
	Matchers   []matcherRequest `json:"matchers"`
	HandlerRef string           `json:"handlerRef"`
}

type matcherRequest struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type authenticationProviderRequest struct {
	Name     string                     `json:"name"`
	Type     AuthenticationProviderType `json:"type"`
	Enabled  bool                       `json:"enabled"`
	Priority uint32                     `json:"priority"`
	APIKey   *apiKeySettingsRequest     `json:"apiKey,omitempty"`
	JWT      *jwtSettingsRequest        `json:"jwt,omitempty"`
	Basic    *basicSettingsRequest      `json:"basic,omitempty"`
}

type apiKeySettingsRequest struct {
	Header    *string `json:"header"`
	SecretRef string  `json:"secretRef"`
}

type basicSettingsRequest struct {
	Realm     *string `json:"realm"`
	SecretRef string  `json:"secretRef"`
}

type jwtSettingsRequest struct {
	SigningKeys       []JWTSigningKey    `json:"signingKeys"`
	AllowedAlgorithms []JWTAlgorithm     `json:"allowedAlgorithms"`
	AllowedIssuers    []string           `json:"allowedIssuers"`
	AllowedAudiences  []string           `json:"allowedAudiences"`
	RequiredClaims    []JWTRequiredClaim `json:"requiredClaims"`
	ClockSkewSeconds  *uint32            `json:"clockSkewSeconds"`
}

// NewHandler creates a Configuration Version HTTP handler.
func NewHandler(service versionOperations) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers nested Configuration Version API routes.
func (h *Handler) RegisterRoutes(router chi.Router) {
	router.Post("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions", h.create)
	router.Get("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions", h.list)
	router.Post("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/publish", h.publish)
	router.Post("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/archive", h.archive)
	router.Put("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/listener", h.updateListener)
	router.Put("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/listener/tls", h.updateTLS)
	router.Put("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/listener/timeouts", h.updateTimeouts)
	router.Put("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/authentication", h.updateAuthentication)
	router.Put("/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/routing", h.updateRouting)
	router.Get(messageHandlersPath, h.readMessageHandlers)
	router.Put(messageHandlersPath, h.updateMessageHandlers)
}

func (h *Handler) updateRouting(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	var request *routingSettingsRequest
	if err := httpapi.DecodeJSON(r, &request); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	version, err := h.service.UpdateRouting(r.Context(), workspaceID, configurationID, versionID, request.settings())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (r *routingSettingsRequest) settings() *RoutingSettings {
	if r == nil {
		return nil
	}

	routing := &RoutingSettings{DefaultHandlerRef: r.DefaultHandlerRef}
	if r.Routes != nil {
		routing.Routes = make([]Route, len(r.Routes))
		for routeIndex, requestRoute := range r.Routes {
			route := Route{
				ID:         requestRoute.ID,
				Enabled:    requestRoute.Enabled,
				Priority:   requestRoute.Priority,
				HandlerRef: requestRoute.HandlerRef,
			}
			if requestRoute.Matchers != nil {
				route.Matchers = make([]Matcher, len(requestRoute.Matchers))
				for matcherIndex, requestMatcher := range requestRoute.Matchers {
					route.Matchers[matcherIndex] = Matcher{
						Type:  MatcherType(requestMatcher.Type),
						Value: requestMatcher.Value,
					}
				}
			}
			routing.Routes[routeIndex] = route
		}
	}
	return routing
}

func (h *Handler) updateAuthentication(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	var request authenticationSettingsRequest
	if err := httpapi.DecodeJSON(r, &request); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	version, err := h.service.UpdateAuthentication(r.Context(), workspaceID, configurationID, versionID, request.settings())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (r authenticationSettingsRequest) settings() AuthenticationSettings {
	providers := make([]AuthenticationProvider, len(r.Providers))
	for index, requestProvider := range r.Providers {
		provider := AuthenticationProvider{
			Name:     requestProvider.Name,
			Type:     requestProvider.Type,
			Enabled:  requestProvider.Enabled,
			Priority: requestProvider.Priority,
		}
		if requestProvider.APIKey != nil {
			header := defaultAPIKeyHeader
			if requestProvider.APIKey.Header != nil {
				header = *requestProvider.APIKey.Header
			}
			provider.APIKey = &APIKeySettings{Header: header, SecretRef: requestProvider.APIKey.SecretRef}
		}
		if requestProvider.JWT != nil {
			clockSkewSeconds := uint32(defaultJWTClockSkewSeconds)
			if requestProvider.JWT.ClockSkewSeconds != nil {
				clockSkewSeconds = *requestProvider.JWT.ClockSkewSeconds
			}
			provider.JWT = &JWTSettings{
				SigningKeys:       append(make([]JWTSigningKey, 0, len(requestProvider.JWT.SigningKeys)), requestProvider.JWT.SigningKeys...),
				AllowedAlgorithms: append(make([]JWTAlgorithm, 0, len(requestProvider.JWT.AllowedAlgorithms)), requestProvider.JWT.AllowedAlgorithms...),
				AllowedIssuers:    append(make([]string, 0, len(requestProvider.JWT.AllowedIssuers)), requestProvider.JWT.AllowedIssuers...),
				AllowedAudiences:  append(make([]string, 0, len(requestProvider.JWT.AllowedAudiences)), requestProvider.JWT.AllowedAudiences...),
				RequiredClaims:    append(make([]JWTRequiredClaim, 0, len(requestProvider.JWT.RequiredClaims)), requestProvider.JWT.RequiredClaims...),
				ClockSkewSeconds:  clockSkewSeconds,
			}
		}
		if requestProvider.Basic != nil {
			realm := defaultBasicRealm
			if requestProvider.Basic.Realm != nil {
				realm = *requestProvider.Basic.Realm
			}
			provider.Basic = &BasicSettings{Realm: realm, SecretRef: requestProvider.Basic.SecretRef}
		}
		providers[index] = provider
	}
	return AuthenticationSettings{Enabled: r.Enabled, Providers: providers}
}

func (h *Handler) updateTimeouts(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	var request timeoutSettingsRequest
	if err := httpapi.DecodeJSON(r, &request); err != nil || request.missingValue() {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	version, err := h.service.UpdateTimeouts(r.Context(), workspaceID, configurationID, versionID, TimeoutSettings{
		HandshakeSeconds: *request.HandshakeSeconds,
		ReadSeconds:      *request.ReadSeconds,
		WriteSeconds:     *request.WriteSeconds,
		IdleSeconds:      *request.IdleSeconds,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (r timeoutSettingsRequest) missingValue() bool {
	return r.HandshakeSeconds == nil || r.ReadSeconds == nil || r.WriteSeconds == nil || r.IdleSeconds == nil
}

func (h *Handler) updateTLS(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	var tls TLSSettings
	if err := httpapi.DecodeJSON(r, &tls); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	version, err := h.service.UpdateTLS(r.Context(), workspaceID, configurationID, versionID, tls)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (h *Handler) updateListener(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	var listener ListenerSettings
	if err := httpapi.DecodeJSON(r, &listener); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	version, err := h.service.UpdateListener(r.Context(), workspaceID, configurationID, versionID, listener)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (h *Handler) archive(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	version, err := h.service.Archive(r.Context(), workspaceID, configurationID, versionID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	version, err := h.service.Publish(r.Context(), workspaceID, configurationID, versionID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, summarizeVersion(version))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}

	var request struct {
		SourceVersionID json.RawMessage `json:"sourceVersionId"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || (len(bytes.TrimSpace(body)) != 0 && decodeHandlerAuthoringJSON(body, &request) != nil) {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	var version ConfigurationVersion
	if request.SourceVersionID == nil {
		version, err = h.service.Create(r.Context(), workspaceID, configurationID)
	} else {
		if !requireHandlerOperator(w, r) {
			return
		}
		var sourceID uint64
		if err := json.Unmarshal(request.SourceVersionID, &sourceID); err != nil || sourceID == 0 {
			httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid source Version ID")
			return
		}
		version, err = h.service.CreateFromVersion(r.Context(), workspaceID, configurationID, sourceID)
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, summarizeVersion(version))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}

	versions, err := h.service.List(r.Context(), workspaceID, configurationID)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	var summaries []versionSummary
	if versions != nil {
		summaries = make([]versionSummary, len(versions))
		for index, version := range versions {
			summaries[index] = summarizeVersion(version)
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, summaries)
}

func requestIDs(w http.ResponseWriter, r *http.Request) (uint64, uint64, bool) {
	workspaceID, ok := pathID(w, r, "workspaceID", "Invalid workspace ID")
	if !ok {
		return 0, 0, false
	}
	configurationID, ok := pathID(w, r, "configurationID", "Invalid configuration ID")
	if !ok {
		return 0, 0, false
	}
	return workspaceID, configurationID, true
}

func pathID(w http.ResponseWriter, r *http.Request, parameter, message string) (uint64, bool) {
	id, err := strconv.ParseUint(chi.URLParam(r, parameter), 10, 64)
	if err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", message)
		return 0, false
	}
	return id, true
}

func writeServiceError(w http.ResponseWriter, err error) {
	var validationError *ValidationError

	switch {
	case errors.As(err, &validationError):
		httpapi.WriteError(w, http.StatusBadRequest, "validation_failed", validationError.Error())
	case errors.Is(err, ErrConfigurationNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "configuration_not_found", "Configuration not found")
	case errors.Is(err, ErrConfigurationVersionNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "version_not_found", "Configuration version not found")
	case errors.Is(err, ErrVersionNotPublishable):
		httpapi.WriteError(w, http.StatusConflict, "version_not_publishable", "Configuration version cannot be published")
	case errors.Is(err, ErrVersionNotArchivable):
		httpapi.WriteError(w, http.StatusConflict, "version_not_archivable", "Configuration version cannot be archived")
	case errors.Is(err, ErrVersionNotEditable):
		httpapi.WriteError(w, http.StatusConflict, "version_not_editable", "Configuration version cannot be edited")
	default:
		httpapi.WriteError(w, http.StatusInternalServerError, "internal_error", "Internal server error")
	}
}
