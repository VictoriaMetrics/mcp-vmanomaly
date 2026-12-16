package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/VictoriaMetrics/mcp-vmanomaly/internal/vmanomaly"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestGenerateAlertRuleMinConsecutivePoints(t *testing.T) {
	f := func(points any, wantError bool, wantPoints string) {
		t.Helper()
		var calls atomic.Int32
		var query atomic.Value
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			query.Store(r.URL.Query())
			if _, err := w.Write([]byte("groups: []\n")); err != nil {
				t.Error(err)
			}
		}))
		defer upstream.Close()
		s := server.NewMCPServer("test", "1")
		RegisterAlertTools(s, vmanomaly.NewClient(upstream.URL, "", nil))
		args := map[string]any{"step": "10m", "query": "up"}
		if points != nil {
			args["min_consecutive_points"] = points
		}
		var request mcp.CallToolRequest
		request.Params.Arguments = args
		result, err := s.GetTool("vmanomaly_generate_alert_rule").Handler(context.Background(), request)
		if err != nil {
			t.Fatalf("points=%v: unexpected error %v", points, err)
		}
		if result.IsError != wantError {
			t.Fatalf("points=%v: IsError=%v, want %v", points, result.IsError, wantError)
		}
		if wantError {
			if calls.Load() != 0 {
				t.Fatalf("points=%v: invalid input reached the server", points)
			}
			return
		}
		got := query.Load().(url.Values)
		if got.Get("min_consecutive_points") != wantPoints {
			t.Fatalf("points=%v: min_consecutive_points=%q, want %q", points, got.Get("min_consecutive_points"), wantPoints)
		}
		if wantConsecutive := wantPoints != ""; (got.Get("consecutive_enabled") == "true") != wantConsecutive {
			t.Fatalf("points=%v: consecutive_enabled=%q", points, got.Get("consecutive_enabled"))
		}
	}

	f(nil, false, "")         // omitted: single-point rule
	f(float64(1), false, "")  // explicit 1: single-point rule
	f(float64(3), false, "3") // streak of 3 points
	f(float64(0), true, "")   // below the schema minimum
	f(float64(-2), true, "")
}
