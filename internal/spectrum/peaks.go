// 峰值检测：在透射谱上定位局域极大值。
package spectrum

import (
	"fmt"
	"math"
)

// PeakProminenceThreshold 是峰值判定的最小相对高度：
// 只有透射率 ≥ 全局最大值的该比例才被承认为峰。
//
// R=0 时透射率恒为 1，任意两点间无局部极大，恰好无峰；
// 阈值越高，越能拒绝网格抖动造成的假峰。
const PeakProminenceThreshold = 0.5

// Peak 是透射谱上的一个共振峰。
type Peak struct {
	WavelengthM  float64 // 峰位波长（m）
	Transmission float64 // 峰位透射率
	Order        int     // 对应共振级次 m = round(2nLcosθ/λ)
	FWHM         float64 // 实测半高全宽（m）；无法测量时为 -1
}

// FindPeaks 在透射谱上定位所有满足条件的局域极大值。
//
// 判定规则：点 i 同时满足 T[i] ≥ T[i−1]、T[i] > T[i+1] 且
// T[i] ≥ max(T)·minProminence。网格端点不参与判定（半峰可能被
// 波段边界切掉，不作数）。峰级次由腔参数精确回填。
func FindPeaks(cfg ScanConfig, transmissions []float64, minProminence float64) []Peak {
	ws := cfg.Grid.Wavelengths()
	if len(ws) != len(transmissions) || len(ws) < 3 {
		return nil
	}
	globalMax := maxFloat(transmissions)
	if globalMax <= 0 {
		return nil
	}
	threshold := globalMax * minProminence
	peaks := make([]Peak, 0, 8)
	for i := 1; i < len(transmissions)-1; i++ {
		t := transmissions[i]
		if t < threshold {
			continue
		}
		if t < transmissions[i-1] || t <= transmissions[i+1] {
			continue
		}
		peaks = append(peaks, Peak{
			WavelengthM:  ws[i],
			Transmission: t,
			Order:        resonanceOrder(cfg, ws[i]),
			FWHM:         measureFWHM(ws, transmissions, i),
		})
	}
	return peaks
}

// resonanceOrder 由腔与波长给出共振级次；无法计算（波长超界）时返回 0。
func resonanceOrder(cfg ScanConfig, wavelengthM float64) int {
	order, err := cfg.Cavity.ResonanceOrder(wavelengthM)
	if err != nil {
		return 0
	}
	return order
}

// measureFWHM 在峰值索引处向两侧扫描到半高，线性插值求半高全宽。
//
// 峰贴到网格边界时无法同时找到两个半高交点，返回 -1 表示不可测。
func measureFWHM(ws, ts []float64, peakIdx int) float64 {
	peakT := ts[peakIdx]
	if peakT <= 0 {
		return -1
	}
	half := peakT / 2

	// 左半高交点：向短波长方向走，直到越过半高。
	li := peakIdx
	for li > 0 && ts[li-1] >= half {
		li--
	}
	if li == 0 {
		return -1
	}
	left := crossingWavelength(ws[li-1], ts[li-1], ws[li], ts[li], half)

	// 右半高交点：向长波长方向走，直到越过半高。
	ri := peakIdx
	for ri < len(ts)-1 && ts[ri+1] >= half {
		ri++
	}
	if ri == len(ts)-1 {
		return -1
	}
	right := crossingWavelength(ws[ri], ts[ri], ws[ri+1], ts[ri+1], half)

	if right <= left {
		return -1
	}
	return right - left
}

// crossingWavelength 在相邻采样点 (x0,t0)、(x1,t1) 之间对透射率 half
// 做线性插值，返回对应的波长。要求 t0 与 t1 位于 half 两侧。
func crossingWavelength(x0, t0, x1, t1, half float64) float64 {
	if t1 == t0 {
		return (x0 + x1) / 2
	}
	return x0 + (half-t0)*(x1-x0)/(t1-t0)
}

// maxFloat 返回切片最大值。
func maxFloat(vs []float64) float64 {
	m := math.Inf(-1)
	for _, v := range vs {
		if v > m {
			m = v
		}
	}
	return m
}

// errDimensionMismatch 报告波长与透射数组长度不一致。
func errDimensionMismatch(nw, nt int) error {
	return fmt.Errorf("波长与透射数组长度不一致：%d vs %d", nw, nt)
}
