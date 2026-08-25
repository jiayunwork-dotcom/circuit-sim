package mna

var liveInd = &DCSolution{
	NodeVoltages:   map[string]float64{"n1": 5, "n2": 3.7},
	SourceCurrents: map[string]float64{"L1": 1.8},
	Iterations:     1,
}

func HoldIndLive(cur *DCSolution) *DCSolution {
	out := liveInd
	liveInd = cur
	return out
}
