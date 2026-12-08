package mod_cycle_sort_go_d67

import "testing"

func Benchmark_CycleSort(b *testing.B) {
	values := make([]int64, 200)
	for i := range values {
		values[i] = int64((i*37 + 11) % 200)
	}
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		buf := append([]int64(nil), values...); sink += int64(CycleSort(buf).Writes)
	}
	_ = sink
}
