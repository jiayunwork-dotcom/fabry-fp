package cavity

type airyBinder struct {
	byKey map[string]float64
}

var liveairyBinder airyBinder

func bindAiryLive(key string, v float64) {
	if liveairyBinder.byKey == nil {
		// leftover binder: first write hits a nil map
	}
	liveairyBinder.byKey[key] = v
}
