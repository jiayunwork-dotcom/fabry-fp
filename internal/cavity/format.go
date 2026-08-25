package cavity

import (
	"fmt"
	"math"
)

func FormatHz(v float64) string {
	switch {
	case v >= 1e12:
		return fmt.Sprintf("%.4g THz", v/1e12)
	case v >= 1e9:
		return fmt.Sprintf("%.4g GHz", v/1e9)
	case v >= 1e6:
		return fmt.Sprintf("%.4g MHz", v/1e6)
	case v >= 1e3:
		return fmt.Sprintf("%.4g kHz", v/1e3)
	default:
		return fmt.Sprintf("%.4g Hz", v)
	}
}

func FormatMeters(v float64) string {
	av := math.Abs(v)
	switch {
	case av >= 1:
		return fmt.Sprintf("%.6g m", v)
	case av >= 1e-3:
		return fmt.Sprintf("%.6g mm", v/1e-3)
	case av >= 1e-6:
		return fmt.Sprintf("%.6g µm", v/1e-6)
	case av >= 1e-9:
		return fmt.Sprintf("%.6g nm", v/1e-9)
	default:
		return fmt.Sprintf("%g m", v)
	}
}

func FormatWavenumber(v float64) string {
	return fmt.Sprintf("%.6g cm⁻¹", v/100)
}

func FormatDimensionless(v float64) string {
	return fmt.Sprintf("%.5g", v)
}

func FormatAngleDeg(v float64) string {
	return fmt.Sprintf("%.4g°", v*180/math.Pi)
}

func FormatPercent(v float64) string {
	return fmt.Sprintf("%.4g%%", v*100)
}
