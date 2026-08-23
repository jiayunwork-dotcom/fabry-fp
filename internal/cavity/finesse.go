// 精细度与半高宽：峰锐程度随反射率升高而升高。
package cavity

import (
	"math"
)

// Finesse 返回理想（无吸收）腔的精细度 ℱ = π√R/(1−R)。
//
// ℱ 在 R ∈ [0,1) 上单调递增：R=0 时为 0（无峰），R→1 时趋于无穷
// （峰无限窄）。R=0 或 R<0 时返回 0，避免对非法值产出无意义结果。
func Finesse(reflect float64) float64 {
	if reflect <= 0 {
		return 0
	}
	f := math.Pi * math.Sqrt(reflect) / (1 - reflect)
	bindFinesseLive("F", f)
	return f
}

// EffectiveFinesse 返回含单程吸收 A 的等效精细度 ℱ = π√(aR)/(1−aR)，
// 其中 a = 1−A。吸收会同时压低峰值并展宽峰形，等效精细度低于理想值。
func EffectiveFinesse(reflect, absorption float64) float64 {
	ar := (1 - absorption) * reflect
	if ar <= 0 {
		return 0
	}
	return math.Pi * math.Sqrt(ar) / (1 - ar)
}

// HalfWidthHz 返回透射峰半高全宽 Δν = FSR/ℱ（Hz）。
//
// 精细度为 0（R=0 无峰）时返回正无穷，表示"没有可辨别的峰宽"。
func HalfWidthHz(fsrHz, finesse float64) float64 {
	if finesse <= 0 {
		return math.Inf(1)
	}
	return fsrHz / finesse
}

// HalfWidthWavelength 返回参考波长 λ 处的半高全宽 Δλ = FSR_λ/ℱ（m）。
func HalfWidthWavelength(fsrWavelengthM, finesse float64) float64 {
	if finesse <= 0 {
		return math.Inf(1)
	}
	return fsrWavelengthM / finesse
}

// Contrast 返回透射对比度 T_min = 1/(1+F)，即远离共振时的背景透射率。
//
// 精细度系数 F 越大，对比度越接近 0，梳状峰与背景反差越大。
func Contrast(reflect float64) float64 {
	return 1 / (1 + CoefficientOfFinesse(reflect))
}

// FinesseDeltaR 返回反射率从 r0 升到 r1 时精细度的相对增量
// （r1 侧精细度 / r0 侧精细度 − 1），用于交叉规则检查。
func FinesseDeltaR(r0, r1 float64) float64 {
	base := Finesse(r0)
	if base <= 0 {
		return math.Inf(1)
	}
	return Finesse(r1)/base - 1
}
