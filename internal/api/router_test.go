package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/wyw14/cry-114/internal/model"
	"github.com/wyw14/cry-114/internal/monitor"
)

func TestHealthAndPageRoutes(t *testing.T) {
	status, err := monitor.NewStatus(model.RealClock{})
	if err != nil {
		t.Fatal(err)
	}
	web := t.TempDir()
	if err := os.WriteFile(filepath.Join(web, "sequence.html"), []byte("sequence operations"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := &Server{deps: Dependencies{Clock: model.RealClock{}, Status: status}, webDir: web}
	server.router = server.routes()
	for _, path := range []string{"/healthz", "/sequence"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, response.Code)
		}
	}
}
