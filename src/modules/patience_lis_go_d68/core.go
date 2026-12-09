package mod_patience_lis_go_d68

func lisLowerBound(tails []int64, target int64) int {
	lo := 0
	hi := len(tails)
	for lo < hi {
		mid := (lo + hi) / 2
		if tails[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func LongestIncreasingSubsequence(values []int64) LisResult {
	tails := make([]int64, 0, len(values))
	for _, v := range values {
		pos := lisLowerBound(tails, v)
		if pos == len(tails) {
			tails = append(tails, v)
		} else {
			tails[pos] = v
		}
	}
	copyOfTails := append([]int64(nil), tails...)
	return LisResult{Length: len(tails), Tails: copyOfTails}
}
