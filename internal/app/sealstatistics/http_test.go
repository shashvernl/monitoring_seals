package sealstatistics

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
)

func TestRouter(t *testing.T) {
	t.Chdir("../../..")

	router, err := newRouter(
		t.Context(),
		pb.UnimplementedSealStatisticsServiceServer{},
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]int{
		"/swagger/":          404,
		"/swagger.json":      200,
		"/api/v1/statistics": 501,
		"/api/v1/missing":    404,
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

		if path == "/swagger.json" &&
			!json.Valid(w.Body.Bytes()) {
			t.Error("некорректный JSON")
		}
	}
}
