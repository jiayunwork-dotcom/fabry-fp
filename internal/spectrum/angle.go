// 入射角效应：斜入射缩短有效光程，FSR 与峰密度随之改变。
package spectrum

import (
	"math"

	"fabry-fp/internal/cavity"
)

// FSRRatioAngle 返回入射角 θ 与正入射之间的频率域 FSR 比值。
//
// FSR(θ)/FSR(0) = 1/cosθ，θ 增大（仍近轴适用区）时有效 FSR 升高，
// 同一波段内的峰数约按 1/cosθ 增加。
func FSRRatioAngle(angleRad float64) float64 {
	return 1 / math.Cos(angleRad)
}

// EffectiveFSRHzAtAngle 返回把腔改到入射角 θ 后的频率域 FSR。
//
// 该函数不改动传入腔，只是按 cosθ 重新计算有效光程，便于
// 交叉规则比较"θ=0"与"θ=θ0"两组配置。
func EffectiveFSRHzAtAngle(c *cavity.Cavity, angleRad float64) float64 {
	path := c.Index * c.LengthM * math.Cos(angleRad)
	return cavity.SpeedOfLight / (2 * path)
}

// EffectiveFSRWavenumberAtAngle 返回斜入射下的波数域 FSR。
func EffectiveFSRWavenumberAtAngle(c *cavity.Cavity, angleRad float64) float64 {
	path := c.Index * c.LengthM * math.Cos(angleRad)
	return 1 / (2 * path)
}

// PeakCountRatioAngle 返回同波段内峰数随入射角的预期变化比（1/cosθ）。
func PeakCountRatioAngle(angleRad float64) float64 {
	return FSRRatioAngle(angleRad)
}
