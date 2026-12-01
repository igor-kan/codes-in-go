package mod_lempel_ziv76_factor_go_d64

import "strings"

func FactorLZ76(s string) LZReport {
    n := len(s)
    factors := make([]LZFactor, 0, n)
    i := 0
    for i < n {
        match := 0
        for l := 1; i+l <= n; l++ {
            if strings.Contains(s[:i], s[i:i+l]) {
                match = l
            } else {
                break
            }
        }
        if i+match >= n {
            factors = append(factors, LZFactor{Start: i, End: n, Text: s[i:]})
            break
        }
        end := i + match + 1
        factors = append(factors, LZFactor{Start: i, End: end, Text: s[i:end]})
        i = end
    }
    return LZReport{Input: s, Factors: factors, Complexity: len(factors)}
}
