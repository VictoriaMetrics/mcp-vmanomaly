package vmanomaly

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	client := NewClient(server.URL, "", nil)
	return client, server
}

func assertEqual(t *testing.T, got, want interface{}) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNewClient(t *testing.T) {
	client := NewClient("http://localhost:8490", "test-token", map[string]string{"X-Custom": "value"})

	if client.baseURL != "http://localhost:8490" {
		t.Errorf("baseURL = %v, want http://localhost:8490", client.baseURL)
	}
	if client.bearerToken != "test-token" {
		t.Errorf("bearerToken = %v, want test-token", client.bearerToken)
	}
	if len(client.customHeaders) != 1 || client.customHeaders["X-Custom"] != "value" {
		t.Errorf("customHeaders = %v, want map[X-Custom:value]", client.customHeaders)
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("timeout = %v, want 30s", client.httpClient.Timeout)
	}
}

func TestNewClientWithTimeout(t *testing.T) {
	client := NewClientWithTimeout("http://localhost:8490", "", nil, 45*time.Second)

	if client.httpClient.Timeout != 45*time.Second {
		t.Errorf("timeout = %v, want 45s", client.httpClient.Timeout)
	}
}

func TestClient_GetHealth(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		response   string
		wantErr    bool
		wantStatus string
	}{
		{
			name:       "success",
			statusCode: 200,
			response:   `{"status":"ok"}`,
			wantErr:    false,
			wantStatus: "ok",
		},
		{
			name:       "invalid json",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
		{
			name:       "500 error",
			statusCode: 500,
			response:   `{"error":"internal error"}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/health")
				assertEqual(t, r.Method, http.MethodGet)
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetHealth(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetHealth() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result["status"] != tt.wantStatus {
				t.Errorf("status = %v, want %v", result["status"], tt.wantStatus)
			}
		})
	}
}

func TestClient_ListModels(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		response   string
		wantErr    bool
		wantModels []string
	}{
		{
			name:       "success with models",
			statusCode: 200,
			response:   `{"models":["zscore","prophet","mad"]}`,
			wantErr:    false,
			wantModels: []string{"zscore", "prophet", "mad"},
		},
		{
			name:       "empty models",
			statusCode: 200,
			response:   `{"models":[]}`,
			wantErr:    false,
			wantModels: []string{},
		},
		{
			name:       "invalid json",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
		{
			name:       "404 error",
			statusCode: 404,
			response:   `{"error":"not found"}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/models")
				assertEqual(t, r.Method, http.MethodGet)
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.ListModels(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("ListModels() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(result.Models) != len(tt.wantModels) {
					t.Errorf("models count = %v, want %v", len(result.Models), len(tt.wantModels))
				}
				for i, model := range result.Models {
					if model != tt.wantModels[i] {
						t.Errorf("model[%d] = %v, want %v", i, model, tt.wantModels[i])
					}
				}
			}
		})
	}
}

