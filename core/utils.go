package core

/*
func SolidTilesIntoAABBs(solidTiles []bool, width int, offset Vector2D) []AABB {
	result := []AABB{}

	for i := range solidTiles {
		if !solidTiles[i] {
			continue
		}

		x := float64(i%width) + offset.x
		y := float64(i/width) + offset.y

		result = append(result, AABB{
			Point{
				x + 0.5, y - 0.5,
			},
			Point{
				0.5, 0.5,
			},
		})
	}
	return result
}
*/
