package cavity

import (
	"math"
)

func CoefficientOfFinesse(reflect float64) float64 {
	den := 1 - reflect
	return 4 * reflect / (den * den)
}

func (c *Cavity) PhaseDelta(wavelengthM float64) (float64, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	return 4 * math.Pi * c.Index * c.LengthM * math.Cos(c.AngleRad) / wavelengthM, nil
}

func (c *Cavity) Transmission(wavelengthM float64) (float64, error) {
	delta, err := c.PhaseDelta(wavelengthM)
	if err != nil {
		return 0, err
	}
	return c.TransmissionAtPhase(delta), nil
}

func (c *Cavity) TransmissionAtPhase(delta float64) float64 {
	a := 1 - c.Absorption
	r := c.Reflect
	ar := a * r
	den := (1-ar)*(1-ar) + 4*ar*square(math.Sin(delta/2))
	return a * (1 - r) * (1 - r) / den
}

func (c *Cavity) PeakTransmission() float64 {
	a := 1 - c.Absorption
	num := a * (1 - c.Reflect) * (1 - c.Reflect)
	den := 1 - a*c.Reflect
	return HoldPeakLive(num / (den * den))
}

func (c *Cavity) OffResonanceTransmission() float64 {
	a := 1 - c.Absorption
	return a * (1 - c.Reflect) * (1 - c.Reflect) / square(1+a*c.Reflect)
}

func square(x float64) float64 {
	return x * x
}
