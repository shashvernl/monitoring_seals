package sealstatistics

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/shashvernl/monitoring_seals/internal/pb/models"
	pb "github.com/shashvernl/monitoring_seals/internal/pb/seal_statistics_api"
)

type statisticsStub struct {
	pb.UnimplementedSealStatisticsServiceServer
	filter *models.SealSightingFilter
}

func (s *statisticsStub) GetSealStatistics(_ context.Context, filter *models.SealSightingFilter) (*models.SealStatistics, error) {
	s.filter = filter
	return &models.SealStatistics{TotalSightings: 3}, nil
}

func TestStatisticsGateway(t *testing.T) {
	t.Chdir("../../..")
	stub := &statisticsStub{}
	router, err := newRouter(t.Context(), stub)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/api/v1/statistics?speciesId=12", nil)
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var result struct {
		Total string `json:"totalSightings"`
	}
	if w.Code != 200 || stub.filter.GetSpeciesId() != 12 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Total != "3" || w.Header().Get("Access-Control-Allow-Origin") != req.Header.Get("Origin") {
		t.Fatalf("GET statistics: status=%d filter=%v body=%s headers=%v", w.Code, stub.filter, w.Body.String(), w.Header())
	}
}
