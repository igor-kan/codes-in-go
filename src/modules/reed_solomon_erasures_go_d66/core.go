package mod_reed_solomon_erasures_go_d66

func gfMul(a, b uint8) uint8 {
    var product uint8
    for i := 0; i < 8; i++ {
        if b&1 != 0 {
            product ^= a
        }
        high := a & 0x80
        a <<= 1
        if high != 0 {
            a ^= 0x1d
        }
        b >>= 1
    }
    return product
}

func gfPow(a uint8, exponent int) uint8 {
    result := uint8(1)
    base := a
    for exponent > 0 {
        if exponent&1 != 0 {
            result = gfMul(result, base)
        }
        base = gfMul(base, base)
        exponent >>= 1
    }
    return result
}

func gfInv(a uint8) (uint8, bool) {
    if a == 0 {
        return 0, false
    }
    return gfPow(a, 254), true
}

func rsEval(xs, ys []uint8, x uint8) uint8 {
    var acc uint8
    for i := range xs {
        numerator := uint8(1)
        denominator := uint8(1)
        for j := range xs {
            if i == j {
                continue
            }
            numerator = gfMul(numerator, x^xs[j])
            denominator = gfMul(denominator, xs[i]^xs[j])
        }
        inverse, ok := gfInv(denominator)
        if !ok {
            continue
        }
        acc ^= gfMul(ys[i], gfMul(numerator, inverse))
    }
    return acc
}

func RsEncode(layout RsLayout, message []uint8) []uint8 {
    n := layout.N
    k := layout.K
    if n <= 0 || k <= 0 || k > n || n > 256 || len(message) < k {
        return []uint8{}
    }
    xs := make([]uint8, k)
    ys := make([]uint8, k)
    for i := 0; i < k; i++ {
        xs[i] = uint8(i)
        ys[i] = message[i]
    }
    out := make([]uint8, n)
    for t := 0; t < n; t++ {
        out[t] = rsEval(xs, ys, uint8(t))
    }
    return out
}

func RsDecode(layout RsLayout, received []uint8, erased []bool) ([]uint8, bool) {
    n := layout.N
    k := layout.K
    if n <= 0 || k <= 0 || k > n || len(received) < n {
        return nil, false
    }
    present := make([]int, 0, n)
    for i := 0; i < n; i++ {
        if i < len(erased) && erased[i] {
            continue
        }
        present = append(present, i)
    }
    if len(present) < k {
        return nil, false
    }
    xs := make([]uint8, k)
    ys := make([]uint8, k)
    for i := 0; i < k; i++ {
        xs[i] = uint8(present[i])
        ys[i] = received[present[i]]
    }
    out := make([]uint8, n)
    for t := 0; t < n; t++ {
        out[t] = rsEval(xs, ys, uint8(t))
    }
    for _, index := range present {
        if out[index] != received[index] {
            return nil, false
        }
    }
    return out, true
}
