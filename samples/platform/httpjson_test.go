package platform

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	// input is the struct each request body is decoded into.
	type input struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name     string
		body     string
		wantErr  bool
		wantIs   error  // if set, the error must match this with errors.Is
		wantName string // checked only when no error is expected
	}{
		{name: "valid body", body: `{"name":"Sara"}`, wantName: "Sara"},
		{name: "malformed json", body: `{"name":`, wantErr: true},
		{name: "unknown field", body: `{"name":"Sara","isAdmin":true}`, wantErr: true},
		{name: "empty body", body: ``, wantErr: true},
		{name: "two json values", body: `{"name":"a"}{"name":"b"}`, wantErr: true},
		{
			name:    "oversized body",
			body:    `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`,
			wantErr: true,
			wantIs:  ErrBodyTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			var dst input
			err := ReadJSON(rec, req, &dst)

			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("error = %v, want %v", err, tt.wantIs)
			}
			if !tt.wantErr && dst.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", dst.Name, tt.wantName)
			}
		})
	}
}
