package spectrum

import (
	"fmt"
	"math"
)

type SpacingStats struct {
	Count              int
	MeanWavelengthM    float64
	MeanWavenumber     float64
	ExpectedWavenumber float64
	DeviationPercent   float64
	ConsistentWithFSR  bool
}

const SpacingTolerancePercent = 1.0

func PeakSpacing(cfg ScanConfig, peaks []Peak) (*SpacingStats, error) {
	expected := cfg.Cavity.FSRWavenumber()
	if len(peaks) < 2 {
		return &SpacingStats{
			Count:              0,
			ExpectedWavenumber: expected,
		}, nil
	}
	var wlSum, wnSum float64
	count := len(peaks) - 1
	for i := 0; i+1 < len(peaks); i++ {
		dWL := peaks[i+1].WavelengthM - peaks[i].WavelengthM
		if dWL <= 0 {
			return nil, fmt.Errorf("峰序列波长未严格递增（第 %d、%d 个峰）", i, i+1)
		}
		dWN := math.Abs(1/peaks[i+1].WavelengthM - 1/peaks[i].WavelengthM)
		wlSum += dWL
		wnSum += dWN
	}
	meanWL := wlSum / float64(count)
	meanWN := wnSum / float64(count)
	deviation := 100 * math.Abs(meanWN-expected) / expected
	return &SpacingStats{
		Count:              count,
		MeanWavelengthM:    meanWL,
		MeanWavenumber:     meanWN,
		ExpectedWavenumber: expected,
		DeviationPercent:   deviation,
		ConsistentWithFSR:  deviation <= SpacingTolerancePercent,
	}, nil
}
