package mod_optimal_word_wrap_go_d66

import "testing"

func TestProp_Wrap(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	brute := func(lengths []int64, width int64) int64 {
        n := len(lengths)
        if n == 0 {
            return 0
        }
        for _, l := range lengths {
            if l < 0 || l > width {
                return -1
            }
        }
        best := int64(1) << 62
        for mask := 0; mask < (1 << (n - 1)); mask++ {
            lineLen := lengths[0]
            var total int64
            feasible := true
            for i := 1; i < n; i++ {
                if mask&(1<<(i-1)) != 0 {
                    if lineLen > width {
                        feasible = false
                        break
                    }
                    slack := width - lineLen
                    total += slack * slack
                    lineLen = lengths[i]
                } else {
                    lineLen += 1 + lengths[i]
                }
            }
            if !feasible || lineLen > width {
                continue
            }
            if total < best {
                best = total
            }
        }
        if best >= int64(1)<<62 {
            return -1
        }
        return best
    }
    reconstruct := func(lengths []int64, width int64, result WrapResult) int64 {
        if result.Cost < 0 {
            return -1
        }
        var total int64
        for idx, start := range result.Breaks {
            end := len(lengths)
            if idx+1 < len(result.Breaks) {
                end = result.Breaks[idx+1]
            }
            if start >= end {
                return -2
            }
            lineLen := int64(end - start - 1)
            for w := start; w < end; w++ {
                lineLen += lengths[w]
            }
            if lineLen > width {
                return -2
            }
            if idx+1 < len(result.Breaks) {
                slack := width - lineLen
                total += slack * slack
            }
        }
        return total
    }
    seed := uint64(27182818)
    for trial := 0; trial < 120; trial++ {
        seed = seed*6364136223846793005 + 1442695040888963407
        width := int64(3 + int(seed%6))
        seed = seed*6364136223846793005 + 1442695040888963407
        n := 1 + int(seed%8)
        lengths := make([]int64, n)
        for i := range lengths {
            seed = seed*6364136223846793005 + 1442695040888963407
            lengths[i] = 1 + int64(seed%uint64(width))
        }
        result := OptimalWordWrap(lengths, width)
        want := brute(lengths, width)
        if result.Cost != want {
            t.Fatalf("trial %d cost %d want %d lengths=%v width=%d", trial, result.Cost, want, lengths, width)
        }
        if got := reconstruct(lengths, width, result); got != result.Cost {
            t.Fatalf("trial %d reconstructed %d from breaks %v cost %d", trial, got, result.Breaks, result.Cost)
        }
    }
}
