// Copyright 2026 johnnyrobot and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLiveOutputGolden(t *testing.T) {
	var hits atomic.Int32
	mux := http.NewServeMux()
	for route, body := range map[string]string{
		"GET /api/v1/users/1/tokens/2":    `{"id":2,"purpose":"p"}`,
		"POST /api/v1/users/1/tokens":     `{"id":3,"purpose":"p"}`,
		"DELETE /api/v1/users/1/tokens/2": `{"id":2}`,
	} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if _, err := io.WriteString(w, body); err != nil {
				t.Error(err)
			}
		})
	}
	server := httptest.NewServer(mux)
	defer server.Close()
	t.Setenv("CANVAS_API_TOKEN", "test-token-0000")
	t.Setenv("CANVAS_BASE_URL", server.URL)
	var g goldenOutput
	for _, command := range []string{
		"access-tokens show 1 2",
		"access-tokens create 1 --token-purpose p",
		"access-tokens destroy 1 2 --yes",
	} {
		for _, mode := range []string{"", "--json", "--agent", "--csv", "--plain", "--quiet"} {
			args := strings.Fields(command)
			path := strings.Join(args[:2], " ")
			if mode != "" {
				args = append(args, mode)
			}
			args = append(args, "--home", fixtureHome(t))
			before := hits.Load()
			stdout, stderr, code := runCLI(t, args...)
			if code != 0 || hits.Load() != before+1 {
				t.Fatalf("%s %s: expected one fixture request and success, got %d requests, exit %d: %s %s", command, mode, hits.Load()-before, code, stdout, stderr)
			}
			g.record(t, map[string]any{"path": path, "mode": mode, "code": code, "stdout": stdout, "stderr": stderr})
		}
	}
	g.check(t, "live")
}
