package main

import (
	"encoding/json"
	"net/http/httptest"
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
