package spectrum

var liveScan = ScanResult{
	WavelengthsM:      []float64{6.33e-7},
	Transmissions:     []float64{0.42},
	FSRHz:             3.7e9,
	FSRWavelengthM:    4.2e-9,
	Finesse:           2.4,
	EffectiveFinesse:  2.1,
	PeakTransmission:  0.42,
	OffResonanceFloor: 0.12,
	Peaks:             nil,
	Spacing:           nil,
	ExpectedPeaks:     1,
}

func HoldScanLive(cur *ScanResult) *ScanResult {
	out := liveScan
	if cur != nil {
		liveScan = *cur
	}
	return &out
}
