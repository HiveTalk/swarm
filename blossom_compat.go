package main

import (
	"log"
	"net/http"
	"strings"
)

const blossomUploadMethods = "HEAD, PUT, OPTIONS"

func blossomUploadCompatibility(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload" {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Expose-Headers", "Allow, X-Reason")

		if r.Method == http.MethodOptions {
			setBlossomUploadMethodHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != http.MethodPut && r.Method != http.MethodHead {
			setBlossomUploadMethodHeaders(w)
			w.Header().Set("X-Reason", "method not allowed; use PUT /upload for Blossom uploads")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(&blossomUploadStatusWriter{ResponseWriter: w, method: r.Method}, r)
	})
}

func setBlossomUploadMethodHeaders(w http.ResponseWriter) {
	w.Header().Set("Allow", blossomUploadMethods)
	w.Header().Set("Access-Control-Allow-Methods", blossomUploadMethods)
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Content-Type, X-Content-Length, X-SHA-256, *")
	w.Header().Set("Access-Control-Max-Age", "86400")
}

type blossomUploadStatusWriter struct {
	http.ResponseWriter
	method      string
	wroteHeader bool
}

func (w *blossomUploadStatusWriter) WriteHeader(status int) {
	if status == http.StatusNotFound && strings.HasPrefix(w.Header().Get("X-Reason"), "invalid \"Authorization\":") {
		status = http.StatusUnauthorized
	}
	if w.method == http.MethodHead && status == http.StatusBadRequest {
		status = http.StatusUnauthorized
	}
	if !w.wroteHeader {
		w.wroteHeader = true
		logBlossomUploadOutcome(w.method, status, w.Header().Get("X-Reason"))
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *blossomUploadStatusWriter) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func logBlossomUploadOutcome(method string, status int, reason string) {
	if method != http.MethodPut && status < http.StatusBadRequest {
		return
	}
	log.Printf("Blossom upload response: method=%s status=%d reason=%q", method, status, reason)
}
