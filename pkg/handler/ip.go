// Copyright (c) 2024 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package handler

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ip_requests_total",
			Help: "Total number of IP requests",
		},
		[]string{"status"},
	)
)

// IPHandler returns the client's IP address.
type IPHandler struct{}

// NewIPHandler creates a new IP handler.
func NewIPHandler() *IPHandler {
	return &IPHandler{}
}

func (h *IPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip := getClientIP(r)

	requestsTotal.WithLabelValues("success").Inc()
	glog.V(2).Infof("return ip %s to client", ip)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ip) // #nosec G705 -- IP address echo is the purpose of this handler
}

// validIP trims value and returns it if it is a plain IPv4 or IPv6 address
// without an IPv6 zone. Otherwise it returns false.
func validIP(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if net.ParseIP(trimmed) == nil {
		return "", false
	}
	return trimmed, true
}

// getClientIP extracts the client IP from the request.
// It checks X-Forwarded-For and X-Real-IP headers first (for proxied requests),
// then falls back to RemoteAddr.
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (can contain multiple IPs)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP (original client)
		if idx := strings.Index(xff, ","); idx != -1 {
			xff = xff[:idx]
		}
		if ip, ok := validIP(xff); ok {
			return ip
		}
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		if ip, ok := validIP(xri); ok {
			return ip
		}
	}

	// Check X-Remote-Addr header (legacy support)
	if xra := r.Header.Get("X-Remote-Addr"); xra != "" {
		if ip, ok := validIP(xra); ok {
			return ip
		}
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// RemoteAddr might not have a port
		return r.RemoteAddr
	}
	return ip
}
