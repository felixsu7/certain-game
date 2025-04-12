package core

// Credits: https://github.com/noonat/intersect
// Some fixes are applied

import "math"

const EPSILON = 1e-7

type (
	Rect struct {
		TopLeft     Vector2D
		BottomRight Vector2D
	}
	AABB struct {
		Center Vector2D
		Radius Vector2D
	}
)

type Collider AABB

type HitInfo struct {
	HasHit   bool
	Collider Collider
	Pos      Vector2D
	Delta    Vector2D
	Normal   Vector2D
	Time     float64
}

type SweepInfo struct {
	Hit  HitInfo
	Pos  Vector2D
	Time float64
}

func (b AABB) IntersectVector2D(p Vector2D) HitInfo {
	dx := p.X - b.Center.X

	px := b.Radius.X - AbsFloat(dx)
	if px <= 0 {
		return HitInfo{HasHit: false}
	}

	dy := p.Y - b.Center.Y

	py := b.Radius.Y - AbsFloat(dy)
	if py <= 0 {
		return HitInfo{HasHit: false}
	}

	hit := HitInfo{HasHit: true, Collider: Collider(b)}

	if px < py {
		sx := SignFloat(dx)
		hit.Delta.X = px * sx
		hit.Normal.X = sx
		hit.Pos.X = b.Center.X + (b.Radius.X * sx)
		hit.Pos.Y = p.Y
	} else {
		sy := SignFloat(dy)
		hit.Delta.Y = py * sy
		hit.Normal.Y = sy
		hit.Pos.Y = b.Center.Y + (b.Radius.Y * sy)
		hit.Pos.X = p.X
	}

	return hit
}

func (a AABB) IntersectSegment(b Vector2D, delta Vector2D, paddingX, paddingY float64) HitInfo {
	scaleX, scaleY := 1.0/delta.X, 1.0/delta.Y
	signX, signY := SignFloat(scaleX), SignFloat(scaleY)

	nearTimeX := (a.Center.X - signX*(a.Radius.X+paddingX) - b.X) * scaleX
	nearTimeY := (a.Center.Y - signY*(a.Radius.Y+paddingY) - b.Y) * scaleY

	farTimeX := (a.Center.X + signX*(a.Radius.X+paddingX) - b.X) * scaleX
	farTimeY := (a.Center.Y + signY*(a.Radius.Y+paddingY) - b.Y) * scaleY

	// https://github.com/noonat/intersect/issues/9
	// These fix the issue of getting stuck on the x-axis when touching a tile on the y-axis (and vice versa)
	if math.IsNaN(nearTimeX) {
		nearTimeX = math.Inf(+1)
	}

	if math.IsNaN(nearTimeY) {
		nearTimeY = math.Inf(+1)
	}

	if math.IsNaN(farTimeX) {
		farTimeX = math.Inf(-1)
	}

	if math.IsNaN(farTimeY) {
		farTimeY = math.Inf(-1)
	}

	if nearTimeX > farTimeY || nearTimeY > farTimeX {
		return HitInfo{HasHit: false}
	}

	nearTime, farTime := max(nearTimeX, nearTimeY), min(farTimeX, farTimeY)

	if nearTime >= 1 || farTime <= 0 {
		return HitInfo{HasHit: false}
	}

	hit := HitInfo{HasHit: true, Collider: Collider(a)}
	hit.Time = ClampFloat(nearTime, 0, 1)

	if nearTimeX > nearTimeY {
		hit.Normal.X = -signX
		hit.Normal.Y = 0
	} else {
		hit.Normal.Y = -signY
		hit.Normal.X = 0
	}

	hit.Delta.X = (1.0 - hit.Time) * -delta.X
	hit.Delta.Y = (1.0 - hit.Time) * -delta.Y
	hit.Pos.X = b.X + delta.X*hit.Time
	hit.Pos.Y = b.Y + delta.Y*hit.Time

	return hit
}

func (a AABB) IntersectAABB(b AABB) HitInfo {
	dx := b.Center.X - a.Center.X

	px := (b.Radius.X + a.Radius.X) - AbsFloat(dx)
	if px <= 0 {
		return HitInfo{HasHit: false}
	}

	dy := b.Center.Y - a.Center.Y

	py := (b.Radius.Y + a.Radius.Y) - AbsFloat(dy)
	if py <= 0 {
		return HitInfo{HasHit: false}
	}

	hit := HitInfo{HasHit: true, Collider: Collider(a)}

	if px < py {
		sx := SignFloat(dx)
		hit.Delta.X = px * sx
		hit.Normal.X = sx
		hit.Pos.X = a.Center.X + (a.Radius.X * sx)
		hit.Pos.Y = b.Center.Y
	} else {
		sy := SignFloat(dy)
		hit.Delta.Y = py * sy
		hit.Normal.Y = sy
		hit.Pos.Y = a.Center.Y + (a.Radius.Y * sy)
		hit.Pos.X = b.Center.X
	}

	return hit
}

func (a AABB) SweepAABB(b AABB, delta Vector2D) SweepInfo {
	sweep := SweepInfo{}
	if delta.X == 0 && delta.Y == 0 {
		sweep.Pos.X = b.Center.X
		sweep.Pos.Y = b.Center.Y
		sweep.Hit = a.IntersectAABB(b)

		if sweep.Hit.HasHit {
			sweep.Time = 0
			sweep.Hit.Time = 0
		} else {
			sweep.Time = 1
		}

		return sweep
	}

	sweep.Hit = a.IntersectSegment(b.Center, delta, b.Radius.X, b.Radius.Y)
	if sweep.Hit.HasHit {
		sweep.Time = ClampFloat(sweep.Hit.Time-EPSILON, 0, 1)
		sweep.Pos.X = b.Center.X + delta.X*sweep.Time
		sweep.Pos.Y = b.Center.Y + delta.Y*sweep.Time
		direction, _ := SpecialNormalize(delta)
		sweep.Hit.Pos.X = ClampFloat(
			sweep.Hit.Pos.X+direction.X*b.Radius.X,
			a.Center.X-a.Radius.X, a.Center.X+a.Radius.X,
		)
		sweep.Hit.Pos.Y = ClampFloat(
			sweep.Hit.Pos.Y+direction.Y*b.Radius.Y,
			a.Center.Y-a.Radius.Y, a.Center.Y+a.Radius.Y,
		)
	} else {
		sweep.Pos.X = b.Center.X + delta.X
		sweep.Pos.Y = b.Center.Y + delta.Y
		sweep.Time = 1
	}

	return sweep
}

func (a AABB) SweepInto(staticColliders []AABB, delta Vector2D) SweepInfo {
	nearest := SweepInfo{}
	nearest.Time = 1
	nearest.Pos.X = a.Center.X + delta.X
	nearest.Pos.Y = a.Center.Y + delta.Y

	for _, collider := range staticColliders {
		sweep := collider.SweepAABB(a, delta)
		if sweep.Time < nearest.Time {
			nearest = sweep
		}
	}

	return nearest
}

func SpecialNormalize(v Vector2D) (Vector2D, float64) {
	length := v.X*v.X + v.Y*v.Y
	if length > 0 {
		length = math.Sqrt(length)

		return Vector2D{X: v.X / length, Y: v.Y / length}, length
	} else {
		return Vector2D{X: 1, Y: 1}, length
	}
}