func TestClient_GetServerModels(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		response   string
		wantErr    bool
		wantCount  int
		wantAlias  string
	}{
		{
			name:       "success with configured model",
			statusCode: 200,
			response:   `{"models":{"app_latency":{"model_configuration":{"class":"zscore","z_threshold":3},"queries":{"latency_p99":{"expr":"histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))","tz":"UTC","tenant_id":"0:0","offset":"1h","step":"1m","max_points_per_query":1000}},"is_online":false,"is_multivariate":false,"is_ui_selectable":true}}}`,
			wantErr:    false,
			wantCount:  1,
			wantAlias:  "app_latency",
		},
		{
			name:       "empty models",
			statusCode: 200,
			response:   `{"models":{}}`,
			wantErr:    false,
			wantCount:  0,
		},
		{
			name:       "invalid json",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
		{
			name:       "500 error",
			statusCode: 500,
			response:   `{"error":"internal error"}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/server/models")
				assertEqual(t, r.Method, http.MethodGet)
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetServerModels(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetServerModels() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(result.Models) != tt.wantCount {
					t.Errorf("models count = %v, want %v", len(result.Models), tt.wantCount)
				}
				if tt.wantAlias != "" {
					model, ok := result.Models[tt.wantAlias]
					if !ok {
						t.Fatalf("expected model alias %q in response", tt.wantAlias)
					}
					if model.ModelConfiguration["class"] != "zscore" {
						t.Errorf("model class = %v, want zscore", model.ModelConfiguration["class"])
					}
					if len(model.Queries) != 1 {
						t.Fatalf("queries count = %v, want 1", len(model.Queries))
					}
					query, ok := model.Queries["latency_p99"]
					if !ok {
						t.Fatal("expected query alias latency_p99 in response")
					}
					if query.Expr == "" {
						t.Error("expected aliased query expr to be populated")
					}
					if query.TZ != "UTC" {
						t.Errorf("query tz = %v, want UTC", query.TZ)
					}
					if query.TenantID == nil || *query.TenantID != "0:0" {
						t.Errorf("query tenant_id = %v, want 0:0", query.TenantID)
					}
					if query.Offset != "1h" {
						t.Errorf("query offset = %v, want 1h", query.Offset)
					}
					if query.Step != "1m" {
						t.Errorf("query step = %v, want 1m", query.Step)
					}
					if query.MaxPointsPerQuery == nil || *query.MaxPointsPerQuery != 1000 {
						t.Errorf("query max_points_per_query = %v, want 1000", query.MaxPointsPerQuery)
					}
				}
			}
		})
	}
}

func TestClient_GetModelSchema(t *testing.T) {
	tests := []struct {
		name       string
		modelClass string
		statusCode int
		response   string
		wantErr    bool
	}{
		{
			name:       "success",
			modelClass: "zscore",
			statusCode: 200,
			response:   `{"type":"object","properties":{"threshold":{"type":"number"}}}`,
			wantErr:    false,
		},
		{
			name:       "special characters in model class",
			modelClass: "temporal_envelope_multivariate",
			statusCode: 200,
			response:   `{"type":"object"}`,
			wantErr:    false,
		},
		{
			name:       "404 unknown model",
			modelClass: "unknown",
			statusCode: 404,
			response:   `{"error":"model not found"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json",
			modelClass: "zscore",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/api/v1/model/schema"
				if r.URL.Path != expectedPath {
					t.Errorf("path = %v, want %v", r.URL.Path, expectedPath)
				}
				if r.URL.Query().Get("model_class") != tt.modelClass {
					t.Errorf("model_class = %v, want %v", r.URL.Query().Get("model_class"), tt.modelClass)
				}
				assertEqual(t, r.Method, http.MethodGet)
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetModelSchema(context.Background(), tt.modelClass)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetModelSchema() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result["type"] == nil {
				t.Error("expected schema to have 'type' field")
			}
		})
	}
}

