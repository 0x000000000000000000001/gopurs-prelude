package prelude

import "math"

func IntAdd(x, y int64) int64 {
	return int64(int32(x + y))
}

func IntMul(x, y int64) int64 {
	if uint64((x+(1<<26))|(y+(1<<26))) < 1<<27 {
		return int64(int32(x * y))
	}
	return intMulSlow(x, y)
}

//go:noinline
func intMulSlow(a, b int64) int64 {
	if int64(int32(a)) == a && int64(int32(b)) == b {
		p := a * b
		if uint64(p+(1<<53)) <= (2 << 53) {
			return int64(int32(p))
		}
	}
	// The reference Prelude uses (a * b) | 0: Number multiplication rounds
	// before ToInt32. An exact integer product (or Math.imul) differs near
	// the bounds. Extract trunc(float64(a)*float64(b)) mod 2^32 directly from
	// IEEE-754 bits instead of calling math.Mod.
	f := float64(a) * float64(b)
	bits := math.Float64bits(f)
	exp := int((bits>>52)&0x7ff) - 1023
	if exp < 0 || exp >= 84 {
		return 0
	}
	mant := (bits & ((1 << 52) - 1)) | (1 << 52)
	var mag uint32
	if exp <= 52 {
		mag = uint32(mant >> uint(52-exp))
	} else {
		mag = uint32(mant << uint(exp-52))
	}
	if (bits >> 63) != 0 {
		mag = -mag
	}
	return int64(int32(mag))
}

func NumAdd(n1, n2 float64) float64 {
	return n1 + n2
}

func NumMul(n1, n2 float64) float64 {
	return n1 * n2
}
