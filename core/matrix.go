package core

type Matrix2D struct {
	x0 float64
	x1 float64
	y0 float64
	y1 float64
}

func NewMatrix2D(x0, x1, y0, y1 float64) Matrix2D {
	return Matrix2D{
		x0: x0,
		x1: x1,
		y0: y0,
		y1: y1,
	}
}

func NewMatrix2DFromInts(x0, x1, y0, y1 int) Matrix2D {
	return Matrix2D{
		x0: float64(x0),
		x1: float64(x1),
		y0: float64(y0),
		y1: float64(y1),
	}
}

func (m Matrix2D) AsInts() (x0, x1, y0, y1 int) {
	return int(m.x0), int(m.x1), int(m.y0), int(m.y1)
}

func (m Matrix2D) AsFloats() (x0, x1, y0, y1 float64) {
	return m.x0, m.x1, m.y0, m.y1
}
