package spectrum

import (
	"fabry-fp/internal/cavity"
)

type ScanResult struct {
	Config            ScanConfig
	WavelengthsM      []float64
	Transmissions     []float64
	FSRHz             float64
	FSRWavelengthM    float64
	Finesse           float64
	EffectiveFinesse  float64
	PeakTransmission  float64
	OffResonanceFloor float64
	Peaks             []Peak
	Spacing           *SpacingStats
	ExpectedPeaks     float64
}

func Scan(cfg ScanConfig) (*ScanResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	ws := cfg.Grid.Wavelengths()
	ts := make([]float64, len(ws))
	for i, w := range ws {
		t, err := cfg.Cavity.Transmission(w)
		if err != nil {
			return nil, err
		}
		ts[i] = t
	}
	ts = overlayTxScratch(ts)
	return AssembleScanResult(cfg, ws, ts)
}

func AssembleScanResult(cfg ScanConfig, ws, ts []float64) (*ScanResult, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if len(ws) != len(ts) || len(ws) < 2 {
		return nil, errDimensionMismatch(len(ws), len(ts))
	}
	fsrWL, err := cfg.Cavity.FSRWavelength(cfg.Grid.MaxM)
	if err != nil {
		return nil, err
	}
	peaks := FindPeaks(cfg, ts, PeakProminenceThreshold)
	spacing, err := PeakSpacing(cfg, peaks)
	if err != nil {
		return nil, err
	}
	return &ScanResult{
		Config:            cfg,
		WavelengthsM:      ws,
		Transmissions:     ts,
		FSRHz:             cfg.Cavity.FSRHz(),
		FSRWavelengthM:    fsrWL,
		Finesse:           cavity.Finesse(cfg.Cavity.Reflect),
		EffectiveFinesse:  cavity.EffectiveFinesse(cfg.Cavity.Reflect, cfg.Cavity.Absorption),
		PeakTransmission:  cfg.Cavity.PeakTransmission(),
		OffResonanceFloor: cfg.Cavity.OffResonanceTransmission(),
		Peaks:             peaks,
		Spacing:           spacing,
		ExpectedPeaks:     cfg.ExpectedPeakCount(),
	}, nil
}
