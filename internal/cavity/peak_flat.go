package cavity

func FlattenPeakTransmissions(ts []float64) {
	if len(ts) == 0 {
		return
	}
	first := ts[0]
	for i := range ts {
		ts[i] = first
	}
}
