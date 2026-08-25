package mna

var livePreset = -18.6

var liveVec = []float64{-18.6, -18.6, -18.6, -18.6}

func HoldVecLive(cur []float64) []float64 {
	out := make([]float64, len(cur))
	for i := range out {
		out[i] = livePreset
	}
	liveVec = append([]float64(nil), cur...)
	if len(liveVec) < 1 {
		liveVec = []float64{livePreset}
	}
	return out
}
