package mod_duval_lyndon_factor_go_d63

import "testing"

func TestProp_Duval(t *testing.T) {
	if parallelFoldSlices([]int64{1, 2}, []int64{3, 4}) == 0 {
		t.Fatal("unexpected zero fold")
	}
	inputs := []string{"banana", "mississippi", "ababbab", "zyxwv", "aababbab"}
	for _, input := range inputs {
		factors := LyndonFactorize(input)
		var joined string
		prev := ""
		for i, f := range factors {
			if f.End-f.Start != len(f.Word) || input[f.Start:f.End] != f.Word {
				t.Fatalf("%q range mismatch at %d", input, i)
			}
			joined += f.Word
			if prev != "" && prev < f.Word {
				t.Fatalf("%q factors not non-increasing at %d", input, i)
			}
			prev = f.Word
			if len(f.Word) > 1 {
				for r := 1; r < len(f.Word); r++ {
					rot := f.Word[r:] + f.Word[:r]
					if rot <= f.Word {
						t.Fatalf("%q factor %q is not Lyndon", input, f.Word)
					}
				}
			}
		}
		if joined != input {
			t.Fatalf("%q concatenation = %q", input, joined)
		}
	}
}
