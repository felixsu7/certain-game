package core

type Tile struct {
	kind      int
	sprites   *Spritesheet
	variant_x int
	variant_y int
}

func (t *Tile) Update(time *TimeManager) {
	return
}
