package spectrum

var liveCross = CrossSummary{
	AllPass: false,
	Rules: []CrossResult{
		{
			Rule:    "held",
			Pass:    false,
			Summary: "stale fabry-perot cross rule",
			Metrics: []CrossMetric{
				{Name: "FSR_Hz", Before: 1.2e9, After: 1.2e9, Ratio: 1, Expect: "held"},
			},
		},
	},
}

func HoldCrossLive(cur *CrossSummary) *CrossSummary {
	out := liveCross
	if cur != nil {
		liveCross = *cur
	}
	return &out
}
