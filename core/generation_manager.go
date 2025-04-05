package core

type GenerationManager struct {
}

func NewGenerationManager() GenerationManager {
	return GenerationManager{}
}

func (gm *GenerationManager) RandomTile(x, y int, rm *RandomManager) TileID {
	v := TileID(((rm.Noise2D(float64(x)*0.005, float64(y)*0.005) + 2) / 2) * 5)
	return TileIDSetMain + (v << TileIDTileShift)
}
