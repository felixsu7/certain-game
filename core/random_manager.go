// MT19937

package core

import "time"

const (
	upperMask = 0xFFFFFFFF80000000
	lowerMask = 0x000000007FFFFFFF
)

const (
	nn              = 312
	mm              = nn / 2
	DefaultPRNGSeed = 83558
)

var DefaultPRNG = NewRandomManager(uint64(time.Now().UnixMilli()))

var matrixA = [2]uint64{0, 0xB5026F5AA96619E9}

func RandomTile(x, y int, rm *RandomManager) TileID {
	v := TileID(ClampInt(
		int(rm.Noise2D(float64(x)*0.1, float64(y)*0.1)*7)+1,
		0, 6))
	return TileIDSetMain + (v << TileIDTileShift)
}

type RandomManager struct {
	state   []uint64
	counter int
	perlin  Perlin
}

func NewRandomManager(seed uint64) RandomManager {
	rm := RandomManager{
		perlin: *NewPerlin(2, 2, 8, int64(seed)),
	}

	if seed == 0 {
		rm.Seed(DefaultPRNGSeed)
	}

	rm.Seed(seed)

	return rm
}

func (rm *RandomManager) IntRanged(l, h int) int {
	return int((rm.Uint64())%uint64(h+1-l)) + l
}

func (rm *RandomManager) FloatRanged(l, h float64) float64 {
	// TODO implemented IntRanged but for floats
	return 0
}

func (rm *RandomManager) Seed(seed uint64) {
	state := make([]uint64, nn)
	var counter int
	state[0] = seed
	for counter = 1; counter < len(state); counter++ {
		state[counter] = 6364136223846793005*(state[counter-1]^(state[counter-1]>>62)) + uint64(counter)
	}
	rm.state = state
	rm.counter = counter
}

func (rm *RandomManager) Uint64() uint64 {
	if rm.counter >= nn {
		if rm.counter >= nn+1 {
			rm.Seed(DefaultPRNGSeed)
		}
		for i := 0; i < nn-1; i++ {
			x := (rm.state[i] & upperMask) | (rm.state[i+1] & lowerMask)
			if i < (nn - mm) {
				rm.state[i] = rm.state[i+mm] ^ (x >> 1) ^ matrixA[int(x&0x01)]
			} else {
				rm.state[i] = rm.state[i+(mm-nn)] ^ (x >> 1) ^ matrixA[int(x&0x01)]
			}
		}
		x := (rm.state[nn-1] & upperMask) | (rm.state[0] & lowerMask)
		rm.state[nn-1] = rm.state[mm-1] ^ (x >> 1) ^ matrixA[int(x&0x01)]
		rm.counter = 0
	}

	x := rm.state[rm.counter]
	rm.counter++
	x ^= (x >> 29) & 0xFFFFFFFFFFFFFFFF
	x ^= (x << 17) & 0x71D67FFFEDA60000
	x ^= (x << 37) & 0xFFF7EEE000000000
	x ^= (x >> 43)
	return x
}

func (rm *RandomManager) Float() float64 {
	return float64(rm.Uint64()>>11) * (1.0 / 9007199254740991.0)
}

func (rm *RandomManager) Noise2D(x, y float64) float64 {
	return rm.perlin.Noise2D(x, y)
}
