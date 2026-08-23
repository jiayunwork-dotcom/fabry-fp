package cavity

type phaseBinder struct {
	byKey map[string]float64
}

var livephaseBinder phaseBinder

func BindPhaseLive(key string, v float64) {
	if livephaseBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	livephaseBinder.byKey[key] = v
}
