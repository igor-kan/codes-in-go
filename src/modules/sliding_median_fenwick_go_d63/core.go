package mod_sliding_median_fenwick_go_d63

import "sort"

type fenwickCount struct {
	tree []int
	n    int
}

func newFenwickCount(n int) *fenwickCount {
	return &fenwickCount{tree: make([]int, n+1), n: n}
}

func (f *fenwickCount) add(i, delta int) {
	for i++; i <= f.n; i += i & -i {
		f.tree[i] += delta
	}
}

func (f *fenwickCount) kth(k int) int {
	idx := 0
	bitMask := 1
	for bitMask<<1 <= f.n {
		bitMask <<= 1
	}
	for step := bitMask; step > 0; step >>= 1 {
		next := idx + step
		if next <= f.n && f.tree[next] < k {
			idx = next
			k -= f.tree[next]
		}
	}
	return idx
}

type SlidingMedianTracker struct {
	values []int64
	rank   []int
	fw     *fenwickCount
	window int
	seq    []int64
}

func NewSlidingMedianTracker(seq []int64, k int) (*SlidingMedianTracker, error) {
	if k <= 0 || k > len(seq) {
		return nil, ErrSlideMedBounds
	}
	values := append([]int64(nil), seq...)
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	uniq := values[:0]
	for _, v := range values {
		if len(uniq) == 0 || uniq[len(uniq)-1] != v {
			uniq = append(uniq, v)
		}
	}
	ranks := make([]int, len(seq))
	for i, v := range seq {
		ranks[i] = sort.Search(len(uniq), func(j int) bool { return uniq[j] >= v })
	}
	t := &SlidingMedianTracker{
		values: append([]int64(nil), uniq...),
		rank:   ranks,
		fw:     newFenwickCount(len(uniq)),
		window: k,
		seq:    append([]int64(nil), seq...),
	}
	for i := 0; i < k; i++ {
		t.fw.add(ranks[i], 1)
	}
	return t, nil
}

func (t *SlidingMedianTracker) medianAt(count int) float64 {
	if count%2 == 1 {
		return float64(t.values[t.fw.kth(count/2+1)])
	}
	lo := float64(t.values[t.fw.kth(count/2)])
	hi := float64(t.values[t.fw.kth(count/2+1)])
	return lo/2 + hi/2
}

func (t *SlidingMedianTracker) Compute() []float64 {
	if t.window == 0 || len(t.seq) < t.window {
		return nil
	}
	out := make([]float64, 0, len(t.seq)-t.window+1)
	out = append(out, t.medianAt(t.window))
	for hi := t.window; hi < len(t.seq); hi++ {
		t.fw.add(t.rank[hi-t.window], -1)
		t.fw.add(t.rank[hi], 1)
		out = append(out, t.medianAt(t.window))
	}
	return out
}

func SlidingWindowMedians(seq []int64, k int) ([]float64, error) {
	t, err := NewSlidingMedianTracker(seq, k)
	if err != nil {
		return nil, err
	}
	return t.Compute(), nil
}
