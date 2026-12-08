package mod_binary_gcd_go_d67

func toMagnitude(x int64) uint64 {
	if x < 0 {
		return uint64(-(x + 1)) + 1
	}
	return uint64(x)
}

func BinaryGCD(a int64, b int64) int64 {
	x := toMagnitude(a)
	y := toMagnitude(b)
	if x == 0 {
		return int64(y)
	}
	if y == 0 {
		return int64(x)
	}
	shift := 0
	for (x|y)&1 == 0 {
		x >>= 1
		y >>= 1
		shift++
	}
	for x&1 == 0 {
		x >>= 1
	}
	for y != 0 {
		for y&1 == 0 {
			y >>= 1
		}
		if x > y {
			x, y = y, x
		}
		y -= x
	}
	return int64(x << shift)
}
