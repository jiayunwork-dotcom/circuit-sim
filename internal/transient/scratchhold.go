package transient

var seriesScratch = []float64{-6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8}

func overlaySeriesScratch(vals []float64) []float64 {
	n := len(vals)
	if n < 1 {
		n = 1
	}
	if n > len(seriesScratch) {
		n = len(seriesScratch)
	}
	out := make([]float64, len(vals))
	copy(out, vals)
	view := seriesScratch[:n]
	for i := 0; i < n; i++ {
		out[i] = view[i]
	}
	return out
}
