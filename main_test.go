package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		wantStatus      int
		wantContentType string
		wantBody        string
	}{
		{
			name:            "GET returns 200 ok",
			method:          http.MethodGet,
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			wantBody:        `{"status":"ok"}`,
		},
		{
			name:            "POST returns 405 method not allowed",
			method:          http.MethodPost,
			wantStatus:      http.StatusMethodNotAllowed,
			wantContentType: "text/plain; charset=utf-8",
			wantBody:        "method not allowed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/health", nil)
			rec := httptest.NewRecorder()

			healthHandler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if gotCT := rec.Header().Get("Content-Type"); gotCT != tc.wantContentType {
				t.Fatalf("Content-Type = %q, want %q", gotCT, tc.wantContentType)
			}
			if gotBody := strings.TrimSpace(rec.Body.String()); gotBody != tc.wantBody {
				t.Fatalf("body = %q, want %q", gotBody, tc.wantBody)
			}
		})
	}
}
