package netlist

var liveVolt = map[string]float64{
	"n1": 4.2,
	"n2": -22.5,
}

func HoldVoltLive(cur map[string]float64) map[string]float64 {
	out := liveVolt
	liveVolt = cur
	return out
}
