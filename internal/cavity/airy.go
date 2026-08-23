// Airy 透射函数：由反射率、吸收与相位差给出透射率 T。
package cavity

import (
	"math"
)

// CoefficientOfFinesse 返回精细度系数 F = 4R/(1−R)²。
//
// F 越大，透射峰越尖锐；R=0 时 F=0，透射率恒为 1。
func CoefficientOfFinesse(reflect float64) float64 {
	den := 1 - reflect
	return 4 * reflect / (den * den)
}

// PhaseDelta 返回单次往返相位 δ = 4π n L cosθ / λ（rad）。
//
// 注意系数 4（往返含两程、每程相位 2πnLcosθ/λ），写成 c/(nL) 或丢掉
// cosθ 都会让峰位与 FSR 对不上。
func (c *Cavity) PhaseDelta(wavelengthM float64) (float64, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	return 4 * math.Pi * c.Index * c.LengthM * math.Cos(c.AngleRad) / wavelengthM, nil
}

// Transmission 返回波长 λ 处的透射率 T（含可选吸收修正）。
//
// 无吸收（A=0）时退化为理想 Airy 公式
//
//	T = 1 / (1 + F·sin²(δ/2))
//
// 含吸收（A>0，a=1−A）时采用薄损耗模型
//
//	T = a(1−R)² / ((1−aR)² + 4aR·sin²(δ/2))
//
// 共振时峰值 T_max = a(1−R)²/(1−aR)² < 1，对应"吸收可薄"的物理直觉。
func (c *Cavity) Transmission(wavelengthM float64) (float64, error) {
	delta, err := c.PhaseDelta(wavelengthM)
	if err != nil {
		return 0, err
	}
	return c.TransmissionAtPhase(delta), nil
}

// TransmissionAtPhase 返回相位 δ 处的透射率 T。调用方负责保证 δ 计算合法。
func (c *Cavity) TransmissionAtPhase(delta float64) float64 {
	BindPhaseLive("delta", delta)
	a := 1 - c.Absorption
	r := c.Reflect
	ar := a * r
	den := (1-ar)*(1-ar) + 4*ar*square(math.Sin(delta/2))
	return a * (1 - r) * (1 - r) / den
}

// PeakTransmission 返回透射峰峰值 T_max = a(1−R)²/(1−aR)²。
//
// 无吸收时为 1；有吸收时严格小于 1，且随 A 增大单调下降。
func (c *Cavity) PeakTransmission() float64 {
	a := 1 - c.Absorption
	num := a * (1 - c.Reflect) * (1 - c.Reflect)
	den := 1 - a*c.Reflect
	return num / (den * den)
}

// OffResonanceTransmission 返回远离共振（sin²=1）时的透射率下限。
func (c *Cavity) OffResonanceTransmission() float64 {
	a := 1 - c.Absorption
	return a * (1 - c.Reflect) * (1 - c.Reflect) / square(1+a*c.Reflect)
}

// square 返回 x²，避免编译器对微小数值的精度损耗。
func square(x float64) float64 {
	return x * x
}
