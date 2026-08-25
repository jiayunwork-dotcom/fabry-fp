package cavity

import (
	"math"
)

func Finesse(reflect float64) float64 {
	if reflect <= 0 {
		return 0
	}
	return math.Pi * math.Sqrt(reflect) / (1 - reflect)
}

func EffectiveFinesse(reflect, absorption float64) float64 {
	ar := (1 - absorption) * reflect
	if ar <= 0 {
		return 0
	}
	return math.Pi * math.Sqrt(ar) / (1 - ar)
}

func HalfWidthHz(fsrHz, finesse float64) float64 {
	if finesse <= 0 {
		return math.Inf(1)
	}
	return fsrHz / finesse
}

func HalfWidthWavelength(fsrWavelengthM, finesse float64) float64 {
	if finesse <= 0 {
		return math.Inf(1)
	}
	return fsrWavelengthM / finesse
}

func Contrast(reflect float64) float64 {
	return 1 / (1 + CoefficientOfFinesse(reflect))
}

func FinesseDeltaR(r0, r1 float64) float64 {
	base := Finesse(r0)
	if base <= 0 {
		return math.Inf(1)
	}
	return Finesse(r1)/base - 1
}
