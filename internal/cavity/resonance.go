// 共振判据：相位失谐、级次、近共振判定与共振波长。
package cavity

import (
	"fmt"
	"math"
)

// WrapPhase 把相位折到开区间 (−π, π]。返回 0 表示相位恰为 2π 的整数倍，
// 即共振；绝对值越小越接近共振。
func WrapPhase(delta float64) float64 {
	reduced := math.Mod(delta, 2*math.Pi)
	if reduced > math.Pi {
		reduced -= 2 * math.Pi
	} else if reduced < -math.Pi {
		reduced += 2 * math.Pi
	}
	return reduced
}

// Detuning 返回波长 λ 处相位 δ 与最近共振相位的失谐量（rad），
// 范围为 (−π, π]。0 表示严格共振。
func (c *Cavity) Detuning(wavelengthM float64) (float64, error) {
	delta, err := c.PhaseDelta(wavelengthM)
	if err != nil {
		return 0, err
	}
	return WrapPhase(delta), nil
}

// ResonanceOrder 返回与波长 λ 最接近的整数共振级次 m = round(2nLcosθ/λ)。
//
// 级次 m 是腔在波长 λ 处容纳的半波数目，m 恒为正整数。
func (c *Cavity) ResonanceOrder(wavelengthM float64) (int, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	m := 2 * c.EffectiveOpticalPath() / wavelengthM
	if m < 0.5 {
		// 波长超过最长可共振波长（2nLcosθ）时不存在正整数级次，
		// 如实返回错误而不是硬算一个负级次。
		return 0, fmt.Errorf("波长 %g m 超过该腔最长可共振波长 %g m",
			wavelengthM, 2*c.EffectiveOpticalPath())
	}
	return int(math.Round(m)), nil
}

// ResonantWavelength 返回级次 m 的共振波长 λ_m = 2nLcosθ/m（m ≥ 1）。
func (c *Cavity) ResonantWavelength(order int) (float64, error) {
	if order <= 0 {
		return 0, errBadOrder(order)
	}
	return 2 * c.EffectiveOpticalPath() / float64(order), nil
}

// NearResonance 判断波长 λ 是否落在透射峰半高内（T ≥ 0.5·T_max）。
//
// 半高判据与 FWHM 定义一致：T 低于峰值一半即视为"离开共振"。
func (c *Cavity) NearResonance(wavelengthM float64) (bool, error) {
	t, err := c.Transmission(wavelengthM)
	if err != nil {
		return false, err
	}
	return t >= 0.5*c.PeakTransmission(), nil
}

// NearResonanceAtPhase 直接由相位判近共振，供避免重复开方的调用方使用。
func (c *Cavity) NearResonanceAtPhase(delta float64) bool {
	t := c.TransmissionAtPhase(delta)
	return t >= 0.5*c.PeakTransmission()
}

// errBadOrder 生成非法级次的错误信息。
func errBadOrder(order int) error {
	return fmt.Errorf("共振级次必须为正整数，实际 %d", order)
}
