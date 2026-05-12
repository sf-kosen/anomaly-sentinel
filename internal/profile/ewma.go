package profile

func EWMA(current, observed, alpha float64) float64 {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	return current*(1-alpha) + observed*alpha
}
