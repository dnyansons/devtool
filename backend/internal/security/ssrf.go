package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

var cgnatNet = func() *net.IPNet {
	_, ipNet, _ := net.ParseCIDR("100.64.0.0/10")
	return ipNet
}()

// ValidatePublicHTTPSURL validates that rawURL is a clean public HTTPS URL
// without embedded credentials or private/loopback/link-local literal IPs.
func ValidatePublicHTTPSURL(rawURL string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, errors.New("api_base must use https://")
	}
	if u.User != nil {
		return nil, errors.New("api_base cannot embed credentials")
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("api_base must include a valid hostname")
	}
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".localhost") || strings.HasSuffix(strings.ToLower(host), ".local") || strings.HasSuffix(strings.ToLower(host), ".internal") {
		return nil, errors.New("local or internal hostnames are not allowed in api_base")
	}
	if ip := net.ParseIP(host); ip != nil && IsDisallowedIP(ip) {
		return nil, errors.New("private, loopback, or link-local IP addresses are not allowed in api_base")
	}
	return u, nil
}

// IsDisallowedIP returns true for loopback, private, link-local, CGNAT, multicast, or unspecified IPs.
func IsDisallowedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
	}
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() ||
		(cgnatNet != nil && cgnatNet.Contains(ip))
}

// NewSafeExternalHTTPClient returns an HTTP client whose dialer blocks connections
// to private/loopback/link-local/metadata IPs (including after DNS resolution) and rejects redirects.
func NewSafeExternalHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip := net.ParseIP(host)
			if IsDisallowedIP(ip) {
				return fmt.Errorf("refusing connection to disallowed IP %s", host)
			}
			return nil
		},
	}

	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
