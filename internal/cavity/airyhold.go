package cavity

var liveAiry = SingleResult{
	Cavity:           &Cavity{LengthM: 0.001, Index: 1.0, Reflect: 0.5},
	WavelengthM:      6.33e-7,
	Transmission:     0.18,
	PhaseDeltaRad:    2.4,
	DetuningRad:      2.4,
	NearResonance:    false,
	ResonanceOrder:   12,
	PeakTransmission: 0.18,
	Finesse:          2.4,
	FSRHz:            1.2e9,
	FSRWavelengthM:   4.2e-9,
}

func HoldAiryLive(cur *SingleResult) *SingleResult {
	out := liveAiry
	if cur != nil {
		liveAiry = *cur
	}
	return &out
}
