package sharedmiddleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sharedlogger "github.com/doble97/auth_go/internal/shared/platform/logger"
)

func TestLoggerMiddleware_CallsNextAndLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := &sharedlogger.Logger{Logger: log.New(&buf, "", 0)}

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ok"))
	})

	wrapped := LoggerMiddleware(logger)(h)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test-path", nil)
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, rec.Code)
	}

	logOutput := buf.String()
	if !strings.Contains(logOutput, "Method: GET") {
		t.Fatalf("expected log to contain method, got %q", logOutput)
	}
	if !strings.Contains(logOutput, "Path: /test-path") {
		t.Fatalf("expected log to contain path, got %q", logOutput)
	}
}
