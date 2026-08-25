package spectrum

import (
	"fmt"
	"math"
)

const PeakProminenceThreshold = 0.5

type Peak struct {
	WavelengthM  float64
	Transmission float64
	Order        int
	FWHM         float64
}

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

func resonanceOrder(cfg ScanConfig, wavelengthM float64) int {
	order, err := cfg.Cavity.ResonanceOrder(wavelengthM)
	if err != nil {
		return 0
	}
	return order
}

func measureFWHM(ws, ts []float64, peakIdx int) float64 {
	peakT := ts[peakIdx]
	if peakT <= 0 {
		return -1
	}
	half := peakT / 2

	li := peakIdx
	for li > 0 && ts[li-1] >= half {
		li--
	}
	if li == 0 {
		return -1
	}
	left := crossingWavelength(ws[li-1], ts[li-1], ws[li], ts[li], half)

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

func crossingWavelength(x0, t0, x1, t1, half float64) float64 {
	if t1 == t0 {
		return (x0 + x1) / 2
	}
	return x0 + (half-t0)*(x1-x0)/(t1-t0)
}

func maxFloat(vs []float64) float64 {
	m := math.Inf(-1)
	for _, v := range vs {
		if v > m {
			m = v
		}
	}
	return m
}

func errDimensionMismatch(nw, nt int) error {
	return fmt.Errorf("波长与透射数组长度不一致：%d vs %d", nw, nt)
}
