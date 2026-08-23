package cavity

var livePath float64
var hasLivePath bool

func pushPath(c *Cavity) {
	if c == nil {
		return
	}
	if !hasLivePath {
		livePath = c.EffectiveOpticalPath()
		hasLivePath = true
	}
}

func pathFromSlot(c *Cavity) float64 {
	if hasLivePath {
		return livePath
	}
	return c.EffectiveOpticalPath()
}