func TestClient_ValidateModel(t *testing.T) {
	tests := []struct {
		name       string
		modelSpec  map[string]any
		statusCode int
		response   string
		wantErr    bool
		wantValid  bool
	}{
		{
			name:       "valid model",
			modelSpec:  map[string]any{"class": "zscore", "threshold": 3.0},
			statusCode: 200,
			response:   `{"valid":true,"model_spec":{"class":"zscore","threshold":3.0}}`,
			wantErr:    false,
			wantValid:  true,
		},
		{
			name:       "holiday output",
			modelSpec:  map[string]any{"class": "prophet", "provide_series": []any{"anomaly_score", "is_holiday"}, "holidays": map[string]any{"countries": []any{"US", "CA"}, "special_events": []any{"12-24"}, "group": true}},
			statusCode: 200,
			response:   `{"valid":true,"model_spec":{"class":"prophet","provide_series":["anomaly_score","is_holiday"],"holidays":{"countries":["US","CA"],"special_events":["12-24"],"group":true}}}`,
			wantValid:  true,
		},
		{
			name:       "invalid model",
			modelSpec:  map[string]any{"class": "zscore", "threshold": -1},
			statusCode: 200,
			response:   `{"valid":false,"model_spec":{}}`,
			wantErr:    false,
			wantValid:  false,
		},
		{
			name:       "400 bad request",
			modelSpec:  map[string]any{},
			statusCode: 400,
			response:   `{"error":"invalid spec"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json response",
			modelSpec:  map[string]any{"class": "zscore"},
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/model/validate")
				assertEqual(t, r.Method, http.MethodPost)
				assertEqual(t, r.Header.Get("Content-Type"), "application/json")

				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				got, _ := json.Marshal(body)
				want, _ := json.Marshal(tt.modelSpec)
				if string(got) != string(want) {
					t.Errorf("model payload changed: got %s want %s", got, want)
				}

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.ValidateModel(context.Background(), tt.modelSpec)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateModel() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result.Valid != tt.wantValid {
				t.Errorf("valid = %v, want %v", result.Valid, tt.wantValid)
			}
		})
	}
}

func TestClient_GenerateAlertRuleStreakParams(t *testing.T) {
	one, three := 1, 3
	tests := []struct {
		name       string
		minPoints  *int
		wantEnable string
		wantPoints string
	}{
		{name: "streaks omitted", minPoints: nil},
		{name: "single point keeps the server default", minPoints: &one},
		{name: "streak of three points", minPoints: &three, wantEnable: "true", wantPoints: "3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/vmanomaly/example-alert-rule.yaml")
				assertEqual(t, r.URL.Query().Get("step"), "10m")
				assertEqual(t, r.URL.Query().Get("consecutive_enabled"), tt.wantEnable)
				assertEqual(t, r.URL.Query().Get("min_consecutive_points"), tt.wantPoints)
				_, _ = w.Write([]byte("groups: []\n"))
			})
			defer server.Close()

			_, err := client.GenerateAlertRule(context.Background(), &AlertRuleRequest{
				Step:                 "10m",
				Query:                "anomaly_score",
				MinConsecutivePoints: tt.minPoints,
			})
			if err != nil {
				t.Fatalf("GenerateAlertRule() error = %v", err)
			}
		})
	}
}

func TestClient_GenerateConfig(t *testing.T) {
	tenantID := "tenant-1"
	inferEvery := "30s"

	tests := []struct {
		name       string
		request    *ConfigGenerationRequest
		statusCode int
		response   string
		wantErr    bool
	}{
		{
			name: "success with all params",
			request: &ConfigGenerationRequest{
				Step:          "1m",
				Query:         "up{job='app'}",
				DatasourceURL: "http://localhost:8428",
				TenantID:      &tenantID,
				FitWindow:     "1d",
				FitEvery:      "1d",
				InferEvery:    &inferEvery,
				ModelSpec:     map[string]any{"class": "zscore"},
			},
			statusCode: 200,
			response:   "schedulers:\n  model: zscore\n",
			wantErr:    false,
		},
		{
			name: "success with optional params nil",
			request: &ConfigGenerationRequest{
				Step:          "1m",
				Query:         "up",
				DatasourceURL: "http://localhost:8428",
				FitWindow:     "1d",
				FitEvery:      "1d",
				ModelSpec:     map[string]any{"class": "prophet"},
			},
			statusCode: 200,
			response:   "schedulers:\n  model: prophet\n",
			wantErr:    false,
		},
		{
			name: "500 error",
			request: &ConfigGenerationRequest{
				Step:          "1m",
				Query:         "invalid",
				DatasourceURL: "http://localhost:8428",
				FitWindow:     "1d",
				FitEvery:      "1d",
				ModelSpec:     map[string]any{},
			},
			statusCode: 500,
			response:   "internal error",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/vmanomaly/config.yaml")
				assertEqual(t, r.Method, http.MethodGet)

				query := r.URL.Query()
				assertEqual(t, query.Get("step"), tt.request.Step)
				assertEqual(t, query.Get("query"), tt.request.Query)
				assertEqual(t, query.Get("datasource_url"), tt.request.DatasourceURL)

				if tt.request.TenantID != nil {
					assertEqual(t, query.Get("tenant_id"), *tt.request.TenantID)
				}
				if tt.request.InferEvery != nil {
					assertEqual(t, query.Get("infer_every"), *tt.request.InferEvery)
				}

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GenerateConfig(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result != tt.response {
				t.Errorf("config = %v, want %v", result, tt.response)
			}
		})
	}
}

func TestClient_CreateDetectionTask(t *testing.T) {
	tests := []struct {
		name       string
		request    *AnomalyDetectionTaskRequest
		statusCode int
		response   string
		wantErr    bool
		wantTaskID string
	}{
		{
			name: "success",
			request: &AnomalyDetectionTaskRequest{
				Query:            "up",
				Step:             "1m",
				FitWindow:        "1d",
				FitEvery:         "1d",
				AnomalyThreshold: 1.0,
				DatasourceURL:    "http://localhost:8428",
				DatasourceType:   "vm",
			},
			statusCode: 200,
			response:   `{"task_id":"task-123","status":"running"}`,
			wantErr:    false,
			wantTaskID: "task-123",
		},
		{
			name: "400 bad request",
			request: &AnomalyDetectionTaskRequest{
				Query: "",
			},
			statusCode: 400,
			response:   `{"error":"query required"}`,
			wantErr:    true,
		},
		{
			name: "invalid json response",
			request: &AnomalyDetectionTaskRequest{
				Query:            "up",
				Step:             "1m",
				FitWindow:        "1d",
				FitEvery:         "1d",
				AnomalyThreshold: 1.0,
				DatasourceURL:    "http://localhost:8428",
				DatasourceType:   "vm",
			},
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/anomaly_detection/tasks")
				assertEqual(t, r.Method, http.MethodPost)
				assertEqual(t, r.Header.Get("Content-Type"), "application/json")

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.CreateDetectionTask(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateDetectionTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result.TaskID != tt.wantTaskID {
				t.Errorf("task_id = %v, want %v", result.TaskID, tt.wantTaskID)
			}
		})
	}
}

func TestClient_GetTaskStatus(t *testing.T) {
	tests := []struct {
		name         string
		taskID       string
		statusCode   int
		response     string
		wantErr      bool
		wantProgress int
	}{
		{
			name:         "running task",
			taskID:       "task-123",
			statusCode:   200,
			response:     `{"task_id":"task-123","status":"running","progress":50,"message":"Processing","updated_at":"2025-01-01T00:00:00Z","metrics":{}}`,
			wantErr:      false,
			wantProgress: 50,
		},
		{
			name:         "completed task",
			taskID:       "task-456",
			statusCode:   200,
			response:     `{"task_id":"task-456","status":"done","progress":100,"message":"Complete","updated_at":"2025-01-01T00:00:00Z","metrics":{}}`,
			wantErr:      false,
			wantProgress: 100,
		},
		{
			name:       "404 not found",
			taskID:     "unknown",
			statusCode: 404,
			response:   `{"error":"task not found"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json",
			taskID:     "task-123",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/api/v1/anomaly_detection/tasks/" + tt.taskID
				assertEqual(t, r.URL.Path, expectedPath)
				assertEqual(t, r.Method, http.MethodGet)

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetTaskStatus(context.Background(), tt.taskID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetTaskStatus() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result.Progress != tt.wantProgress {
				t.Errorf("progress = %v, want %v", result.Progress, tt.wantProgress)
			}
		})
	}
}

func TestClient_ListTasks(t *testing.T) {
	statusRunning := "running"

	tests := []struct {
		name       string
		limit      int
		status     *string
		statusCode int
		response   string
		wantErr    bool
		wantCount  int
	}{
		{
			name:       "success with status filter",
			limit:      10,
			status:     &statusRunning,
			statusCode: 200,
			response:   `{"tasks":[{"task_id":"task-1","status":"running","progress":50,"message":"Processing","updated_at":"2025-01-01T00:00:00Z","metrics":{}}]}`,
			wantErr:    false,
			wantCount:  1,
		},
		{
			name:       "success without status filter",
			limit:      20,
			status:     nil,
			statusCode: 200,
			response:   `{"tasks":[{"task_id":"task-1","status":"running","progress":50,"message":"Processing","updated_at":"2025-01-01T00:00:00Z","metrics":{}},{"task_id":"task-2","status":"done","progress":100,"message":"Complete","updated_at":"2025-01-01T00:00:00Z","metrics":{}}]}`,
			wantErr:    false,
			wantCount:  2,
		},
		{
			name:       "empty tasks",
			limit:      10,
			status:     nil,
			statusCode: 200,
			response:   `{"tasks":[]}`,
			wantErr:    false,
			wantCount:  0,
		},
		{
			name:       "invalid json",
			limit:      10,
			status:     nil,
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/anomaly_detection/tasks")
				assertEqual(t, r.Method, http.MethodGet)

				query := r.URL.Query()
				if query.Get("limit") == "" {
					t.Error("limit query param missing")
				}
				if tt.status != nil && query.Get("status") != *tt.status {
					t.Errorf("status = %v, want %v", query.Get("status"), *tt.status)
				}

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.ListTasks(context.Background(), tt.limit, tt.status)

			if (err != nil) != tt.wantErr {
				t.Errorf("ListTasks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(result.Tasks) != tt.wantCount {
				t.Errorf("tasks count = %v, want %v", len(result.Tasks), tt.wantCount)
			}
		})
	}
}

func TestClient_CancelTask(t *testing.T) {
	tests := []struct {
		name       string
		taskID     string
		statusCode int
		response   string
		wantErr    bool
		wantOK     bool
	}{
		{
			name:       "success",
			taskID:     "task-123",
			statusCode: 200,
			response:   `{"ok":true}`,
			wantErr:    false,
			wantOK:     true,
		},
		{
			name:       "404 not found",
			taskID:     "unknown",
			statusCode: 404,
			response:   `{"error":"task not found"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json",
			taskID:     "task-123",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/api/v1/anomaly_detection/tasks/" + tt.taskID
				assertEqual(t, r.URL.Path, expectedPath)
				assertEqual(t, r.Method, http.MethodDelete)

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.CancelTask(context.Background(), tt.taskID)

			if (err != nil) != tt.wantErr {
				t.Errorf("CancelTask() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result["ok"] != tt.wantOK {
				t.Errorf("ok = %v, want %v", result["ok"], tt.wantOK)
			}
		})
	}
}

func TestClient_GetDetectionLimits(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		response      string
		wantErr       bool
		wantMaxConcur int
	}{
		{
			name:          "success",
			statusCode:    200,
			response:      `{"max_concurrent":5,"running":2,"available":3}`,
			wantErr:       false,
			wantMaxConcur: 5,
		},
		{
			name:       "invalid json",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
		{
			name:       "500 error",
			statusCode: 500,
			response:   `{"error":"internal error"}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/anomaly_detection/limits")
				assertEqual(t, r.Method, http.MethodGet)

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetDetectionLimits(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetDetectionLimits() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result.MaxConcurrent != tt.wantMaxConcur {
				t.Errorf("max_concurrent = %v, want %v", result.MaxConcurrent, tt.wantMaxConcur)
			}
		})
	}
}

func TestClient_Query(t *testing.T) {
	tests := []struct {
		name       string
		request    *QueryRequest
		statusCode int
		response   string
		wantErr    bool
	}{
		{
			name: "success",
			request: &QueryRequest{
				Query:          "up",
				Step:           "1m",
				DatasourceType: "vm",
			},
			statusCode: 200,
			response:   `{"status":"success","data":{"resultType":"vector","result":[]}}`,
			wantErr:    false,
		},
		{
			name: "400 bad query",
			request: &QueryRequest{
				Query:          "invalid{",
				Step:           "1m",
				DatasourceType: "vm",
			},
			statusCode: 400,
			response:   `{"error":"parse error"}`,
			wantErr:    true,
		},
		{
			name: "invalid json response",
			request: &QueryRequest{
				Query:          "up",
				Step:           "1m",
				DatasourceType: "vm",
			},
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/query")
				assertEqual(t, r.Method, http.MethodGet)
				assertEqual(t, r.URL.Query().Get("query"), tt.request.Query)
				assertEqual(t, r.URL.Query().Get("step"), tt.request.Step)
				assertEqual(t, r.URL.Query().Get("datasource_type"), tt.request.DatasourceType)

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.Query(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("Query() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result["status"] == nil {
				t.Error("expected result to have 'status' field")
			}
		})
	}
}

func TestClient_TimeseriesCharacteristics(t *testing.T) {
	start := 1000.0
	end := 2000.0
	limit := 25
	shortGapSteps := 3
	timezone := "Europe/Warsaw"
	datasourceURL := "http://victoriametrics:8428"
	tenantID := "0"

	req := &TimeseriesCharacteristicsRequest{
		Query:           `sum(rate(http_requests_total[5m])) by (job)`,
		Start:           &start,
		End:             &end,
		Step:            "5m",
		DatasourceType:  "vm",
		DatasourceURL:   &datasourceURL,
		TenantID:        &tenantID,
		PassAuthHeaders: true,
		Timezone:        &timezone,
		ShortGapSteps:   &shortGapSteps,
		Limit:           &limit,
	}

	client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertEqual(t, r.URL.Path, "/api/v1/timeseries/characteristics")
		assertEqual(t, r.Method, http.MethodGet)

		query := r.URL.Query()
		assertEqual(t, query.Get("query"), req.Query)
		assertEqual(t, query.Get("start"), "1000")
		assertEqual(t, query.Get("end"), "2000")
		assertEqual(t, query.Get("step"), "5m")
		assertEqual(t, query.Get("datasource_type"), "vm")
		assertEqual(t, query.Get("datasource_url"), datasourceURL)
		assertEqual(t, query.Get("tenant_id"), tenantID)
		assertEqual(t, query.Get("pass_auth_headers"), "true")
		assertEqual(t, query.Get("timezone"), timezone)
		assertEqual(t, query.Get("short_gap_steps"), "3")
		assertEqual(t, query.Get("limit"), "25")

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"characteristics"}}`))
	})
	defer server.Close()

	result, err := client.TimeseriesCharacteristics(context.Background(), req)
	if err != nil {
		t.Fatalf("TimeseriesCharacteristics() error = %v", err)
	}
	if result["status"] != "success" {
		t.Errorf("status = %v, want success", result["status"])
	}
}

func TestClient_AutotuneTasks(t *testing.T) {
	start := 1000.0
	end := 2000.0
	limit := 5
	useProfileHints := true

	req := &AutotuneTaskRequest{
		Query:             `up`,
		TunedClassName:    "mad_online",
		AnomalyPercentage: 0.02,
		Start:             &start,
		End:               &end,
		Step:              "15m",
		DatasourceType:    "vm",
		Limit:             &limit,
		UseProfileHints:   &useProfileHints,
		OptimizationParams: map[string]any{
			"n_trials": float64(3),
			"timeout":  float64(1),
		},
		FrozenParams: map[string]any{
			"detection_direction": "above_expected",
		},
	}

	requestCount := 0
	client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		switch r.Method {
		case http.MethodPost:
			assertEqual(t, r.URL.Path, "/api/v1/autotune/tasks")
			var got AutotuneTaskRequest
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("failed to decode request body: %v", err)
			}
			assertEqual(t, got.Query, req.Query)
			assertEqual(t, got.TunedClassName, req.TunedClassName)
			assertEqual(t, got.AnomalyPercentage, req.AnomalyPercentage)
			assertEqual(t, *got.Start, start)
			assertEqual(t, *got.End, end)
			assertEqual(t, got.Step, req.Step)
			assertEqual(t, got.DatasourceType, req.DatasourceType)
			assertEqual(t, *got.Limit, limit)
			assertEqual(t, *got.UseProfileHints, true)
			assertEqual(t, got.FrozenParams["detection_direction"], "above_expected")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"task_id":"task-1","status":"running"}`))
		case http.MethodGet:
			assertEqual(t, r.URL.Path, "/api/v1/autotune/tasks/task-1")
			_, _ = w.Write([]byte(`{"task_id":"task-1","status":"done","progress":100,"result_data":{"status":"success","data":{"resultType":"autotune_suggestion"}}}`))
		case http.MethodDelete:
			assertEqual(t, r.URL.Path, "/api/v1/autotune/tasks/task-1")
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	})
	defer server.Close()

	created, err := client.CreateAutotuneTask(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateAutotuneTask() error = %v", err)
	}
	if created.TaskID != "task-1" || created.Status != "running" {
		t.Fatalf("created = %#v", created)
	}
	status, err := client.GetAutotuneTask(context.Background(), created.TaskID)
	if err != nil {
		t.Fatalf("GetAutotuneTask() error = %v", err)
	}
	if status.Status != "done" || status.ResultData["status"] != "success" {
		t.Fatalf("status = %#v", status)
	}
	canceled, err := client.CancelAutotuneTask(context.Background(), created.TaskID)
	if err != nil {
		t.Fatalf("CancelAutotuneTask() error = %v", err)
	}
	if !canceled["ok"] || requestCount != 3 {
		t.Fatalf("canceled = %#v, requestCount = %d", canceled, requestCount)
	}
}

