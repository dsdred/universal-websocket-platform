package runtimepilot

import (
	"errors"
	"net/netip"
	"strings"

	"github.com/dsdred/universal-websocket-platform/internal/configurationloader"
	"github.com/dsdred/universal-websocket-platform/internal/configurationversion"
)

var errProfile = errors.New("unsupported managed WSS profile")

func validateProfile(version configurationversion.ConfigurationVersion) error {
	listener := version.Listener
	ip, err := netip.ParseAddr(listener.Host)
	if err != nil || ip.Unmap().IsUnspecified() || listener.Port == 0 || !listener.TLS.Enabled ||
		!version.Authentication.Enabled {
		return errProfile
	}
	enabled := 0
	for _, provider := range version.Authentication.Providers {
		if !provider.Enabled {
			continue
		}
		if provider.Type != configurationversion.AuthenticationProviderAPIKey || provider.APIKey == nil ||
			!strings.EqualFold(provider.APIKey.Header, "X-API-Key") {
			return errProfile
		}
		enabled++
	}
	if enabled != 1 {
		return errProfile
	}
	return nil
}

type pilotSource struct{ configurationloader.Source }

func (p pilotSource) LoadExact(workspace, config, version uint64) (configurationloader.SourceObservation, error) {
	data, err := p.Source.LoadExact(workspace, config, version)
	if err != nil {
		return data, err
	}
	if err := validateProfile(data.ConfigurationVersion); err != nil {
		return configurationloader.SourceObservation{}, err
	}
	return data, nil
}
