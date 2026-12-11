package mod_extended_gcd_d69

func ExtendedGCD(a int64, b int64) GCDResult {
    oldR, r := a, b
    oldS, s := int64(1), int64(0)
    oldT, t := int64(0), int64(1)
    for r != 0 {
        q := oldR / r
        oldR, r = r, oldR-q*r
        oldS, s = s, oldS-q*s
        oldT, t = t, oldT-q*t
    }
    if oldR < 0 {
        oldR, oldS, oldT = -oldR, -oldS, -oldT
    }
    return GCDResult{GCD: oldR, X: oldS, Y: oldT}
}
