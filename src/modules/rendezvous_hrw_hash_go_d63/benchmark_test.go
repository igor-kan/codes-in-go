package mod_rendezvous_hrw_hash_go_d63

import "testing"

func Benchmark_Rendezvous(b *testing.B) {
	ring, _ := NewRendezvousRing([]string{"n0", "n1", "n2", "n3", "n4", "n5", "n6", "n7"}); keys := make([]string, 128); for i := range keys { keys[i] = string([]byte{byte(i), byte(i * 5)}) }
	b.ResetTimer()
	var sink int64
	for i := 0; i < b.N; i++ {
		pick := ring.Select(keys[i%len(keys)]); if pick.Found { sink += int64(len(pick.Node)) }
	}
	_ = sink
}