func TestClient_CreateAutotuneTaskPreservesZeroAnomalyPercentage(t *testing.T) {
	req := &AutotuneTaskRequest{
		Query:             "up",
		TunedClassName:    "mad_online",
		AnomalyPercentage: 0,
	}

	client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		value, exists := body["anomaly_percentage"]
		if !exists {
			t.Fatal("anomaly_percentage is missing from request body")
		}
		assertEqual(t, value, float64(0))

		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"task_id":"task-1","status":"running"}`))
	})
	defer server.Close()

	if _, err := client.CreateAutotuneTask(context.Background(), req); err != nil {
		t.Fatalf("CreateAutotuneTask() error = %v", err)
	}
}

func TestClient_GetBuildInfo(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		response    string
		wantErr     bool
		wantVersion string
	}{
		{
			name:        "success",
			statusCode:  200,
			response:    `{"version":"1.0.0","build_time":"2025-01-01"}`,
			wantErr:     false,
			wantVersion: "1.0.0",
		},
		{
			name:       "invalid json",
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
		{
			name:       "500 error",
			statusCode: 500,
			response:   `{"error":"internal error"}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/server/buildinfo")
				assertEqual(t, r.Method, http.MethodGet)

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.GetBuildInfo(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("GetBuildInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && result["version"] != tt.wantVersion {
				t.Errorf("version = %v, want %v", result["version"], tt.wantVersion)
			}
		})
	}
}

