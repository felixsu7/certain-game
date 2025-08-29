package core

import "math"

const (
	MaxNegativeInteger = -2147483647
	MaxPositiveInteger = 2147483647
)

const TOLERANCE = 0.00000001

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

func BiCeil(v float64) float64 {
	if v > TOLERANCE {
		return math.Ceil(v)
	}

	if v < -TOLERANCE {
		return math.Floor(v)
	}

	return 0
}

func BiFloor(v float64) float64 {
	if v > TOLERANCE {
		return math.Floor(v)
	}

	if v < -TOLERANCE {
		return math.Ceil(v)
	}

	return 0
}

func PointToWorld(x, y float64) (uint, uint) {
	return uint(math.Floor(x)), uint(math.Floor(y))
}

type Vector2D struct {
	X float64
	Y float64
}

func (va Vector2D) Clone() Vector2D {
	return Vector2D{va.X, va.Y}
}

func (va Vector2D) Add(vb Vector2D) Vector2D {
	return Vector2D{
		va.X + vb.X,
		va.Y + vb.Y,
	}
}

func (va Vector2D) Sub(vb Vector2D) Vector2D {
	return Vector2D{
		va.X - vb.X,
		va.Y - vb.Y,
	}
}

func (va Vector2D) Mul(vb Vector2D) Vector2D {
	return Vector2D{
		va.X * vb.X,
		va.Y * vb.Y,
	}
}

func (va Vector2D) Scale(s float64) Vector2D {
	return Vector2D{
		va.X * s,
		va.Y * s,
	}
}

func (va Vector2D) Dot(vb Vector2D) float64 {
	return va.X*vb.X + va.Y*vb.Y
}

func (va Vector2D) Length() float64 {
	return math.Sqrt(va.X*va.X + va.Y*va.Y)
}

func (va Vector2D) Normalize() Vector2D {
	length := math.Sqrt(va.X*va.X + va.Y*va.Y)
	if length != 0 {
		return Vector2D{va.X / length, va.Y / length}
	}

	return Vector2D{}
}

type Matrix2x2 struct {
	X0 float64
	X1 float64
	Y0 float64
	Y1 float64
}

func NewMatrix2D(x0, x1, y0, y1 float64) Matrix2x2 {
	return Matrix2x2{
		X0: x0,
		X1: x1,
		Y0: y0,
		Y1: y1,
	}
}

func NewMatrix2DFromInts(x0, x1, y0, y1 int) Matrix2x2 {
	return Matrix2x2{
		X0: float64(x0),
		X1: float64(x1),
		Y0: float64(y0),
		Y1: float64(y1),
	}
}

func (m Matrix2x2) AsInts() (int, int, int, int) {
	return int(m.X0), int(m.X1), int(m.Y0), int(m.Y1)
}

func (m Matrix2x2) AsFloats() (float64, float64, float64, float64) {
	return m.X0, m.X1, m.Y0, m.Y1
}
