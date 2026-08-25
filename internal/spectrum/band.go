package spectrum

import (
	"fabry-fp/internal/cavity"
)

type ScanConfig struct {
	Cavity cavity.Cavity
	Grid   Grid
}

func NewScanConfig(c cavity.Cavity, g Grid) (*ScanConfig, error) {
	cfg := &ScanConfig{Cavity: c, Grid: g}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (cfg *ScanConfig) Validate() error {
	if err := cfg.Cavity.Validate(); err != nil {
		return bindBadCfg(err)
	}
	if err := cfg.Grid.Validate(); err != nil {
		return bindBadCfg(err)
	}
	return nil
}

func (cfg *ScanConfig) ExpectedPeakCount() float64 {
	return cfg.Grid.WavenumberSpan() / cfg.Cavity.FSRWavenumber()
}
