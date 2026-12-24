// Copyright (c) 2024 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bborbe/ip/pkg/handler"
)

func TestIPHandler_XForwardedFor(t *testing.T) {
	h := handler.NewIPHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.195, 70.41.3.18, 150.172.238.178")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "203.0.113.195" {
		t.Errorf("expected '203.0.113.195', got '%s'", rec.Body.String())
	}
}

func TestIPHandler_XRealIP(t *testing.T) {
	h := handler.NewIPHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Real-IP", "192.168.1.1")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "192.168.1.1" {
		t.Errorf("expected '192.168.1.1', got '%s'", rec.Body.String())
	}
}

func TestIPHandler_RemoteAddr(t *testing.T) {
	h := handler.NewIPHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// httptest.NewRequest sets RemoteAddr to "192.0.2.1:1234"

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "192.0.2.1" {
		t.Errorf("expected '192.0.2.1', got '%s'", rec.Body.String())
	}
}

func TestIPHandler_InvalidHeader(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		expected string
	}{
		{
			name:     "x-forwarded-for unknown",
			headers:  map[string]string{"X-Forwarded-For": "unknown"},
			expected: "192.0.2.1",
		},
		{
			name: "x-forwarded-for unknown falls through to x-real-ip",
			headers: map[string]string{
				"X-Forwarded-For": "unknown",
				"X-Real-IP":       "198.51.100.7",
			},
			expected: "198.51.100.7",
		},
		{
			name:     "x-forwarded-for empty first entry",
			headers:  map[string]string{"X-Forwarded-For": ", 70.41.3.18"},
			expected: "192.0.2.1",
		},
		{
			name:     "x-forwarded-for with port",
			headers:  map[string]string{"X-Forwarded-For": "203.0.113.7:4711"},
			expected: "192.0.2.1",
		},
		{
			name:     "x-forwarded-for with zone",
			headers:  map[string]string{"X-Forwarded-For": "fe80::1%free text"},
			expected: "192.0.2.1",
		},
		{
			name: "x-real-ip invalid falls through to x-remote-addr",
			headers: map[string]string{
				"X-Real-IP":     "not-an-ip",
				"X-Remote-Addr": "198.51.100.8",
			},
			expected: "198.51.100.8",
		},
		{
			name:     "x-remote-addr invalid",
			headers:  map[string]string{"X-Remote-Addr": "not-an-ip"},
			expected: "192.0.2.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			rec := httptest.NewRecorder()
			handler.NewIPHandler().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("expected status 200, got %d", rec.Code)
			}
			if rec.Body.String() != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, rec.Body.String())
			}
		})
	}
}

func TestIPHandler_ValidHeader(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expected   string
	}{
		{
			name:     "x-forwarded-for ipv6 first entry",
			headers:  map[string]string{"X-Forwarded-For": "2001:db8::1, 70.41.3.18"},
			expected: "2001:db8::1",
		},
		{
			name:     "x-forwarded-for trimmed",
			headers:  map[string]string{"X-Forwarded-For": " 203.0.113.195 "},
			expected: "203.0.113.195",
		},
		{
			name:     "x-real-ip trimmed",
			headers:  map[string]string{"X-Real-IP": " 198.51.100.7 "},
			expected: "198.51.100.7",
		},
		{
			name:     "x-remote-addr valid",
			headers:  map[string]string{"X-Remote-Addr": "198.51.100.9"},
			expected: "198.51.100.9",
		},
		{
			name:       "remote-addr without port",
			remoteAddr: "192.0.2.5",
			expected:   "192.0.2.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}
			if tt.remoteAddr != "" {
				req.RemoteAddr = tt.remoteAddr
			}

			rec := httptest.NewRecorder()
			handler.NewIPHandler().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("expected status 200, got %d", rec.Code)
			}
			if rec.Body.String() != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, rec.Body.String())
			}
		})
	}
}

func TestIPHandler_LongInvalidHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", strings.Repeat("unknown", 2000))

	rec := httptest.NewRecorder()
	handler.NewIPHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "192.0.2.1" {
		t.Errorf("expected '192.0.2.1', got '%s'", rec.Body.String())
	}
}
