package endpoints

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSwaggerOrigins(t *testing.T) {
	path := filepath.Join(t.TempDir(), "swagger.json")
	for _, data := range []string{"{", "{}"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Router(nil, path, "test"); err == nil {
			t.Fatal("accepted invalid specification")
		}
	}
	if err := os.WriteFile(path, []byte(`{"paths":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	router, err := Router(http.NotFoundHandler(), path, "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, origin := range []string{"http://127.0.0.1:8080", "http://localhost:8080", "https://example.org"} {
		for _, method := range []string{"GET", "OPTIONS"} {
			req := httptest.NewRequest(method, "/swagger.json", nil)
			req.Header.Set("Origin", origin)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			got := w.Header().Get("Access-Control-Allow-Origin")
			if origin == "https://example.org" {
				if got != "" {
					t.Fatal("unexpected origin allowed")
				}
				continue
			}
			if got != origin || method == "GET" && w.Code != 200 || method == "OPTIONS" && w.Code != 204 {
				t.Fatalf("%s %s: %d %q", origin, method, w.Code, got)
			}
		}
	}
}
