package spectrum

import "fabry-fp/internal/cavity"

type BatchItem struct {
	FSRHz float64 `json:"fsr_hz"`
	Error string  `json:"error,omitempty"`
}

func BatchScan(configs []ScanConfig) []BatchItem {
	out := make([]BatchItem, 0, len(configs))
	for _, cfg := range configs {
		res, err := Scan(cfg)
		if err != nil {
			out = append(out, BatchItem{Error: err.Error()})
			continue
		}
		out = append(out, BatchItem{FSRHz: res.FSRHz})
	}
	return out
}

func CompareBands(left, right ScanConfig) (struct {
	LeftFSR  float64 `json:"left_fsr_hz"`
	RightFSR float64 `json:"right_fsr_hz"`
	Ratio    float64 `json:"ratio"`
}, error) {
	l, err := Scan(left)
	if err != nil {
		return struct {
			LeftFSR  float64 `json:"left_fsr_hz"`
			RightFSR float64 `json:"right_fsr_hz"`
			Ratio    float64 `json:"ratio"`
		}{}, err
	}
	r, err := Scan(right)
	if err != nil {
		return struct {
			LeftFSR  float64 `json:"left_fsr_hz"`
			RightFSR float64 `json:"right_fsr_hz"`
			Ratio    float64 `json:"ratio"`
		}{}, err
	}
	ratio := 0.0
	if l.FSRHz != 0 {
		ratio = r.FSRHz / l.FSRHz
	}
	return struct {
		LeftFSR  float64 `json:"left_fsr_hz"`
		RightFSR float64 `json:"right_fsr_hz"`
		Ratio    float64 `json:"ratio"`
	}{LeftFSR: l.FSRHz, RightFSR: r.FSRHz, Ratio: ratio}, nil
}

func DefaultAirGapScan() (ScanConfig, error) {
	c, err := cavity.PresetAirGap()
	if err != nil {
		return ScanConfig{}, err
	}
	cfg, err := NewScanConfig(*c, Grid{MinM: 5.5e-7, MaxM: 6.5e-7, Points: 501})
	if err != nil {
		return ScanConfig{}, err
	}
	return *cfg, nil
}

func PeakCounts(configs []ScanConfig) []int {
	out := make([]int, 0, len(configs))
	for _, cfg := range configs {
		res, err := Scan(cfg)
		if err != nil {
			out = append(out, 0)
			continue
		}
		out = append(out, len(res.Peaks))
	}
	return out
}
