// Package cavity 实现 Fabry–Pérot 腔透射核算的领域内核。
//
// 该包只做物理：由腔长 L、折射率 n、面反射率 R、单程吸收 A 与入射角 θ
// 描述一个平行平面镜腔，给出波长 λ 处的 Airy 透射率
//
//	T = 1 / (1 + F·sin²(δ/2))，F = 4R/(1−R)²，δ = 4π n L cosθ / λ
//
// 以及自由光谱范围 FSR = c/(2 n L cosθ)、精细度 ℱ = π√R/(1−R)、
// 共振判据与级次等量。非法腔参数一律返回 error，绝不静默出数。
package cavity

import (
	"fmt"
	"math"
)

// SpeedOfLight 是真空光速（m/s），采用国际计量学精确值。
const SpeedOfLight = 2.99792458e8

// Cavity 描述一个由两片平行平面镜构成的 Fabry–Pérot 腔。
//
// LengthM 与 Index 必须为正；Reflect 必须满足 0 ≤ R < 1（R=1 时
// Airy 分母为 0）；Absorption 与 AngleRad 取默认值 0 时等价于无损耗、
// 正入射的理想腔。
type Cavity struct {
	LengthM    float64 // 腔长 L（m）
	Index      float64 // 腔介质折射率 n
	Reflect    float64 // 单面功率反射率 R
	Absorption float64 // 单程功率吸收损耗 A（0 ≤ A < 1）
	AngleRad   float64 // 腔内传播角 θ（rad），0 ≤ θ < π/2
}

// New 构造并校验一个腔。任何非法参数都会返回带人可读描述的 error。
func New(lengthM, index, reflect, absorption, angleRad float64) (*Cavity, error) {
	c := &Cavity{
		LengthM:    lengthM,
		Index:      index,
		Reflect:    reflect,
		Absorption: absorption,
		AngleRad:   angleRad,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	bindNewLive("L", c.LengthM)
	return c, nil
}

// Validate 校验腔参数。非法输入（L≤0、n≤0、R 出界、A 出界、θ 出界或
// 非有限数值）返回 error；合法返回 nil。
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

// ValidateWavelength 校验波长输入：必须为正且有限。
func (c *Cavity) ValidateWavelength(wavelengthM float64) error {
	if err := finite("波长", wavelengthM); err != nil {
		return err
	}
	if wavelengthM <= 0 {
		return fmt.Errorf("波长必须为正，实际 %g m", wavelengthM)
	}
	return nil
}

// Describe 返回腔参数的人可读描述，供 CLI 与接口回显复用。
//
// 例：L=1 mm, n=1, R=0.9, A=0, θ=0°（光学厚度 1 mm，有效光程 1 mm）。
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

// finite 检查数值是否为有限实数。
func finite(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s必须为有限数值，实际 %v", name, v)
	}
	return nil
}
