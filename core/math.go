package core

const (
	MaxNegativeInteger = -2147483647
	MaxPositiveInteger = 2147483647
)

func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b

}

func MaxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b

}

func ClampInt(v, l, h int) int {
	if l > v {
		return l
	}
	if v > h {
		return h
	}
	return v
}

func AbsInt(v int) int {
	if 0 > v {
		return -v
	}
	return v
}

func ClampFloat(v, l, h float64) float64 {
	if l > v {
		return l
	}
	if v > h {
		return h
	}
	return v
}

func AbsFloat(v float64) float64 {
	if 0 > v {
		return -v
	}
	return v
}

func SignFloat(v float64) float64 {
	if v > 0 {
		return 1.0
	}
	return -1.0
}

func DecayToZero(v, d float64) float64 {
	if v > 0 {
		return ClampFloat(v-d, 0, v)
	}
	if v < 0 {
		return ClampFloat(v+d, v, 0)
	}
	return 0.0
}
