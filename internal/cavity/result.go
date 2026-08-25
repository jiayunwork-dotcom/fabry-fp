package cavity

type SingleResult struct {
	Cavity           *Cavity
	WavelengthM      float64
	Transmission     float64
	PhaseDeltaRad    float64
	DetuningRad      float64
	NearResonance    bool
	ResonanceOrder   int
	PeakTransmission float64
	Finesse          float64
	FSRHz            float64
	FSRWavelengthM   float64
}

func EvaluateSingle(c *Cavity, wavelengthM float64) (*SingleResult, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return nil, err
	}
	delta, err := c.PhaseDelta(wavelengthM)
	if err != nil {
		return nil, err
	}
	t := c.TransmissionAtPhase(delta)
	order, err := c.ResonanceOrder(wavelengthM)
	if err != nil {
		order = 0
	}
	fsrWL, err := c.FSRWavelength(wavelengthM)
	if err != nil {
		return nil, err
	}
	return &SingleResult{
		Cavity:           c,
		WavelengthM:      wavelengthM,
		Transmission:     t,
		PhaseDeltaRad:    delta,
		DetuningRad:      WrapPhase(delta),
		NearResonance:    c.NearResonanceAtPhase(delta),
		ResonanceOrder:   order,
		PeakTransmission: c.PeakTransmission(),
		Finesse:          Finesse(c.Reflect),
		FSRHz:            c.FSRHz(),
		FSRWavelengthM:   fsrWL,
	}, nil
}

func (r *SingleResult) AtResonance() bool {
	return r.NearResonance
}
