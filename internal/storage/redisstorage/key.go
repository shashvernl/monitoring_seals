package redisstorage

import (
	"fmt"
	"strconv"
	"time"

	"github.com/shashvernl/monitoring_seals/internal/models"
)

const (
	statisticsKeyPrefix  = "sealbase:statistics"
	statisticsVersionKey = "sealbase:statistics:version"
	emptyFilterValue     = "all"
)

func buildStatisticsKey(
	filter models.SealSightingFilter,
	version uint64,
) string {
	return fmt.Sprintf(
		"%s:v%d:id:%s:species:%s:region:%s:from:%s:to:%s",
		statisticsKeyPrefix,
		version,
		formatID(filter.ID),
		formatID(filter.SpeciesID),
		formatID(filter.RegionID),
		formatDate(filter.DateFrom),
		formatDate(filter.DateTo),
	)
}

func formatID(id *uint64) string {
	if id == nil {
		return emptyFilterValue
	}
	return strconv.FormatUint(*id, 10)
}

func formatDate(date *time.Time) string {
	if date == nil {
		return emptyFilterValue
	}
	return date.UTC().Format(time.RFC3339Nano)
}
