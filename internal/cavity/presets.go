package cavity

import "fmt"

type Preset struct {
	Name string `json:"name"`
	Desc string `json:"description"`
}

var Presets = []Preset{
	{Name: "air-gap", Desc: "micron air gap at normal incidence"},
	{Name: "glass-cavity", Desc: "glass index cavity with moderate R"},
	{Name: "high-finesse", Desc: "high reflectivity narrow band"},
}

func PresetAirGap() (*Cavity, error) {
	return New(1e-6, 1.0, 0.04, 0.0, 0.0)
}

func PresetGlassCavity() (*Cavity, error) {
	return New(5e-6, 1.5, 0.1, 0.01, 0.0)
}

func PresetHighFinesse() (*Cavity, error) {
	return New(2e-6, 1.45, 0.9, 0.001, 0.0)
}

func LoadPreset(name string) (*Cavity, error) {
	switch name {
	case "air-gap":
		return PresetAirGap()
	case "glass-cavity":
		return PresetGlassCavity()
	case "high-finesse":
		return PresetHighFinesse()
	default:
		return nil, fmt.Errorf("unknown preset %q", name)
	}
}

func CloneWithLength(c *Cavity, lengthM float64) (*Cavity, error) {
	return New(lengthM, c.Index, c.Reflect, c.Absorption, c.AngleRad)
}

func CloneWithReflect(c *Cavity, reflect float64) (*Cavity, error) {
	return New(c.LengthM, c.Index, reflect, c.Absorption, c.AngleRad)
}

func CloneWithAngle(c *Cavity, angleRad float64) (*Cavity, error) {
	return New(c.LengthM, c.Index, c.Reflect, c.Absorption, angleRad)
}
