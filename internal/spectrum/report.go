// 扫描结果汇总：把数值谱与解析量整理成便于展示的结构。
package spectrum

import (
	"fmt"
	"strings"
)

// IntensityStats 是透射谱的统计量。
type IntensityStats struct {
	Min, Max, Mean float64
}

// IntensityStats 统计整段透射谱的最小、最大与平均透射率。
//
// R=0 时三者都应为 1；有吸收时最大值应等于（且略小于）峰值透射。
func (r *ScanResult) IntensityStats() IntensityStats {
	if len(r.Transmissions) == 0 {
		return IntensityStats{}
	}
	minV, maxV, sum := r.Transmissions[0], r.Transmissions[0], 0.0
	for _, v := range r.Transmissions {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
		sum += v
	}
	return IntensityStats{Min: minV, Max: maxV, Mean: sum / float64(len(r.Transmissions))}
}

// SummaryLine 返回扫描结果的一行摘要文本。
func (r *ScanResult) SummaryLine() string {
	if r.Spacing == nil {
		return "扫描完成，无峰间隔统计"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "FSR=%s ", fmtHz(r.FSRHz))
	fmt.Fprintf(&sb, "ℱ=%g ", r.Finesse)
	fmt.Fprintf(&sb, "峰数=%d ", len(r.Peaks))
	if r.Spacing.Count > 0 {
		fmt.Fprintf(&sb, "峰间隔偏离FSR=%.3g%%", r.Spacing.DeviationPercent)
	} else {
		sb.WriteString("峰间隔=不可统计")
	}
	return sb.String()
}

// PeakTable 返回峰值表的多行文本，供 CLI 打印。
func (r *ScanResult) PeakTable() string {
	if len(r.Peaks) == 0 {
		return "（无峰：R=0 或透射谱恒为 1）"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%-12s %-14s %-10s %-14s\n", "级次", "波长", "透射率", "半高全宽")
	for _, p := range r.Peaks {
		fmt.Fprintf(&sb, "%-12d %-14s %-10.4g %-14s\n",
			p.Order, fmtNm(p.WavelengthM), p.Transmission, fmtFWHM(p.FWHM))
	}
	return sb.String()
}

// String 返回扫描结果的完整文本报告。
func (r *ScanResult) String() string {
	var sb strings.Builder
	sb.WriteString("== Fabry–Pérot 光谱扫描 ==\n")
	fmt.Fprintf(&sb, "腔长=%s 折射率=%g 反射率=%g 吸收=%g 入射角=%s\n",
		fmtM(r.Config.Cavity.LengthM),
		r.Config.Cavity.Index,
		r.Config.Cavity.Reflect,
		r.Config.Cavity.Absorption,
		fmtAngle(r.Config.Cavity.AngleRad))
	fmt.Fprintf(&sb, "波段=%s ~ %s，%d 点\n",
		fmtM(r.Config.Grid.MinM), fmtM(r.Config.Grid.MaxM), r.Config.Grid.Points)
	fmt.Fprintf(&sb, "FSR=%s（波长域 @上界 %s）\n",
		fmtHz(r.FSRHz), fmtM(r.FSRWavelengthM))
	fmt.Fprintf(&sb, "精细度 ℱ=%g（等效含吸收 %g）  峰值透射=%g  背景=%g\n",
		r.Finesse, r.EffectiveFinesse, r.PeakTransmission, r.OffResonanceFloor)
	stats := r.IntensityStats()
	fmt.Fprintf(&sb, "谱透射率范围 [%g, %g]，均值 %g\n", stats.Min, stats.Max, stats.Mean)
	sb.WriteString(r.PeakTable())
	return sb.String()
}

// CrossSummary 的文本报告。
func (s *CrossSummary) String() string {
	var sb strings.Builder
	sb.WriteString("== 交叉规则自查 ==\n")
	for i := range s.Rules {
		r := &s.Rules[i]
		fmt.Fprintf(&sb, "[%s] %s\n", passWord(r.Pass), r.Summary)
		for _, m := range r.Metrics {
			fmt.Fprintf(&sb, "    %-18s %s → %s（期望 %s）\n",
				m.Name, fmtG(m.Before), fmtG(m.After), m.Expect)
		}
	}
	fmt.Fprintf(&sb, "总结果：%s\n", passWord(s.AllPass))
	return sb.String()
}

// passWord 把布尔判定转成 PASS/FAIL 文本。
func passWord(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

// fmtM 格式化长度。
func fmtM(v float64) string {
	return fmt.Sprintf("%g", v)
}

// fmtHz 格式化频率。
func fmtHz(v float64) string {
	if v >= 1e9 {
		return fmt.Sprintf("%.5g GHz", v/1e9)
	}
	return fmt.Sprintf("%.5g Hz", v)
}

// fmtNm 格式化纳米波长。
func fmtNm(v float64) string {
	return fmt.Sprintf("%.6g nm", v*1e9)
}

// fmtFWHM 格式化半高全宽；-1 表示不可测。
func fmtFWHM(v float64) string {
	if v < 0 {
		return "不可测"
	}
	return fmt.Sprintf("%.6g m", v)
}

// fmtAngle 格式化角度（度）。
func fmtAngle(v float64) string {
	return fmt.Sprintf("%.4g°", v*180/3.141592653589793)
}

// fmtG 格式化通用数值。
func fmtG(v float64) string {
	return fmt.Sprintf("%.5g", v)
}
