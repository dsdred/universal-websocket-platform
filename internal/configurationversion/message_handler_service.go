package configurationversion

import (
	"context"
)

// MessageHandlerSettings is the protected authoring projection for the atomic pair.
type MessageHandlerSettings struct {
	Handlers []HandlerDefinition `json:"handlers"`
	Routing  *RoutingSettings    `json:"routing"`
}

// ReadMessageHandlers reads the scoped Draft editor or immutable version preview.
func (s *Service) ReadMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64) (MessageHandlerSettings, error) {
	version, err := s.scopedVersion(ctx, workspaceID, configurationID, versionID)
	if err != nil {
		return MessageHandlerSettings{}, err
	}
	switch version.State {
	case Draft, Published, Archived:
		if _, _, err := normalizeMessageHandlers(s.routingValidator, version.Handlers, version.Routing, false); err != nil {
			return MessageHandlerSettings{}, ErrConfigurationVersionNotFound
		}
		return messageHandlerSettings(version), nil
	default:
		return MessageHandlerSettings{}, ErrConfigurationVersionNotFound
	}
}

// UpdateMessageHandlers atomically replaces Handler declarations and Routing on a Draft.
func (s *Service) UpdateMessageHandlers(ctx context.Context, workspaceID, configurationID, versionID uint64, input MessageHandlerSettings) (MessageHandlerSettings, error) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	version, err := s.scopedVersion(ctx, workspaceID, configurationID, versionID)
	if err != nil {
		return MessageHandlerSettings{}, err
	}
	if version.State != Draft {
		return MessageHandlerSettings{}, ErrVersionNotEditable
	}

	version.Handlers, version.Routing, err = normalizeMessageHandlers(
		s.routingValidator, input.Handlers, input.Routing, len(version.Handlers) != 0,
	)
	if err != nil {
		return MessageHandlerSettings{}, err
	}
	version.UpdatedAt = s.now().UTC()
	stored, err := s.repository.Update(version)
	if err != nil {
		return MessageHandlerSettings{}, err
	}
	return messageHandlerSettings(stored), nil
}

// CreateFromVersion creates a detached same-Configuration Draft from an immutable source.
func (s *Service) CreateFromVersion(ctx context.Context, workspaceID, configurationID, sourceID uint64) (ConfigurationVersion, error) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	source, err := s.scopedVersion(ctx, workspaceID, configurationID, sourceID)
	if err != nil {
		return ConfigurationVersion{}, err
	}
	if source.State != Published && source.State != Archived {
		return ConfigurationVersion{}, ErrConfigurationVersionNotFound
	}
	// The verification is read-only. Copy the exact immutable declaration and
	// preserve Routing presence and all other declarative sections.
	if _, _, err := normalizeMessageHandlers(s.routingValidator, source.Handlers, source.Routing, false); err != nil {
		return ConfigurationVersion{}, ErrConfigurationVersionNotFound
	}

	draft := cloneConfigurationVersion(source)
	draft.ID, draft.Number = 0, 0
	draft.State = Draft
	draft.CreatedAt = s.now().UTC()
	draft.UpdatedAt = draft.CreatedAt
	return s.repository.Create(draft)
}

func (s *Service) scopedVersion(ctx context.Context, workspaceID, configurationID, versionID uint64) (ConfigurationVersion, error) {
	if err := s.requireConfiguration(ctx, workspaceID, configurationID); err != nil {
		return ConfigurationVersion{}, err
	}
	return s.repository.GetForConfiguration(configurationID, versionID)
}

func messageHandlerSettings(version ConfigurationVersion) MessageHandlerSettings {
	handlers := CloneHandlerDefinitions(version.Handlers)
	if handlers == nil {
		handlers = []HandlerDefinition{}
	}
	return MessageHandlerSettings{Handlers: handlers, Routing: cloneRoutingSettings(version.Routing)}
}
