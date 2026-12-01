package mod_hunt_szymanski_lcs_go_d64

func LongestCommonSubsequence(a, b []int64) LCSResult {
    positions := make(map[int64][]int)
    for j := len(b) - 1; j >= 0; j-- {
        positions[b[j]] = append(positions[b[j]], j)
    }
    seq := make([]int, 0)
    owner := make([]int, 0)
    for i, v := range a {
        for _, j := range positions[v] {
            seq = append(seq, j)
            owner = append(owner, i)
        }
    }
    n := len(seq)
    prev := make([]int, n)
    for k := range prev {
        prev[k] = -1
    }
    tails := make([]int, 0)
    for idx := 0; idx < n; idx++ {
        lo, hi := 0, len(tails)
        for lo < hi {
            mid := (lo + hi) / 2
            if seq[tails[mid]] < seq[idx] {
                lo = mid + 1
            } else {
                hi = mid
            }
        }
        if lo > 0 {
            prev[idx] = tails[lo-1]
        }
        if lo == len(tails) {
            tails = append(tails, idx)
        } else {
            tails[lo] = idx
        }
    }
    length := len(tails)
    result := make([]int64, 0, length)
    if length > 0 {
        cur := tails[length-1]
        for cur != -1 {
            result = append(result, a[owner[cur]])
            cur = prev[cur]
        }
    }
    for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
        result[i], result[j] = result[j], result[i]
    }
    return LCSResult{Length: length, Sequence: result}
}
