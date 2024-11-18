package core

import "math"

const (
	MaxNegativeInteger = -2147483647
	MaxPositiveInteger = 2147483647
)

// GENERAL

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

func DecayToZero(v, d float64) float64 {
	if v > 0 {
		return ClampFloat(v-d, 0, v)
	}
	if v < 0 {
		return ClampFloat(v+d, v, 0)
	}
	return 0.0
}

// BIT FUNCTIONS

func SetBit(n uint64, pos uint) uint64 {
	return n | (1 << pos)
}

func ClearBit(n uint64, pos uint) uint64 {
	return n & (^(1 << pos))
}

func HasBit(n uint64, pos uint) bool {
	return (n & (1 << pos)) > 0
}

// VECTOR FUNCTIONS

func VectorDot(x, y float64) float64 {
	return x*x + y*y
}

func VectorLength(x, y float64) float64 {
	return math.Sqrt(x*x + y*y)
}

func VectorNormalize(x, y float64) (nx, ny float64) {
	length := math.Sqrt(x*x + y*y)
	if length != 0 {
		return x / length, y / length
	}
	return 0, 0
}

// MATRIX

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
