package main

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type config struct {
	databaseURL        string
	httpAddr           string
	corsAllowedOrigins []string
	trustedProxyHops   int
}

func loadConfig(getenv func(string) string) (config, error) {
	databaseURL := strings.TrimSpace(getenv("DATABASE_URL"))
	if databaseURL == "" {
		return config{}, fmt.Errorf("DATABASE_URL is required")
	}
	postgresConfig, err := pgx.ParseConfig(databaseURL)
	if err != nil || postgresConfig.Database == "" {
		return config{}, fmt.Errorf("DATABASE_URL must be a valid PostgreSQL connection string")
	}

	httpAddr := strings.TrimSpace(getenv("HTTP_ADDR"))
	if httpAddr == "" {
		httpAddr = "127.0.0.1:3000"
	}
	if err := validateHTTPAddr(httpAddr); err != nil {
		return config{}, err
	}

	allowedOrigins, err := parseAllowedOrigins(getenv("CORS_ALLOWED_ORIGINS"))
	if err != nil {
		return config{}, err
	}

	trustedProxyHops, err := parseTrustedProxyHops(getenv("TRUSTED_PROXY_HOPS"))
	if err != nil {
		return config{}, err
	}

	return config{
		databaseURL:        databaseURL,
		httpAddr:           httpAddr,
		corsAllowedOrigins: allowedOrigins,
		trustedProxyHops:   trustedProxyHops,
	}, nil
}

func parseTrustedProxyHops(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	hops, err := strconv.Atoi(raw)
	if err != nil || hops < 0 || hops > 10 {
		return 0, fmt.Errorf("TRUSTED_PROXY_HOPS must be an integer between 0 and 10")
	}
	return hops, nil
}

func validateHTTPAddr(addr string) error {
	_, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("HTTP_ADDR must be a host:port address")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("HTTP_ADDR must include a port between 1 and 65535")
	}
	return nil
}

func parseAllowedOrigins(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS must contain at least one explicit origin")
	}

	origins := make([]string, 0)
	seen := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if origin == "" {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS contains an empty origin")
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		if err := validateOrigin(origin); err != nil {
			return nil, err
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}
	return origins, nil
}

func validateOrigin(origin string) error {
	parsed, err := url.Parse(origin)
	if err != nil || strings.Contains(origin, "*") || parsed.Host == "" || parsed.Hostname() == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS contains an invalid origin")
	}
	if port := parsed.Port(); port != "" {
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return fmt.Errorf("CORS_ALLOWED_ORIGINS contains an invalid port")
		}
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" && parsed.Scheme != "chrome-extension" && parsed.Scheme != "moz-extension" {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS supports only http, https, chrome-extension, and moz-extension origins")
	}
	if origin != parsed.Scheme+"://"+parsed.Host {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS entries must be origins without paths or trailing slashes")
	}
	return nil
}
