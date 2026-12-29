package configurationversion

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"unicode/utf8"

	httpapi "github.com/dsdred/universal-websocket-platform/internal/http"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
)

const messageHandlersPath = "/api/v1/workspaces/{workspaceID}/configurations/{configurationID}/versions/{versionID}/message-handlers"

type versionSummary struct {
	ConfigurationVersion
	HandlerSummary *handlerSummary `json:"handlerSummary,omitempty"`
}

type handlerSummary struct {
	Type  HandlerType `json:"type"`
	Count int         `json:"count"`
}

func summarizeVersion(version ConfigurationVersion) versionSummary {
	result := versionSummary{ConfigurationVersion: version}
	if len(version.Handlers) != 0 {
		result.HandlerSummary = &handlerSummary{
			Type: HandlerTypeHTTPRequestReply, Count: len(version.Handlers),
		}
	}
	return result
}

func (h *Handler) readMessageHandlers(w http.ResponseWriter, r *http.Request) {
	if !requireHandlerOperator(w, r) {
		return
	}
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}

	settings, err := h.service.ReadMessageHandlers(r.Context(), workspaceID, configurationID, versionID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, settings)
}

func (h *Handler) updateMessageHandlers(w http.ResponseWriter, r *http.Request) {
	if !requireHandlerOperator(w, r) {
		return
	}
	workspaceID, configurationID, ok := requestIDs(w, r)
	if !ok {
		return
	}
	versionID, ok := pathID(w, r, "versionID", "Invalid version ID")
	if !ok {
		return
	}
	// Both sections must be intentionally supplied. A null Routing section
	// selects the legacy absent-Routing behavior, and [] clears declarations.
	var input struct {
		Handlers *[]HandlerDefinition `json:"handlers"`
		Routing  json.RawMessage      `json:"routing"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil || decodeHandlerAuthoringJSON(body, &input) != nil || input.Handlers == nil || input.Routing == nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	var routing *RoutingSettings
	// Routing was screened for duplicate keys and exact spelling above. It
	// still needs the typed decoder's structural unknown-field check.
	if !bytes.Equal(input.Routing, []byte("null")) && decodeHandlerAuthoringJSON(input.Routing, &routing) != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}
	settings, err := h.service.UpdateMessageHandlers(r.Context(), workspaceID, configurationID, versionID,
		MessageHandlerSettings{Handlers: *input.Handlers, Routing: routing})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, settings)
}

func requireHandlerOperator(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	principal, ok := operatorsecurity.PrincipalFromContext(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Operator login required")
		return false
	}
	if principal.ID != "operator" {
		httpapi.WriteError(w, http.StatusForbidden, "forbidden", "Operator access denied")
		return false
	}
	return true
}

var errInvalidAuthoringJSON = errors.New("invalid Handler authoring JSON")

func decodeHandlerAuthoringJSON(body []byte, target any) error {
	if body = bytes.TrimSpace(body); len(body) == 0 || body[0] != '{' || !utf8.Valid(body) || !validUnicodeEscapes(body) {
		return errInvalidAuthoringJSON
	}
	if err := inspectAuthoringJSON(json.NewDecoder(bytes.NewReader(body)), 0); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return errInvalidAuthoringJSON
	}
	return nil
}

// Inspect exact key spelling and duplicates before the typed decoder resolves
// where each field is allowed. encoding/json alone accepts case aliases.
func inspectAuthoringJSON(decoder *json.Decoder, depth int) error {
	if depth > 12 {
		return errInvalidAuthoringJSON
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
			if !ok || !authoringKey(name) {
				return errInvalidAuthoringJSON
			}
			if _, duplicate := seen[name]; duplicate {
				return errInvalidAuthoringJSON
			}
			seen[name] = struct{}{}
			if err := inspectAuthoringJSON(decoder, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for decoder.More() {
			if err := inspectAuthoringJSON(decoder, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = decoder.Token()
	return err
}

func authoringKey(name string) bool {
	switch name {
	case "handlers", "routing", "id", "type", "httpRequestReply",
		"url", "method", "query", "name", "value", "contentType", "accept", "timeoutMs", "auth", "mode", "secretRef",
		"routes", "defaultHandlerRef", "enabled", "priority", "matchers", "handlerRef", "sourceVersionId":
		return true
	default:
		return false
	}
}

func validUnicodeEscapes(data []byte) bool {
	for index := 0; index+1 < len(data); index++ {
		if data[index] != '\\' {
			continue
		}
		index++
		if data[index] != 'u' {
			continue
		}
		runeValue, ok := jsonUnicodeEscape(data[index:])
		if !ok || runeValue >= 0xDC00 && runeValue <= 0xDFFF {
			return false
		}
		index += 4
		if runeValue >= 0xD800 && runeValue <= 0xDBFF {
			if index+1 >= len(data) || data[index+1] != '\\' {
				return false
			}
			low, ok := jsonUnicodeEscape(data[index+2:])
			if !ok || low < 0xDC00 || low > 0xDFFF {
				return false
			}
			index += 6
		}
	}
	return true
}

// jsonUnicodeEscape reads the u and four digits after a JSON backslash.
func jsonUnicodeEscape(data []byte) (uint64, bool) {
	if len(data) < 5 || data[0] != 'u' {
		return 0, false
	}
	value, err := strconv.ParseUint(string(data[1:5]), 16, 16)
	return value, err == nil
}
