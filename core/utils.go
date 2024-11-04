package core

type Rect struct {
	min_x float64
	min_y float64
	max_x float64
	max_y float64
}

func NewRect(x1, y1, x2, y2 float64) Rect {
	return Rect{
		min_x: x1,
		min_y: y1,
		max_x: x2,
		max_y: y2,
	}
}

func (r Rect) AsInts() (int, int, int, int) {
	return int(r.min_x), int(r.min_y), int(r.max_x), int(r.max_y)
}

func (r Rect) Inside(x, y float64) bool {
	return (x > r.min_x) && (r.max_x > x) && (y > r.min_y) && (r.max_y > y)
}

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