func TestClient_ContextHandling(t *testing.T) {
	t.Run("canceled context", func(t *testing.T) {
		client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		})
		defer server.Close()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := client.GetHealth(ctx)
		if err == nil {
			t.Error("expected error with canceled context")
		}
	})

	t.Run("timeout context", func(t *testing.T) {
		client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(200 * time.Millisecond)
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		})
		defer server.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := client.GetHealth(ctx)
		if err == nil {
			t.Error("expected timeout error")
		}
	})

	t.Run("deadline exceeded", func(t *testing.T) {
		client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		})
		defer server.Close()

		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-1*time.Hour))
		defer cancel()

		_, err := client.GetHealth(ctx)
		if err == nil {
			t.Error("expected deadline exceeded error")
		}
	})
}

func TestClient_Compatibility(t *testing.T) {
	tests := []struct {
		name           string
		versionTo      *string
		statusCode     int
		response       string
		wantErr        bool
		wantCompatible bool
		wantHasState   bool
	}{
		{
			name:       "compatible with state",
			versionTo:  nil,
			statusCode: 200,
			response: `{
				"runtime_version": "1.18.0",
				"stored_version": "1.17.0",
				"global_check": {
					"has_state": true,
					"is_compatible": true,
					"drop_everything": false
				}
			}`,
			wantErr:        false,
			wantCompatible: true,
			wantHasState:   true,
		},
		{
			name:       "no persisted state",
			versionTo:  nil,
			statusCode: 200,
			response: `{
				"runtime_version": "1.18.0",
				"global_check": {
					"has_state": false,
					"is_compatible": true,
					"drop_everything": false
				}
			}`,
			wantErr:        false,
			wantCompatible: true,
			wantHasState:   false,
		},
		{
			name:       "incompatible - requires full purge",
			versionTo:  nil,
			statusCode: 200,
			response: `{
				"runtime_version": "2.0.0",
				"stored_version": "1.0.0",
				"global_check": {
					"has_state": true,
					"is_compatible": false,
					"reason": "Major version incompatibility",
					"drop_everything": true
				}
			}`,
			wantErr:        false,
			wantCompatible: false,
			wantHasState:   true,
		},
		{
			name:       "with version_to parameter",
			versionTo:  func() *string { v := "2.0.0"; return &v }(),
			statusCode: 200,
			response: `{
				"runtime_version": "2.0.0",
				"global_check": {
					"has_state": true,
					"is_compatible": false,
					"drop_everything": false
				},
				"component_assessment": {
					"issues": [{
						"component": "model",
						"subcomponent": "prophet",
						"requirement": {
							"runtime_version": "2.0.0",
							"origin_version": "1.17.0",
							"min_state_version": "1.18.0",
							"description": "Prophet model state format changed"
						},
						"affected_entities": ["prophet_1", "prophet_2"]
					}],
					"models_to_purge": ["prophet_1", "prophet_2"],
					"should_purge_reader_data": false
				}
			}`,
			wantErr:        false,
			wantCompatible: false,
			wantHasState:   true,
		},
		{
			name:       "server error",
			versionTo:  nil,
			statusCode: 500,
			response:   `{"error":"internal error"}`,
			wantErr:    true,
		},
		{
			name:       "invalid json response",
			versionTo:  nil,
			statusCode: 200,
			response:   `{invalid}`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, r.URL.Path, "/api/v1/compatibility")
				assertEqual(t, r.Method, http.MethodGet)

				if tt.versionTo != nil {
					assertEqual(t, r.URL.Query().Get("version_to"), *tt.versionTo)
				}

				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.response))
			})
			defer server.Close()

			result, err := client.Compatibility(context.Background(), tt.versionTo)

			if (err != nil) != tt.wantErr {
				t.Errorf("Compatibility() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if result.GlobalCheck.IsCompatible != tt.wantCompatible {
					t.Errorf("is_compatible = %v, want %v", result.GlobalCheck.IsCompatible, tt.wantCompatible)
				}
				if result.GlobalCheck.HasState != tt.wantHasState {
					t.Errorf("has_state = %v, want %v", result.GlobalCheck.HasState, tt.wantHasState)
				}
			}
		})
	}
}

