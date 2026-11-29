package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const publicURLEnv = "PUBLIC_URL"

// joinURL is the address of a room in the UI. Without a public URL it uses the
// scheme and host that the request was sent to.
func joinURL(publicURL string, r *http.Request, code string) string {
	base := publicURL
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base = scheme + "://" + r.Host
	}
	return base + "/#/rooms/" + code
}

// parsePublicURL accepts an empty value or http(s)://host[:port], with an
// optional trailing slash, and returns it without that slash.
func parsePublicURL(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	base := strings.TrimSuffix(value, "/")
	parsed, err := url.Parse(base)
	if err != nil || !isOrigin(parsed, base) {
		return "", fmt.Errorf("%s %q is not valid: use http://host[:port] or https://host[:port], without a path", publicURLEnv, value)
	}
	return base, nil
}

func isOrigin(parsed *url.URL, written string) bool {
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Hostname() != "" && hasValidPort(parsed) && written == parsed.Scheme+"://"+parsed.Host
}

func hasValidPort(parsed *url.URL) bool {
	if parsed.Port() == "" {
		return !strings.HasSuffix(parsed.Host, ":")
	}
	port, err := strconv.ParseUint(parsed.Port(), 10, 16)
	return err == nil && port > 0
}
