// Copyright (C) 2026 Specter Ops, Inc.
//
// This file is part of AzureHound.
//
// AzureHound is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// AzureHound is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package rest

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"golang.org/x/net/proxy"
)

func newTestProxyDialer(t *testing.T, proxyUrl string) proxy.Dialer {
	parsedUrl, err := url.Parse(proxyUrl)
	if err != nil {
		t.Fatalf("error parsing proxy url %v", err)
	}
	parsedUrl.User = url.UserPassword("azurehound", "we_collect")

	dialer, err := NewProxyDialer(parsedUrl, proxy.Direct)
	if err != nil {
		t.Fatalf("error initializing proxy dialer %v", err)
	}
	return dialer
}

func TestProxyDialerSetsProxyAuthorizationHeader(t *testing.T) {
	expected := "Basic " + base64.StdEncoding.EncodeToString([]byte("azurehound:we_collect"))
	var proxyAuth, auth string

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyAuth = r.Header.Get("Proxy-Authorization")
		auth = r.Header.Get("Authorization")
		if r.Method != http.MethodConnect || proxyAuth != expected {
			w.Header().Set("Proxy-Authenticate", `Basic realm="test"`)
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer testServer.Close()

	conn, err := newTestProxyDialer(t, testServer.URL).Dial("tcp", "login.example.com:443")
	if err != nil {
		t.Fatalf("expected successful dial through authenticating proxy, got %v", err)
	}
	conn.Close()

	if proxyAuth != expected {
		t.Errorf("expected Proxy-Authorization to carry the proxy credentials")
	}
	if auth != "" {
		t.Errorf("expected no Authorization header on CONNECT")
	}
}

func TestProxyDialerNoResponse(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
			conn.Close()
		}
	}))
	defer testServer.Close()

	if conn, err := newTestProxyDialer(t, testServer.URL).Dial("tcp", "login.example.com:443"); err == nil {
		conn.Close()
		t.Fatalf("expected an error when the proxy closes the connection without responding")
	}
}
