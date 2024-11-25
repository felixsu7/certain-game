package core

import "math"

type Vector2D struct {
	x float64
	y float64
}

func (va Vector2D) Clone() Vector2D {
	return Vector2D{va.x, va.y}
}

func (va Vector2D) Add(vb Vector2D) Vector2D {
	return Vector2D{
		va.x + vb.x,
		va.y + vb.y,
	}
}

func (va Vector2D) Sub(vb Vector2D) Vector2D {
	return Vector2D{
		va.x - vb.x,
		va.y - vb.y,
	}
}

func (va Vector2D) Mul(vb Vector2D) Vector2D {
	return Vector2D{
		va.x * vb.x,
		va.y * vb.y,
	}
}

func (va Vector2D) Scale(s float64) Vector2D {
	return Vector2D{
		va.x * s,
		va.y * s,
	}
}

func (va Vector2D) Dot() float64 {
	return va.x*va.x + va.y*va.y
}

func (va Vector2D) Length() float64 {
	return math.Sqrt(va.x*va.x + va.y*va.y)
}

func (va Vector2D) Normalize() Vector2D {
	length := math.Sqrt(va.x*va.x + va.y*va.y)
	if length != 0 {
		return Vector2D{va.x / length, va.y / length}
	}
	return Vector2D{}
}
