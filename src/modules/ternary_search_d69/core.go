package mod_ternary_search_d69

func TernarySearchMax(values []int64) PeakResult {
    n := len(values)
    if n == 0 {
        return PeakResult{Index: -1, Value: 0}
    }
    lo := 0
    hi := n - 1
    for hi-lo > 2 {
        m1 := lo + (hi-lo)/3
        m2 := hi - (hi-lo)/3
        if values[m1] < values[m2] {
            lo = m1 + 1
        } else {
            hi = m2 - 1
        }
    }
    best := lo
    for i := lo + 1; i <= hi; i++ {
        if values[i] > values[best] {
            best = i
        }
    }
    return PeakResult{Index: best, Value: values[best]}
}
