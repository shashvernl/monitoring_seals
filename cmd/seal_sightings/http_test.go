package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_sightings_api"
)

func TestRouter(t *testing.T) {
	t.Chdir("../..")

	router, err := newRouter(
		t.Context(),
		pb.UnimplementedSealSightingsServiceServer{},
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]int{
		"/swagger/":             200,
		"/swagger/openapi.json": 200,
		"/api/v1/species":       501,
		"/api/v1/missing":       404,
	}

	for path, want := range tests {
		w := httptest.NewRecorder()

		router.ServeHTTP(
			w,
			httptest.NewRequest(
				"GET",
				path,
				nil,
			),
		)

		if w.Code != want {
			t.Errorf(
				"%s: %d",
				path,
				w.Code,
			)
		}

		if path == "/swagger/openapi.json" &&
			!json.Valid(w.Body.Bytes()) {
			t.Error("некорректный JSON")
		}
	}
}

func TestLocalSwagger(t *testing.T) {
	t.Chdir("../..")
	dir := t.TempDir()
	t.Setenv("SWAGGER_UI_DIR", dir)
	stub := pb.UnimplementedSealSightingsServiceServer{}
	if _, err := newRouter(t.Context(), stub); !os.IsNotExist(err) {
		t.Fatalf("нет ресурсов Swagger: %v", err)
	}
	files := []string{"swagger-ui.css", "swagger-ui-bundle.js"}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(file), 0600); err != nil {
			t.Fatal(err)
		}
	}
	h, err := newRouter(t.Context(), stub)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Body.String()
	}
	page := get("/swagger/")
	if strings.Contains(page, "cdn.jsdelivr.net") {
		t.Fatal("осталась зависимость от CDN")
	}
	for _, file := range files {
		path := "/swagger/assets/" + file
		if !strings.Contains(page, path) || get(path) != file {
			t.Fatalf("ошибка загрузки %s", path)
		}
	}
	spec := get("/swagger/openapi.json")
	for _, key := range []string{"SealBase", "speciesId", "sightingDate", "/api/v1/statistics"} {
		if !strings.Contains(spec, key) {
			t.Errorf("в спецификации нет %s", key)
		}
	}
}