func TestCreateAutotuneTaskPreservesNamedQueriesWithoutLegacyExpression(t *testing.T) {
	client, server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var wire map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&wire); err != nil {
			t.Fatal(err)
		}
		if _, exists := wire["query"]; exists {
			t.Fatal("named input must not include a legacy expression")
		}
		var queries map[string]NamedQuerySpec
		if err := json.Unmarshal(wire["queries"], &queries); err != nil {
			t.Fatal(err)
		}
		assertEqual(t, len(queries), 2)
		assertEqual(t, queries["cpu_usage"].Expr, "cpu")
		assertEqual(t, queries["cpu_usage"].MinRelDevFromExpected[1], 15.0)
		assertEqual(t, queries["ram_usage"].MinRelDevFromExpected[0], 15.0)
		assertEqual(t, queries["ram_usage"].DataRange[0], "-Infinity")
		_, _ = w.Write([]byte(`{"task_id":"joint","status":"running"}`))
	})
	defer server.Close()
	result, err := client.CreateAutotuneTask(context.Background(), &AutotuneTaskRequest{
		TunedClassName: "temporal_envelope_multivariate", FrozenParams: map[string]any{"groupby": []string{"service"}},
		Queries: map[string]NamedQuerySpec{
			"cpu_usage": {Expr: "cpu", DetectionDirection: "above_expected", MinRelDevFromExpected: []float64{0, 15}},
			"ram_usage": {Expr: "ram", DataRange: []any{"-Infinity", "Infinity"}, DetectionDirection: "below_expected", MinRelDevFromExpected: []float64{15, 0}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, result.TaskID, "joint")
}
