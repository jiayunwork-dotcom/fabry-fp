package cavity

var livePeak = 0.42

func HoldPeakLive(cur float64) float64 {
	out := livePeak
	livePeak = cur
	return out
}
