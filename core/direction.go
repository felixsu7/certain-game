package core

type GeneralDirection uint

const (
	GeneralDirectionNone  GeneralDirection = 0
	GeneralDirectionDown  GeneralDirection = 1
	GeneralDirectionLeft  GeneralDirection = 2
	GeneralDirectionUp    GeneralDirection = 3
	GeneralDirectionRight GeneralDirection = 4
)

func RandomGeneralDirection() GeneralDirection {
	return GeneralDirection(DefaultPRNG.IntRanged(1, 4))
}

func InferDirection(v Vector2D) GeneralDirection {
	v = v.Normalize()
	if v.x > v.y {
		if v.x > 0 {
			return GeneralDirectionRight
		}
		if v.x < 0 {
			return GeneralDirectionLeft
		}
	}
	if v.y > v.x {
		if v.y > 0 {
			return GeneralDirectionUp
		}
		if v.y < 0 {
			return GeneralDirectionDown
		}
	}
	return GeneralDirectionNone
}
