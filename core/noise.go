package core

// Port of https://github.com/MarcoCiaramella/OpenSimplex2/blob/main/CPU/OpenSimplex2F/OpenSimplex2F.c to Go.
// Only the 2D Noises is included here.

const (
	PSIZE = 2048
	PMASK = 2047
	N2    = 0.01001634121365712
)

var (
	gradients2D = newGrad2ConstArray()
	lookup2D    = NewLatticePointConstArray()
)

type (
	grad         Vector2D
	latticePoint struct {
		xsv int
		ysv int
		dx  float64
		dy  float64
	}
)

func newGrad2ConstArray() []grad {
	arr := []grad{}
	arr = append(arr, grad{0.130526192220052, 0.99144486137381})
	arr = append(arr, grad{0.38268343236509, 0.923879532511287})
	arr = append(arr, grad{0.608761429008721, 0.793353340291235})
	arr = append(arr, grad{0.793353340291235, 0.608761429008721})
	arr = append(arr, grad{0.923879532511287, 0.38268343236509})
	arr = append(arr, grad{0.99144486137381, 0.130526192220051})

	arr = append(arr, grad{0.99144486137381, -0.130526192220051})
	arr = append(arr, grad{0.923879532511287, -0.38268343236509})
	arr = append(arr, grad{0.793353340291235, -0.60876142900872})
	arr = append(arr, grad{0.608761429008721, -0.793353340291235})
	arr = append(arr, grad{0.38268343236509, -0.923879532511287})
	arr = append(arr, grad{0.130526192220052, -0.99144486137381})

	arr = append(arr, grad{-0.130526192220052, -0.99144486137381})
	arr = append(arr, grad{-0.38268343236509, -0.923879532511287})
	arr = append(arr, grad{-0.608761429008721, -0.793353340291235})
	arr = append(arr, grad{-0.793353340291235, -0.608761429008721})
	arr = append(arr, grad{-0.923879532511287, -0.38268343236509})
	arr = append(arr, grad{-0.99144486137381, -0.130526192220052})

	arr = append(arr, grad{-0.99144486137381, 0.130526192220051})
	arr = append(arr, grad{-0.923879532511287, 0.38268343236509})
	arr = append(arr, grad{-0.793353340291235, 0.608761429008721})
	arr = append(arr, grad{-0.608761429008721, 0.793353340291235})
	arr = append(arr, grad{-0.38268343236509, 0.923879532511287})
	arr = append(arr, grad{-0.130526192220052, 0.99144486137381})

	gradients2D := make([]grad, PSIZE)
	for i := 0; i < 24; i++ {
		arr[i].X /= N2
		arr[i].Y /= N2
	}
	for idx := range gradients2D {
		gradients2D[idx] = arr[idx%24]
	}
	return gradients2D
}

func newLatticePoint(xsv, ysv int) latticePoint {
	plp := latticePoint{
		xsv: xsv,
		ysv: ysv,
	}
	ssv := float64(xsv+ysv) * -0.211324865405187
	plp.dx = -float64(xsv) - ssv
	plp.dy = -float64(ysv) - ssv
	return plp
}

func NewLatticePointConstArray() []latticePoint {
	return []latticePoint{
		newLatticePoint(1, 0), newLatticePoint(0, 0), newLatticePoint(1, 1), newLatticePoint(0, 1),
	}
}

type Noise struct {
	Perm []int16
	Grad []grad
}

func NewNoise(seed uint64) Noise {
	n := Noise{}
	n.Perm = make([]int16, PSIZE)
	n.Grad = make([]grad, PSIZE)

	source := make([]int16, PSIZE)
	for idx := range source {
		source[idx] = int16(idx) // This is fine...
	}
	for i := PSIZE - 1; i >= 0; i-- {
		seed = seed*6364136223846793005 + 1442695040888963407
		r := int(seed+31) % (i + 1)
		if r < 0 {
			r += i + 1
		}
		n.Perm[i] = source[i]
		n.Grad[i] = gradients2D[n.Perm[i]]
		source[r] = source[i]
	}

	return n
}

func (n *Noise) Noise2(x, y float64) float64 {
	s := 0.366025403784439 * (x + y)
	xs, ys := x+s, y+s

	return n.noise2Base(xs, ys)
}

func (n *Noise) Noise2XBeforeY(x, y float64) float64 {
	xx := x * 0.7071067811865476
	yy := y * 1.224744871380249

	return n.noise2Base(yy+xx, yy-xx)
}

func (n *Noise) noise2Base(xs, ys float64) float64 {
	value := 0.0

	xsb, ysb := fastFloor(xs), fastFloor(ys)
	xsi, ysi := xs-float64(xsb), ys-float64(ysb)

	index := int((ysi-xsi)/2 + 1)

	ssi := (xsi + ysi) * -0.211324865405187
	xi, yi := xsi+ssi, ysi+ssi

	for i := 0; i < 3; i++ {
		c := lookup2D[index+i]
		dx, dy := xi+c.dx, yi+c.dy
		attn := 0.5 - dx*dx - dy*dy
		if attn <= 0 {
			continue
		}

		pxm, pym := (xsb+c.xsv)&PMASK, (ysb+c.ysv)&PMASK
		grad := n.Grad[int(n.Perm[pxm])^pym]
		extrapolation := grad.X*dx + grad.Y*dy

		attn *= attn
		value += attn * attn * extrapolation
	}

	return value
}

func fastFloor(x float64) int {
	// return int(math.Floor(x))
	xi := int(x)
	if x < float64(xi) {
		return xi - 1
	} else {
		return xi
	}
}
