package mod_range_coder_arith_go_d62

import "sync"

func parallelFoldSlices(a, b []int64) int64 {
	var wg sync.WaitGroup
	var ra, rb int64
	wg.Add(2)
	go func() { defer wg.Done(); ra = fastFoldSlice(a) }()
	go func() { defer wg.Done(); rb = fastFoldSlice(b) }()
	wg.Wait()
	return ra ^ rb
}
