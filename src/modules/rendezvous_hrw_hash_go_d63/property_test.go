package mod_rendezvous_hrw_hash_go_d63

import "testing"

func TestProp_Rendezvous(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	base, err := NewRendezvousRing([]string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	extended, err := NewRendezvousRing([]string{"a", "b", "c", "d"})
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 200)
	for i := range keys {
		keys[i] = string([]byte{byte(i), byte(i / 7), byte(i * 3)})
	}
	moved := 0
	for _, key := range keys {
		before := base.Select(key)
		after := extended.Select(key)
		if before.Node != after.Node {
			moved++
			if after.Node != "d" {
				t.Fatalf("key %q moved to unexpected node %q", key, after.Node)
			}
		}
		if len(extended.TopN(key, 2)) != 2 {
			t.Fatal("top-2 should return two nodes")
		}
	}
	if moved == 0 || moved == len(keys) {
		t.Fatalf("unexpected movement count %d", moved)
	}
	rebuilt, _ := NewRendezvousRing([]string{"a", "b", "c"})
	if !base.Select("stable-key").Found || base.Select("stable-key") != rebuilt.Select("stable-key") {
		t.Fatal("rebuilt ring selection differs")
	}
}
