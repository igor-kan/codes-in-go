package mod_golomb_ruler_branch_go_d64

func OptimalGolomb(n int) (GolombRuler, error) {
    if n <= 0 {
        return GolombRuler{}, ErrGolombInvalid
    }
    if n == 1 {
        return GolombRuler{Marks: []int64{0}, Length: 0}, nil
    }
    marks := make([]int64, n)
    used := make(map[int64]bool)
    bestLen := int64(1) << 62
    bestMarks := make([]int64, 0, n)
    var dfs func(pos int, start int64)
    dfs = func(pos int, start int64) {
        if pos == n {
            length := marks[n-1]
            if length < bestLen {
                bestLen = length
                bestMarks = append([]int64(nil), marks...)
            }
            return
        }
        remain := int64(n - pos - 1)
        for cand := start; cand+remain < bestLen; cand++ {
            ok := true
            for k := 0; k < pos; k++ {
                if used[cand-marks[k]] {
                    ok = false
                    break
                }
            }
            if !ok {
                continue
            }
            for k := 0; k < pos; k++ {
                used[cand-marks[k]] = true
            }
            marks[pos] = cand
            dfs(pos+1, cand+1)
            for k := 0; k < pos; k++ {
                delete(used, cand-marks[k])
            }
        }
    }
    dfs(1, 1)
    if len(bestMarks) != n {
        return GolombRuler{}, ErrGolombInvariant
    }
    return GolombRuler{Marks: bestMarks, Length: bestLen}, nil
}

func VerifyGolomb(r GolombRuler) bool {
    seen := make(map[int64]bool)
    for i := range r.Marks {
        if i > 0 && r.Marks[i] <= r.Marks[i-1] {
            return false
        }
        for j := 0; j < i; j++ {
            d := r.Marks[i] - r.Marks[j]
            if seen[d] {
                return false
            }
            seen[d] = true
        }
    }
    return len(r.Marks) > 0 && r.Marks[0] == 0 && r.Length == r.Marks[len(r.Marks)-1]
}
