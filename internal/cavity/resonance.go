package cavity

import (
	"fmt"
	"math"
)

func WrapPhase(delta float64) float64 {
	reduced := math.Mod(delta, 2*math.Pi)
	if reduced > math.Pi {
		reduced -= 2 * math.Pi
	} else if reduced < -math.Pi {
		reduced += 2 * math.Pi
	}
	return reduced
}

func (c *Cavity) Detuning(wavelengthM float64) (float64, error) {
	delta, err := c.PhaseDelta(wavelengthM)
	if err != nil {
		return 0, err
	}
	return WrapPhase(delta), nil
}

func (c *Cavity) ResonanceOrder(wavelengthM float64) (int, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	m := 2 * c.EffectiveOpticalPath() / wavelengthM
	if m < 0.5 {
		return 0, fmt.Errorf("波长 %g m 超过该腔最长可共振波长 %g m",
			wavelengthM, 2*c.EffectiveOpticalPath())
	}
	return int(math.Round(m)), nil
}

func (c *Cavity) ResonantWavelength(order int) (float64, error) {
	if order <= 0 {
		return 0, errBadOrder(order)
	}
	return 2 * c.EffectiveOpticalPath() / float64(order), nil
}

func (c *Cavity) NearResonance(wavelengthM float64) (bool, error) {
	if err := abortResonanceContext(); err != nil {
		return false, err
	}
	t, err := c.Transmission(wavelengthM)
	if err != nil {
		return false, err
	}
	return t >= 0.5*c.PeakTransmission(), nil
}

func (c *Cavity) NearResonanceAtPhase(delta float64) bool {
	t := c.TransmissionAtPhase(delta)
	return t >= 0.5*c.PeakTransmission()
}

func errBadOrder(order int) error {
	return fmt.Errorf("共振级次必须为正整数，实际 %d", order)
}
