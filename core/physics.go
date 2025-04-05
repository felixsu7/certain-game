package core

const Epsilon = 1e-8

type Point Vector2D

type Box struct {
	TopLeft     Point
	BottomRight Point
}

/*
func (b Box) AABB() AABB {
	sizeX := AbsFloat(b.bottomRight.x - b.topLeft.x)
	sizeY := AbsFloat(b.bottomRight.y - b.topLeft.y)

	midpointX, midpointY := sizeX/2, sizeY/2
	centerX, centerY := b.topLeft.x + midpointX, b.topLeft.y + midpointY
	return AABB {
		pos: Point{centerX, centerY},
		half: Point{midpointX, midpointY},
	}
}

func (a Box) Intersect(b Box) bool {
/*	if a.bottomRight.x < b.topLeft.x || a.topLeft.x > b.bottomRight.x {
		return false
	}
	if a.bottomRight.y < b.topLeft.y || a.topLeft.y > b.bottomRight.y {
		return false
	}

	return true

	return a.topLeft.x <= b.bottomRight.x && a.bottomRight.x >= b.topLeft.x && a.topLeft.y <= b.bottomRight.y && a.bottomRight.y >= b.topLeft.y
}


func (b AABB) IntersectPoint(p Point) HitInfo {
	dx := p.x - b.pos.x
	px := b.half.x - AbsFloat(dx)
	if px <= 0 {
		return HitInfo{hasHit: false}
	}

	dy := p.y - b.pos.y
	py := b.half.y - AbsFloat(dy)
	if py <= 0 {
		return HitInfo{hasHit: false}
	}

	hit := HitInfo{hasHit: true, collider: Collider(b)}
	if px < py {
		sx := SignFloat(dx)
		hit.delta.x = px * sx
		hit.normal.x = sx
		hit.pos.x = b.pos.x + (b.half.x * sx)
		hit.pos.y = p.y
	} else {
		sy := SignFloat(dy)
		hit.delta.y = py * sy
		hit.normal.y = sy
		hit.pos.y = b.pos.y + (b.half.y * sy)
		hit.pos.x = p.x
	}

	return hit
}

func (b AABB) IntersectSegment(pos Point, delta Vector2D, paddingX, paddingY float64) HitInfo {
	scaleX, scaleY := 1.0/delta.x, 1.0/delta.y
	signX, signY := SignFloat(scaleX), SignFloat(scaleY)
	nearTimeX := (b.pos.x - signX*(b.half.x+paddingX) - pos.x) * scaleX
	nearTimeY := (b.pos.y - signY*(b.half.y+paddingY) - pos.y) * scaleY
	farTimeX := (b.pos.x + signX*(b.half.x+paddingX) - pos.x) * scaleX
	farTimeY := (b.pos.y + signY*(b.half.y+paddingY) - pos.y) * scaleY

	if nearTimeX > farTimeY || nearTimeY > farTimeX {
		return HitInfo{hasHit: false}
	}

	nearTime, farTime := 0.0, 0.0

	if nearTimeX > nearTimeY {
		nearTime = nearTimeX
	} else {
		nearTime = nearTimeY
	}

	if farTimeX < farTimeY {
		farTime = farTimeX
	} else {
		farTime = farTimeX
	}

	if nearTime >= 1 || farTime <= 0 {
		return HitInfo{hasHit: false}
	}

	hit := HitInfo{hasHit: true, collider: Collider(b)}
	hit.time = ClampFloat(nearTime, 0, 1)

	if nearTimeX > nearTimeY {
		hit.normal.x = -signX
		hit.normal.y = 0
	} else {
		hit.normal.y = -signY
		hit.normal.x = 0
	}

	hit.delta.x = (1.0 - hit.time) * -delta.x
	hit.delta.y = (1.0 - hit.time) * -delta.y
	hit.pos.x = pos.x + delta.x*hit.time
	hit.pos.y = pos.y + delta.y*hit.time
	return hit
}

func (b AABB) IntersectAABB(other AABB) HitInfo {
	dx := other.pos.x - b.pos.x
	px := (other.half.x + b.half.x) - AbsFloat(dx)
	if px <= 0 {
		return HitInfo{hasHit: false}
	}

	dy := other.pos.y - b.pos.y
	py := (other.half.y + b.half.y) - AbsFloat(dy)
	if py <= 0 {
		return HitInfo{hasHit: false}
	}

	hit := HitInfo{hasHit: true, collider: Collider(b)}
	if px < py {
		sx := SignFloat(dx)
		hit.delta.x = px * sx
		hit.normal.x = sx
		hit.pos.x = b.pos.x + (b.half.x * sx)
		hit.pos.y = b.pos.y
	} else {
		sy := SignFloat(dy)
		hit.delta.y = py * sy
		hit.normal.y = sy
		hit.pos.y = b.pos.y + (b.half.y * sy)
		hit.pos.x = b.pos.x
	}

	return hit
}

func (b AABB) SweepAABB(other AABB, delta Vector2D) SweepInfo {
	sweep := SweepInfo{}
	if delta.x == 0 && delta.y == 0 {
		sweep.pos.x = other.pos.x
		sweep.pos.y = other.pos.y
		sweep.hit = b.IntersectAABB(other)
		if sweep.hit.hasHit {
			sweep.time = 0
			sweep.hit.time = 0
		} else {
			sweep.time = 1
		}
	}

	sweep.hit = b.IntersectSegment(other.pos, delta, other.pos.x, other.pos.y)
	if sweep.hit.hasHit {
		sweep.time = ClampFloat(sweep.hit.time-Epsilon, 0, 1)
		sweep.pos.x = other.pos.x + delta.x*sweep.time
		sweep.pos.y = other.pos.y + delta.y*sweep.time
		direction := delta.Clone().Normalize()
		sweep.hit.pos.x = ClampFloat(
			sweep.hit.pos.x+direction.x*other.half.x,
			b.pos.x-b.half.x, b.pos.x+b.half.x,
		)
		sweep.hit.pos.y = ClampFloat(
			sweep.hit.pos.y+direction.y*other.half.y,
			b.pos.y-b.half.y, b.pos.y+b.half.y,
		)
	} else {
		sweep.pos.x = other.pos.x + delta.x
		sweep.pos.y = other.pos.y + delta.y
		sweep.time = 1
	}

	return sweep
}

func (b AABB) SweepInto(staticColliders []AABB, delta Vector2D) SweepInfo {
	nearest := SweepInfo{}
	nearest.time = 1
	nearest.pos.x = b.pos.x + delta.x
	nearest.pos.y = b.pos.y + delta.y

	for _, collider := range staticColliders {
		sweep := collider.SweepAABB(b, delta)
		if sweep.time < nearest.time {
			nearest = sweep
		}
	}

	return nearest
}

type AABB struct {
	pos  Point
	half Point
}

type Collider AABB

type HitInfo struct {
	hasHit   bool
	collider Collider
	pos      Point
	delta    Vector2D
	normal   Vector2D
	time     float64
}

type SweepInfo struct {
	hit  HitInfo
	pos  Point
	time float64
}
*/
