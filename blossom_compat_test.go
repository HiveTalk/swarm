package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBlossomUploadOptionsAdvertisesSupportedMethods(t *testing.T) {
	called := false
	handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodOptions, "/upload", nil))

	if called {
		t.Fatal("OPTIONS should be answered by the compatibility middleware")
	}
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	for header, want := range map[string]string{
		"Allow":                         blossomUploadMethods,
		"Access-Control-Allow-Methods":  blossomUploadMethods,
		"Access-Control-Allow-Origin":   "*",
		"Access-Control-Expose-Headers": "Allow, X-Reason",
		"Access-Control-Allow-Headers":  "Authorization, Content-Type, X-Content-Type, X-Content-Length, X-SHA-256, *",
		"Access-Control-Max-Age":        "86400",
	} {
		if got := recorder.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("OPTIONS body length = %d, want 0", recorder.Body.Len())
	}
}

func TestBlossomUploadRejectsUnsupportedMethodsWithAllow(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Fatal("unsupported methods must not reach the wrapped upload handler")
			}))

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(method, "/upload", nil))

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
			}
			if got := recorder.Header().Get("Allow"); got != blossomUploadMethods {
				t.Fatalf("Allow = %q, want %q", got, blossomUploadMethods)
			}
			if got := recorder.Header().Get("X-Reason"); got == "" {
				t.Fatal("X-Reason should explain the correct upload method")
			}
		})
	}
}

func TestBlossomUploadInvalidAuthorizationUsesUnauthorized(t *testing.T) {
	handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Reason", "invalid \"Authorization\": event expired")
		w.WriteHeader(http.StatusNotFound)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/upload", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if got := recorder.Header().Get("Access-Control-Expose-Headers"); got != "Allow, X-Reason" {
		t.Fatalf("Access-Control-Expose-Headers = %q", got)
	}
}

func TestBlossomUploadCheckInvalidAuthorizationUsesUnauthorized(t *testing.T) {
	handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Reason", "event expired")
		w.WriteHeader(http.StatusBadRequest)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodHead, "/upload", nil))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestBlossomUploadOtherNotFoundIsUnchanged(t *testing.T) {
	handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Reason", "file not found")
		w.WriteHeader(http.StatusNotFound)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPut, "/upload", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestBlossomCompatibilityDoesNotAlterOtherPaths(t *testing.T) {
	handler := blossomUploadCompatibility(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodOptions, "/mirror", nil))

	if recorder.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusTeapot)
	}
	if got := recorder.Header().Get("Allow"); got != "" {
		t.Fatalf("Allow = %q, want empty", got)
	}
}
