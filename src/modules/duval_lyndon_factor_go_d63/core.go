package mod_duval_lyndon_factor_go_d63

func LyndonFactorize(s string) []LyndonFactor {
	n := len(s)
	var out []LyndonFactor
	i := 0
	for i < n {
		j := i + 1
		k := i
		for j < n && s[k] <= s[j] {
			if s[k] < s[j] {
				k = i
			} else {
				k++
			}
			j++
		}
		for i <= k {
			width := j - k
			out = append(out, LyndonFactor{Word: s[i : i+width], Start: i, End: i + width})
			i += width
		}
	}
	return out
}

func FactorizeReport(s string) LyndonReport {
	return LyndonReport{Input: s, Factors: LyndonFactorize(s)}
}
