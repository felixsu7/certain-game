package core

import (
	"time"

	"github.com/felixsu7/a-certain-roguelike-game/core/fastnoise"
)

const (
	DefaultPRNGSeed = 83558
	offsetX         = 57265
	offsetY         = 824654
	period          = 0.5
	freq            = 1.0 / period
)

var DefaultPRNG = NewRandomManager(uint64(time.Now().UnixMilli()))

func RandomTile(x, y int, rm *RandomManager) TileID {
	v := rm.Noise2D(float64(x+offsetX)*freq, float64(y+offsetY)*freq)

	vint := ClampInt(int(v*6), 0, 6)

	return TileIDSetMain + (TileID(vint) << TileIDTileShift) //nolint:gosec
}

type RandomManager struct {
	state [4]uint64
	noise *fastnoise.State[float64]
}

func NewRandomManager(seed uint64) RandomManager {
	rm := RandomManager{
		noise: fastnoise.New[float64](),
	}
	rm.noise.Seed = int(seed) //nolint:gosec
	rm.noise.Octaves = 2
	rm.noise.NoiseType(fastnoise.Perlin)

	if seed == 0 {
		rm.Seed(DefaultPRNGSeed)
	}

	rm.Seed(seed)

	return rm
}

func (rm *RandomManager) IntRanged(l, h int) int {
	return int((rm.Uint64())%uint64(h+1-l)) + l //nolint:gosec
}

func (rm *RandomManager) FloatRanged(l, h float64) float64 {
	// TODO implemented IntRanged but for floats
	return 0
}

// https://rosettacode.org/wiki/Pseudo-random_numbers/Splitmix64
func SplitMix(state uint64) (uint64, uint64) {
	state += 0x9e3779b97f4a7c15
	z := state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb

	return z ^ (z >> 31), state
}

func (rm *RandomManager) Seed(seed uint64) {
	seed, rm.state[0] = SplitMix(seed)
	seed, rm.state[1] = SplitMix(seed)
	seed, rm.state[2] = SplitMix(seed)
	_, rm.state[3] = SplitMix(seed)
}

func rol64(x uint64, k int) uint64 {
	return (x << k) | (x >> (64 - k))
}

// https://en.m.wikipedia.org/wiki/Xorshift (Xoshiro256**)
func (rm *RandomManager) Uint64() uint64 {
	result := rol64(rm.state[1]*5, 7) * 9
	t := rm.state[1] << 17

	rm.state[2] ^= rm.state[0]
	rm.state[3] ^= rm.state[1]
	rm.state[1] ^= rm.state[2]
	rm.state[0] ^= rm.state[3]

	rm.state[2] ^= t
	rm.state[3] = rol64(rm.state[3], 45)

	return result
}

func (rm *RandomManager) Float() float64 {
	return float64(rm.Uint64()>>11) * (1.0 / 9007199254740991.0)
}

func (rm *RandomManager) Noise2D(x, y float64) float64 {
	return (rm.noise.GetNoise2D(x, y) + 1) / 2
}
