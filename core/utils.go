package core

func SolidTilesIntoAABBs(solidTiles []bool, width int, offset Vector2D) []Box {
	result := []Box{}

	for i := range solidTiles {
		if !solidTiles[i] {
			continue
		}

		x := float64(i%width) + offset.x
		y := float64(i/width) + offset.y

		result = append(result, Box{
			Point{
				x, y,
			},
			Point{
				x + 1.0, y - 1.0,
			},
		})
	}
	return result
}
