// 单波长核算的结果聚合与导出。
package cavity

// SingleResult 是一次"腔参数 + 波长 → 透射率"核算的完整结果。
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

// EvaluateSingle 对给定腔在波长 λ 处做一次完整核算。
//
// 非法波长返回 error；合法时所有派生量（相位、失谐、级次、FSR、
// 精细度）一次性算齐，避免调用方重复调用底层函数。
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

// AtResonance 报告该结果是否落在透射峰半高内。
func (r *SingleResult) AtResonance() bool {
	return r.NearResonance
}
