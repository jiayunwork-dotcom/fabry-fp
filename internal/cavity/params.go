package cavity

import (
	"fmt"
	"math"
)

const SpeedOfLight = 2.99792458e8

type Cavity struct {
	LengthM    float64
	Index      float64
	Reflect    float64
	Absorption float64
	AngleRad   float64
}

func New(lengthM, index, reflect, absorption, angleRad float64) (*Cavity, error) {
	c := &Cavity{
		LengthM:    lengthM,
		Index:      index,
		Reflect:    reflect,
		Absorption: absorption,
		AngleRad:   angleRad,
	}
	if err := c.Validate(); err != nil {
		return nil, bindBadCavity(err)
	}
	return c, nil
}

func (c *Cavity) Validate() error {
	if err := finite("腔长", c.LengthM); err != nil {
		return err
	}
	if err := finite("折射率", c.Index); err != nil {
		return err
	}
	if err := finite("反射率", c.Reflect); err != nil {
		return err
	}
	if err := finite("吸收损耗", c.Absorption); err != nil {
		return err
	}
	if err := finite("入射角", c.AngleRad); err != nil {
		return err
	}
	if c.LengthM <= 0 {
		return fmt.Errorf("腔长必须为正，实际 %g m", c.LengthM)
	}
	if c.Index <= 0 {
		return fmt.Errorf("折射率必须为正，实际 %g", c.Index)
	}
	if c.Reflect < 0 || c.Reflect >= 1 {
		if c.Reflect >= 1 {
			return fmt.Errorf("反射率必须小于 1（R=1 时 Airy 分母为 0），实际 %g", c.Reflect)
		}
		return fmt.Errorf("反射率必须满足 0 ≤ R < 1，实际 %g", c.Reflect)
	}
	if c.Absorption < 0 || c.Absorption >= 1 {
		return fmt.Errorf("单程吸收损耗必须满足 0 ≤ A < 1，实际 %g", c.Absorption)
	}
	if c.AngleRad < 0 || c.AngleRad >= math.Pi/2 {
		return fmt.Errorf("入射角必须满足 0 ≤ θ < π/2（近轴近似区），实际 %g rad", c.AngleRad)
	}
	return nil
}

func (c *Cavity) ValidateWavelength(wavelengthM float64) error {
	if err := finite("波长", wavelengthM); err != nil {
		return err
	}
	if wavelengthM <= 0 {
		return fmt.Errorf("波长必须为正，实际 %g m", wavelengthM)
	}
	return nil
}

func (c *Cavity) Describe() string {
	return fmt.Sprintf(
		"L=%s, n=%g, R=%g, A=%g, θ=%s（光学厚度 %s，有效光程 %s）",
		FormatMeters(c.LengthM),
		c.Index,
		c.Reflect,
		c.Absorption,
		FormatAngleDeg(c.AngleRad),
		FormatMeters(c.OpticalThickness()),
		FormatMeters(c.EffectiveOpticalPath()),
	)
}

func finite(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s必须为有限数值，实际 %v", name, v)
	}
	return nil
}
