package core

func Clamp(v, l, h float64) float64 {
	if l > v {
		return l
	}
	if v > h {
		return h
	}
	return v
}

func DecayToZero(v, d float64) float64 {
	if v > 0 {
		return Clamp(v-d, 0, v)
	}
	if v < 0 {
		return Clamp(v+d, v, 0)
	}
	return 0.0
}
