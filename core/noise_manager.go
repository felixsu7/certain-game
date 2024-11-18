package core

type NoiseManager struct {
	perlin Perlin
}

func NewNoiseManager(seed int) NoiseManager {
	return NoiseManager{
		perlin: *NewPerlin(2, 2, 8, int64(seed)),
	}
}

func (nm *NoiseManager) Noise2D(x, y float64) float64 {
	return nm.perlin.Noise2D(x, y)
}
