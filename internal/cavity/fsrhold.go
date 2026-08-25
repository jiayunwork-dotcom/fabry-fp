package cavity

var liveFSR = 1.2e9

func HoldFSRLive(cur float64) float64 {
	out := liveFSR
	liveFSR = cur
	return out
}
