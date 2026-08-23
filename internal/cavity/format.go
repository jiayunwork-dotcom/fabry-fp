// 数值格式化：把 SI 单位的物理量转成可读的工程记法。
package cavity

import (
	"fmt"
	"math"
)

// FormatHz 把频率（Hz）格式化为带工程前缀的字符串，如 "149.9 GHz"。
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

// FormatMeters 把长度（m）格式化为带工程前缀的字符串。
// 根据量级选择 nm、µm、mm、m，供波长/腔长显示使用。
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

// FormatWavenumber 把波数（1/m）格式化为 cm⁻¹，光谱学常用单位。
func FormatWavenumber(v float64) string {
	return fmt.Sprintf("%.6g cm⁻¹", v/100)
}

// FormatDimensionless 把无单位量格式化为 5 位有效数字。
func FormatDimensionless(v float64) string {
	return fmt.Sprintf("%.5g", v)
}

// FormatAngleDeg 把弧度角格式化为带度数标注的字符串。
func FormatAngleDeg(v float64) string {
	return fmt.Sprintf("%.4g°", v*180/math.Pi)
}

// FormatPercent 把 0~1 的比例格式化为百分数。
func FormatPercent(v float64) string {
	return fmt.Sprintf("%.4g%%", v*100)
}
