package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hh-rail/domain"
	"hh-rail/internal/api"
	"hh-rail/internal/errors"
	"hh-rail/internal/metrics"
	"hh-rail/lib/logger"
	"hh-rail/usecase"
)

func setupHandlers() *api.Handlers {
	l := logger.New(false)
	gs := usecase.NewGraphService[domain.Town](domain.TownParser{}, l)
	m := metrics.NewRegistry()
	return api.NewHandlers(gs, m, l)
}

func TestHandlers_UpdateGraph_Errors(t *testing.T) {
	h := setupHandlers()

	tests := []struct {
		name           string
		body           string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "Invalid format",
			body:           "INVALID",
			expectedStatus: http.StatusBadRequest,
			expectedCode:   errors.CodeBadRequest,
		},
		{
			name:           "Empty body",
			body:           "",
			expectedStatus: http.StatusBadRequest,
			expectedCode:   errors.CodeBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/admin/graph", bytes.NewBufferString(tt.body))
			w := httptest.NewRecorder()

			h.UpdateGraph(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			var errBody api.Error
			if err := json.NewDecoder(w.Body).Decode(&errBody); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}

			if errBody.Code != tt.expectedCode {
				t.Errorf("expected code %s, got %s", tt.expectedCode, errBody.Code)
			}
		})
	}
}

func TestHandlers_ComputeDistance_Errors(t *testing.T) {
	h := setupHandlers()
	// Seed with some data
	h.UpdateGraph(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/graph", bytes.NewBufferString("AB5, BC4")))

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "No such route",
			body:           map[string]interface{}{"path": []string{"A", "C"}},
			expectedStatus: http.StatusNotFound,
			expectedCode:   errors.CodeNotFound,
		},
		{
			name:           "Invalid town code",
			body:           map[string]interface{}{"path": []string{"A", "1"}},
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   errors.CodeUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/routes/distance", bytes.NewBuffer(jsonBody))
			w := httptest.NewRecorder()

			h.ComputeDistance(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			var errBody api.Error
			if err := json.NewDecoder(w.Body).Decode(&errBody); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}

			if errBody.Code != tt.expectedCode {
				t.Errorf("expected code %s, got %s", tt.expectedCode, errBody.Code)
			}
		})
	}
}

func TestHandlers_ShortestPath_Errors(t *testing.T) {
	h := setupHandlers()
	h.UpdateGraph(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/graph", bytes.NewBufferString("AB5, BC4")))

	tests := []struct {
		name           string
		from           string
		to             string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "No such route",
			from:           "A",
			to:             "D",
			expectedStatus: http.StatusNotFound,
			expectedCode:   errors.CodeNotFound,
		},
		{
			name:           "Invalid town code",
			from:           "A",
			to:             "1",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   errors.CodeUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := api.ShortestPathParams{From: tt.from, To: tt.to}
			req := httptest.NewRequest(http.MethodGet, "/routes/shortest?from="+tt.from+"&to="+tt.to, nil)
			w := httptest.NewRecorder()

			h.ShortestPath(w, req, params)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			var errBody api.Error
			if err := json.NewDecoder(w.Body).Decode(&errBody); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}

			if errBody.Code != tt.expectedCode {
				t.Errorf("expected code %s, got %s", tt.expectedCode, errBody.Code)
			}
		})
	}
}

func TestHandlers_CountByStops_Errors(t *testing.T) {
	h := setupHandlers()
	h.UpdateGraph(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/graph", bytes.NewBufferString("AB5, BC4")))

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		expectedCode   string
	}{
		{
			name: "Negative maxStops",
			body: map[string]interface{}{
				"from":     "A",
				"to":       "B",
				"maxStops": -1,
			},
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   errors.CodeUnprocessableEntity,
		},
		{
			name: "Invalid from town",
			body: map[string]interface{}{
				"from":     "1",
				"to":       "B",
				"maxStops": 5,
			},
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   errors.CodeUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/routes/count-by-stops", bytes.NewBuffer(jsonBody))
			w := httptest.NewRecorder()

			h.CountByStops(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			var errBody api.Error
			if err := json.NewDecoder(w.Body).Decode(&errBody); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}

			if errBody.Code != tt.expectedCode {
				t.Errorf("expected code %s, got %s", tt.expectedCode, errBody.Code)
			}
		})
	}
}

func TestHandlers_SearchRoutes_Errors(t *testing.T) {
	h := setupHandlers()
	h.UpdateGraph(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/graph", bytes.NewBufferString("AB5, BC4")))

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		expectedCode   string
	}{
		{
			name: "Invalid from town",
			body: map[string]interface{}{
				"from": "1",
				"to":   "B",
			},
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   errors.CodeUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/routes/search", bytes.NewBuffer(jsonBody))
			w := httptest.NewRecorder()

			h.SearchRoutes(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}

			var errBody api.Error
			if err := json.NewDecoder(w.Body).Decode(&errBody); err != nil {
				t.Fatalf("failed to decode error body: %v", err)
			}

			if errBody.Code != tt.expectedCode {
				t.Errorf("expected code %s, got %s", tt.expectedCode, errBody.Code)
			}
		})
	}
}
