package mod_karp_min_mean_cycle_go_d63

import "math"

type KarpGraph struct {
	n     int
	edges []WeightedEdge
}

func NewKarpGraph(n int) *KarpGraph {
	return &KarpGraph{n: n}
}

func (g *KarpGraph) AddEdge(u, v int, w float64) error {
	if u < 0 || u >= g.n || v < 0 || v >= g.n {
		return ErrKarpMMCBounds
	}
	if math.IsNaN(w) || math.IsInf(w, 0) {
		return ErrKarpMMCInvalid
	}
	g.edges = append(g.edges, WeightedEdge{From: u, To: v, Weight: w})
	return nil
}

func (g *KarpGraph) MinMeanCycle() MeanCycleResult {
	n := g.n
	if n == 0 {
		return MeanCycleResult{}
	}
	dp := make([][]float64, n+1)
	for k := 0; k <= n; k++ {
		dp[k] = make([]float64, n)
		for v := 0; v < n; v++ {
			dp[k][v] = math.Inf(1)
		}
	}
	for v := 0; v < n; v++ {
		dp[0][v] = 0
	}
	for k := 1; k <= n; k++ {
		for _, e := range g.edges {
			if math.IsInf(dp[k-1][e.From], 1) {
				continue
			}
			cand := dp[k-1][e.From] + e.Weight
			if cand < dp[k][e.To] {
				dp[k][e.To] = cand
			}
		}
	}
	best := math.Inf(1)
	found := false
	for v := 0; v < n; v++ {
		if math.IsInf(dp[n][v], 1) {
			continue
		}
		worst := math.Inf(-1)
		for k := 0; k < n; k++ {
			if math.IsInf(dp[k][v], 1) {
				continue
			}
			ratio := (dp[n][v] - dp[k][v]) / float64(n-k)
			if ratio > worst {
				worst = ratio
			}
		}
		if !math.IsInf(worst, -1) && worst < best {
			best = worst
			found = true
		}
	}
	return MeanCycleResult{Mean: best, Found: found, EdgeCnt: len(g.edges)}
}
