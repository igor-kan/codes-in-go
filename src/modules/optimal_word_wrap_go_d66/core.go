package mod_optimal_word_wrap_go_d66

func OptimalWordWrap(lengths []int64, width int64) WrapResult {
    n := len(lengths)
    if n == 0 {
        return WrapResult{Cost: 0, Breaks: []int{}}
    }
    for _, l := range lengths {
        if l < 0 || l > width {
            return WrapResult{Cost: -1, Breaks: []int{}}
        }
    }
    const inf = int64(1) << 60
    dp := make([]int64, n+1)
    next := make([]int, n+1)
    for i := range dp {
        dp[i] = inf
        next[i] = i
    }
    dp[n] = 0
    for i := n - 1; i >= 0; i-- {
        var lineLen int64
        for j := i; j < n; j++ {
            if j == i {
                lineLen = lengths[j]
            } else {
                lineLen += 1 + lengths[j]
            }
            if lineLen > width {
                break
            }
            var extra int64
            if j != n-1 {
                slack := width - lineLen
                extra = slack * slack
            }
            candidate := extra + dp[j+1]
            if candidate < dp[i] {
                dp[i] = candidate
                next[i] = j + 1
            }
        }
    }
    if dp[0] >= inf {
        return WrapResult{Cost: -1, Breaks: []int{}}
    }
    breaks := make([]int, 0, n)
    position := 0
    for position < n {
        breaks = append(breaks, position)
        step := next[position]
        if step <= position {
            break
        }
        position = step
    }
    return WrapResult{Cost: dp[0], Breaks: breaks}
}
