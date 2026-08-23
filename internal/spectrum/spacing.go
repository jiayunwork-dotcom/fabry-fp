// 峰值间隔统计：实测峰间隔与 FSR 对账。
package spectrum

import (
	"fmt"
	"math"
)

// SpacingStats 统计相邻透射峰之间的间隔，并与解析 FSR 对账。
type SpacingStats struct {
	Count              int     // 参与统计的间隔数
	MeanWavelengthM    float64 // 相邻峰波长间隔均值（m）
	MeanWavenumber     float64 // 相邻峰波数间隔均值（1/m）
	ExpectedWavenumber float64 // 解析值 1/(2nLcosθ)
	DeviationPercent   float64 // 均值相对解析值的偏离（%）
	ConsistentWithFSR  bool    // 偏离是否在容差内
}

// SpacingTolerancePercent 是峰间隔与 FSR 对账的允许偏离（%）。
//
// 采样网格对峰位的量化误差、以及 FSR 波长近似（m ≫ 1）都会带来
// 少量偏离；1% 容差足以区分"间隔等于 FSR"与"间隔差一倍"两类情况。
const SpacingTolerancePercent = 1.0

// PeakSpacing 计算峰序列的间隔统计。少于两个峰时无法统计，如实报告。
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
