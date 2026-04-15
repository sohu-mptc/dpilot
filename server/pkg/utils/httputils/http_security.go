package httputils

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

const (
	// MaxDownloadSize limits file download size to 100MB
	MaxDownloadSize = 100 * 1024 * 1024
	// DefaultTimeout for HTTP requests
	DefaultTimeout = 30 * time.Second
)

var (
	// DisableSSRFProtection can be set to true in test environments
	// WARNING: Never set this to true in production!
	DisableSSRFProtection = false
)

// IsURLSafe checks if a URL is safe to access (SSRF protection)
func IsURLSafe(urlStr string) error {
	// Allow bypass in test mode
	if DisableSSRFProtection {
		return nil
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Only allow HTTP and HTTPS
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme: %s", parsedURL.Scheme)
	}

	// Extract hostname
	hostname := parsedURL.Hostname()
	if hostname == "" {
		return fmt.Errorf("empty hostname")
	}

	// Resolve hostname to IP
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return fmt.Errorf("failed to resolve hostname: %w", err)
	}

	// Check if any resolved IP is private/internal
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("access to private IP addresses is not allowed: %s", ip.String())
		}
	}

	return nil
}

// isPrivateIP checks if an IP address is private/internal
func isPrivateIP(ip net.IP) bool {
	// Check for loopback
	if ip.IsLoopback() {
		return true
	}

	// Check for link-local
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}

	// Check for private IPv4 ranges
	if ip.To4() != nil {
		return isPrivateIPv4(ip)
	}

	// Check for private IPv6 ranges
	return isPrivateIPv6(ip)
}

func isPrivateIPv4(ip net.IP) bool {
	// 10.0.0.0/8
	if ip[0] == 10 {
		return true
	}
	// 172.16.0.0/12
	if ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31 {
		return true
	}
	// 192.168.0.0/16
	if ip[0] == 192 && ip[1] == 168 {
		return true
	}
	// 127.0.0.0/8 (loopback)
	if ip[0] == 127 {
		return true
	}
	// 169.254.0.0/16 (link-local)
	if ip[0] == 169 && ip[1] == 254 {
		return true
	}
	// 0.0.0.0/8
	if ip[0] == 0 {
		return true
	}
	return false
}

func isPrivateIPv6(ip net.IP) bool {
	// fc00::/7 (Unique Local Address)
	if len(ip) == 16 && ip[0] == 0xfc || ip[0] == 0xfd {
		return true
	}
	// fe80::/10 (Link-Local)
	if len(ip) == 16 && ip[0] == 0xfe && (ip[1]&0xc0) == 0x80 {
		return true
	}
	return false
}

// ValidateURL performs comprehensive URL validation
func ValidateURL(urlStr string) error {
	// Allow bypass in test mode
	if DisableSSRFProtection {
		return nil
	}

	if urlStr == "" {
		return fmt.Errorf("empty URL")
	}

	// Check URL length
	if len(urlStr) > 2048 {
		return fmt.Errorf("URL too long")
	}

	// Check for suspicious patterns
	lowerURL := strings.ToLower(urlStr)
	suspiciousPatterns := []string{
		"file://",
		"ftp://",
		"gopher://",
		"dict://",
		"jar://",
		"localhost",
		"127.0.0.1",
		"0.0.0.0",
		"[::1]",
		"[0:0:0:0:0:0:0:1]",
	}

	for _, pattern := range suspiciousPatterns {
		if strings.Contains(lowerURL, pattern) {
			return fmt.Errorf("URL contains suspicious pattern: %s", pattern)
		}
	}

	// Perform SSRF check
	return IsURLSafe(urlStr)
}
