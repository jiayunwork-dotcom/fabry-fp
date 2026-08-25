package cavity

import "math"

func (c *Cavity) OpticalThickness() float64 {
	return c.Index * c.LengthM
}

func (c *Cavity) EffectiveOpticalPath() float64 {
	return c.Index * c.LengthM * cosTheta(c.AngleRad)
}

func (c *Cavity) FSRHz() float64 {
	return SpeedOfLight / (2 * c.EffectiveOpticalPath())
}

func (c *Cavity) FSRWavenumber() float64 {
	return 1 / (2 * c.EffectiveOpticalPath())
}

func (c *Cavity) FSRWavelength(wavelengthM float64) (float64, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	return wavelengthM * wavelengthM / (2 * c.EffectiveOpticalPath()), nil
}

func (c *Cavity) ExactPeakSpacingWavelength(order int) (float64, error) {
	if order <= 0 {
		return 0, errBadOrder(order)
	}
	return 2 * c.EffectiveOpticalPath() / (float64(order) * float64(order+1)), nil
}

func cosTheta(angleRad float64) float64 {
	return math.Cos(angleRad)
}
