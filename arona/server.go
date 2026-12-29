package arona

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Server represents the different game servers available.
type Server int

// serverApiMapping holds the gateway and game base URLs for a server region.
type serverApiMapping struct {
	GatewayAPI string
	GameAPI    string
}

const (
	ServerUnknown Server = iota
	ServerAsia
	ServerTaiwan
	ServerNorthAmerica
	ServerEurope
	ServerKorea
)

// ErrInvalidServer is returned when an invalid server is specified.
var ErrInvalidServer = errors.New("invalid server specified")

// Predefined server configurations.
var serverConfigs = map[Server]serverApiMapping{
	ServerAsia: {
		GatewayAPI: "https://nxm-th-bagl.nexon.com:5100/",
		GameAPI:    "https://nxm-th-bagl.nexon.com:5000/",
	},
	ServerTaiwan: {
		GatewayAPI: "https://nxm-tw-bagl.nexon.com:5100/",
		GameAPI:    "https://nxm-tw-bagl.nexon.com:5000/",
	},
	ServerNorthAmerica: {
		GatewayAPI: "https://nxm-or-bagl.nexon.com:5100/",
		GameAPI:    "https://nxm-or-bagl.nexon.com:5000/",
	},
	ServerEurope: {
		GatewayAPI: "https://nxm-eu-bagl.nexon.com:5100/",
		GameAPI:    "https://nxm-eu-bagl.nexon.com:5000/",
	},
	ServerKorea: {
		GatewayAPI: "https://nxm-kr-bagl.nexon.com:5100/",
		GameAPI:    "https://nxm-kr-bagl.nexon.com:5000/",
	},
}

func (s *Server) Set(v string) error {
	switch strings.ToLower(v) {
	case "asia", "as":
		*s = ServerAsia
	case "taiwan", "tw":
		*s = ServerTaiwan
	case "north-america", "na", "us":
		*s = ServerNorthAmerica
	case "europe", "eu":
		*s = ServerEurope
	case "korea", "kr":
		*s = ServerKorea
	default:
		return fmt.Errorf("invalid server %q", v)
	}

	return nil
}

func (s Server) String() string {
	switch s {
	case ServerAsia:
		return "asia"
	case ServerTaiwan:
		return "taiwan"
	case ServerNorthAmerica:
		return "north-america"
	case ServerEurope:
		return "europe"
	case ServerKorea:
		return "korea"
	default:
		return "unknown"
	}
}

func (Server) Type() string {
	return "server"
}

// resolveGatewayURL returns the gateway URL for the specified server.
func resolveGatewayURL(server Server) (*url.URL, error) {
	config, ok := serverConfigs[server]
	if !ok {
		return nil, ErrInvalidServer
	}
	u, err := url.Parse(config.GatewayAPI)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gateway URL: %w", err)
	}
	return u, nil
}

// resolveGameURL returns the game URL for the specified server.
func resolveGameURL(server Server) (*url.URL, error) {
	config, ok := serverConfigs[server]
	if !ok {
		return nil, ErrInvalidServer
	}
	u, err := url.Parse(config.GameAPI)
	if err != nil {
		return nil, fmt.Errorf("failed to parse game URL: %w", err)
	}
	return u, nil
}
