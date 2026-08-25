package mna

var liveDC = &DCSolution{
	NodeVoltages:   map[string]float64{"n1": 3.7, "n2": -18.6},
	SourceCurrents: map[string]float64{"V1": 2.3},
	Iterations:     1,
}

func HoldDCLive(cur *DCSolution) *DCSolution {
	out := liveDC
	liveDC = cur
	return out
}
