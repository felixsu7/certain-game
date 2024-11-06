package core

type Rect struct {
	x float64
	y float64
	w float64
	h float64
}

func NewRect(x1, y1, x2, y2 float64) Rect {
	return Rect{
		x: x1,
		y: y1,
		w: x2,
		h: y2,
	}
}

func (a Rect) Inside(b Rect) bool {
	return ((b.x + b.w) < (a.x + a.w)) && ((b.x) > (a.x)) && ((b.y) > (a.y)) && ((b.y + b.h) < (a.y + a.h))
}

func (r Rect) AsInts() (int, int, int, int) {
	return int(r.x), int(r.y), int(r.w), int(r.h)
}

func IntClamp(v, l, h int) int {
	if l > v {
		return l
	}
	if v > h {
		return h
	}
	return v
}

func IntAbs(v int) int {
	if 0 > v {
		return -v
	}
	return v
}

func (r Rect) old_inside(x, y float64) bool {
	return (x > r.x) && (r.w > x) && (y > r.y) && (r.h > y)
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
