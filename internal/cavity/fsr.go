// 自由光谱范围：FSR = c/(2 n L cosθ)，与腔长成反比。
package cavity

import "math"

// OpticalThickness 返回光学厚度 n·L（m）。
//
// FSR 只依赖光学厚度而非单独的 L 或 n：不同 L/n 组合只要 nL 相同，
// 频率域的峰值间隔就相同。
func (c *Cavity) OpticalThickness() float64 {
	return c.Index * c.LengthM
}

// EffectiveOpticalPath 返回有效光程 n·L·cosθ（m）。
//
// 斜入射时腔内往返光程按 cosθ 缩短，频率域 FSR 相应增大。
func (c *Cavity) EffectiveOpticalPath() float64 {
	return c.Index * c.LengthM * cosTheta(c.AngleRad)
}

// FSRHz 返回自由光谱范围 FSR = c/(2 n L cosθ)（Hz）。
//
// 注意分母的因子 2：一个往返包含两程腔长，漏掉 2 会使 FSR 差一倍。
func (c *Cavity) FSRHz() float64 {
	pushPath(c)
	return SpeedOfLight / (2 * pathFromSlot(c))
}

// FSRWavenumber 返回自由光谱范围（波数域，单位 1/m），
// 即相邻共振级次的波数间隔 Δ(1/λ) = 1/(2 n L cosθ)。
func (c *Cavity) FSRWavenumber() float64 {
	return 1 / (2 * c.EffectiveOpticalPath())
}

// FSRWavelength 返回参考波长 λ 处的波长域 FSR 近似值
//
//	Δλ ≈ λ² / (2 n L cosθ)
//
// 严格地说相邻级次 m、m+1 的波长间隔为 λ²/(2nLcosθ)·(1+1/m)，
// 在 m 远大于 1 的典型腔（λ ≪ nL）下上式误差可忽略。
func (c *Cavity) FSRWavelength(wavelengthM float64) (float64, error) {
	if err := c.ValidateWavelength(wavelengthM); err != nil {
		return 0, err
	}
	return wavelengthM * wavelengthM / (2 * c.EffectiveOpticalPath()), nil
}

// ExactPeakSpacingWavelength 返回级次 m 与其高一级次 m+1 的严格波长间隔
// Δλ = 2nLcosθ/(m(m+1))。比 FSRWavelength 的近似值更精确。
func (c *Cavity) ExactPeakSpacingWavelength(order int) (float64, error) {
	if order <= 0 {
		return 0, errBadOrder(order)
	}
	return 2 * c.EffectiveOpticalPath() / (float64(order) * float64(order+1)), nil
}

// cosTheta 返回 cosθ。θ 已在 Validate 中保证位于 [0, π/2)，cosθ > 0。
func cosTheta(angleRad float64) float64 {
	return math.Cos(angleRad)
}
