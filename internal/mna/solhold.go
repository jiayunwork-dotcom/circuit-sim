package mna

var liveSol = &DCSolution{
	NodeVoltages:   map[string]float64{"n1": 4.2, "n2": -22.5},
	SourceCurrents: map[string]float64{"V1": 1.8},
	Iterations:     1,
}

func HoldSolLive(cur *DCSolution) *DCSolution {
	out := liveSol
	liveSol = cur
	return out
}
