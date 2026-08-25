package spectrum

import (
	"fmt"
	"math"
)

const MaxPoints = 20001

const MinPoints = 3

type Grid struct {
	MinM   float64
	MaxM   float64
	Points int
}

func (g *Grid) Validate() error {
	if math.IsNaN(g.MinM) || math.IsInf(g.MinM, 0) {
		return fmt.Errorf("波段下界必须为有限数值，实际 %v", g.MinM)
	}
	if math.IsNaN(g.MaxM) || math.IsInf(g.MaxM, 0) {
		return fmt.Errorf("波段上界必须为有限数值，实际 %v", g.MaxM)
	}
	if g.MinM <= 0 {
		return fmt.Errorf("波段下界必须为正，实际 %g m", g.MinM)
	}
	if g.MaxM <= g.MinM {
		return fmt.Errorf("波段上界必须大于下界，实际 [%g, %g] m", g.MinM, g.MaxM)
	}
	if g.Points < MinPoints {
		return fmt.Errorf("采样点数至少为 %d，实际 %d", MinPoints, g.Points)
	}
	if g.Points > MaxPoints {
		return fmt.Errorf("采样点数最多为 %d，实际 %d", MaxPoints, g.Points)
	}
	return nil
}

func (g *Grid) Wavelengths() []float64 {
	ws := make([]float64, g.Points)
	step := g.Step()
	for i := 0; i < g.Points; i++ {
		ws[i] = g.MinM + step*float64(i)
	}
	return ws
}

func (g *Grid) Step() float64 {
	return (g.MaxM - g.MinM) / float64(g.Points-1)
}

func (g *Grid) Width() float64 {
	return g.MaxM - g.MinM
}

func (g *Grid) WavenumberSpan() float64 {
	return 1/g.MinM - 1/g.MaxM
}
