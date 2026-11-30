package mod_pollard_rho_brent_factor_go_d63

import (
	"math/bits"
	"sort"
)

func mulModU64(a, b, m uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	_, rem := bits.Div64(hi, lo, m)
	return rem
}

func powModU64(base, exp, m uint64) uint64 {
	result := uint64(1)
	base %= m
	for exp > 0 {
		if exp&1 == 1 {
			result = mulModU64(result, base, m)
		}
		base = mulModU64(base, base, m)
		exp >>= 1
	}
	return result
}

func IsPrimeU64(n uint64) bool {
	if n < 2 {
		return false
	}
	small := [...]uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}
	for _, p := range small {
		if n%p == 0 {
			return n == p
		}
	}
	d := n - 1
	s := 0
	for d&1 == 0 {
		d >>= 1
		s++
	}
	for _, a := range [...]uint64{2, 325, 9375, 28178, 450775, 9780504, 1795265022} {
		if a%n == 0 {
			continue
		}
		x := powModU64(a%n, d, n)
		if x == 1 || x == n-1 {
			continue
		}
		composite := true
		for r := 1; r < s; r++ {
			x = mulModU64(x, x, n)
			if x == n-1 {
				composite = false
				break
			}
		}
		if composite {
			return false
		}
	}
	return true
}

func gcdU64(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func rhoStep(x, c, n uint64) uint64 {
	return (mulModU64(x, x, n) + c) % n
}

func brentFactor(n uint64) uint64 {
	if n%2 == 0 {
		return 2
	}
	for c := uint64(1); ; c++ {
		y := uint64(2)
		q := uint64(1)
		g := uint64(1)
		r := uint64(1)
		var x, ys uint64
		for g == 1 {
			x = y
			for i := uint64(0); i < r; i++ {
				y = rhoStep(y, c, n)
			}
			k := uint64(0)
			for k < r && g == 1 {
				ys = y
				lim := uint64(128)
				if r-k < lim {
					lim = r - k
				}
				for i := uint64(0); i < lim; i++ {
					y = rhoStep(y, c, n)
					diff := x - y
					if x < y {
						diff = y - x
					}
					q = mulModU64(q, diff, n)
				}
				g = gcdU64(q, n)
				k += lim
			}
			r <<= 1
		}
		if g == n {
			for {
				ys = rhoStep(ys, c, n)
				diff := x - ys
				if x < ys {
					diff = ys - x
				}
				g = gcdU64(diff, n)
				if g > 1 {
					break
				}
			}
		}
		if g != n {
			return g
		}
	}
}

func factorInto(n uint64, out *[]uint64) {
	if n == 1 {
		return
	}
	if IsPrimeU64(n) {
		*out = append(*out, n)
		return
	}
	d := brentFactor(n)
	factorInto(d, out)
	factorInto(n/d, out)
}

func FactorU64(n uint64) ([]PrimeFactor, error) {
	if n < 2 {
		return nil, ErrPollardInvalid
	}
	raw := make([]uint64, 0, 8)
	factorInto(n, &raw)
	sort.Slice(raw, func(i, j int) bool { return raw[i] < raw[j] })
	out := make([]PrimeFactor, 0, len(raw))
	for _, p := range raw {
		if len(out) == 0 || out[len(out)-1].Prime != p {
			out = append(out, PrimeFactor{Prime: p, Multiplicity: 1})
		} else {
			out[len(out)-1].Multiplicity++
		}
	}
	return out, nil
}

func FactorizeWithValue(n uint64) (Factorization, error) {
	fs, err := FactorU64(n)
	if err != nil {
		return Factorization{}, err
	}
	return Factorization{Value: n, Factors: fs}, nil
}
