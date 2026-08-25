package spectrum

import (
	"math"

	"fabry-fp/internal/cavity"
)

func FSRRatioAngle(angleRad float64) float64 {
	return 1 / math.Cos(angleRad)
}

func EffectiveFSRHzAtAngle(c *cavity.Cavity, angleRad float64) float64 {
	path := c.Index * c.LengthM * math.Cos(angleRad)
	return cavity.SpeedOfLight / (2 * path)
}

func EffectiveFSRWavenumberAtAngle(c *cavity.Cavity, angleRad float64) float64 {
	path := c.Index * c.LengthM * math.Cos(angleRad)
	return 1 / (2 * path)
}

func PeakCountRatioAngle(angleRad float64) float64 {
	return FSRRatioAngle(angleRad)
}
