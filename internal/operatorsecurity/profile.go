package operatorsecurity

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Profile fixes the browser origin and bind boundary for one Control Service.
type Profile struct {
	host   string
	origin string
	secure bool
}

// NewProfile validates local HTTP or same-host HTTPS-proxy configuration.
func NewProfile(address, origin string) (Profile, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return Profile{}, errors.New("Control Service must bind to a loopback IP")
	}
	if origin == "" {
		if port == "80" {
			address = strings.TrimSuffix(address, ":80")
		}
		origin = "http://" + address
	}
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return Profile{}, errors.New("UWP_OPERATOR_ORIGIN must be a canonical HTTP or HTTPS origin")
	}
	if strings.ToLower(u.Host) != u.Host || strings.HasSuffix(u.Host, ":") ||
		(u.Scheme == "http" && u.Port() == "80") || (u.Scheme == "https" && u.Port() == "443") {
		return Profile{}, errors.New("use a canonical host and omit its default port")
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != p {
			return Profile{}, errors.New("invalid origin port")
		}
	}
	switch u.Scheme {
	case "http":
		expected := "http://" + address
		if port == "80" {
			expected = "http://" + strings.TrimSuffix(address, ":80")
		}
		if origin != expected {
			return Profile{}, errors.New("HTTP operator origin must match the loopback bind")
		}
	case "https":
		if origin != "https://"+u.Host || strings.Contains(u.Host, "%") {
			return Profile{}, errors.New("invalid canonical HTTPS origin")
		}
	default:
		return Profile{}, errors.New("operator origin requires HTTP loopback or HTTPS")
	}
	return Profile{host: u.Host, origin: origin, secure: u.Scheme == "https"}, nil
}

func (p Profile) cookieNames() (string, string) {
	if p.secure {
		return "__Host-uwp-operator", "__Host-uwp-pre-login"
	}
	return "uwp-dev-operator", "uwp-dev-pre-login"
}
