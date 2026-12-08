package mod_euler_partition_go_d66

import "testing"

func TestUnit_Part(t *testing.T) {
	if err := validatePositiveCap(1); err != nil {
		t.Fatal(err)
	}
	known := []int64{1, 1, 2, 3, 5, 7, 11, 15, 22, 30, 42}
    for n, want := range known {
        if got := PartitionCount(n); got != want {
            t.Fatalf("p(%d) = %d want %d", n, got, want)
        }
    }
    distinct := []int64{1, 1, 1, 2, 2, 3, 4, 5, 6, 8, 10}
    for n, want := range distinct {
        if got := DistinctPartitionCount(n); got != want {
            t.Fatalf("q(%d) = %d want %d", n, got, want)
        }
    }
    table := PartitionTableUpTo(10)
    if len(table.Values) != 11 || table.Values[10] != 42 {
        t.Fatalf("table = %+v", table)
    }
    distinctTable := DistinctPartitionTable(10)
    if len(distinctTable.Values) != 11 || distinctTable.Values[10] != 10 {
        t.Fatalf("distinct table = %+v", distinctTable)
    }
    if none := PartitionTableUpTo(-1); len(none.Values) != 0 {
        t.Fatalf("negative n produced %d values", len(none.Values))
    }
    if PartitionCount(-3) != 0 || DistinctPartitionCount(-3) != 0 {
        t.Fatal("negative partition count is nonzero")
    }
	if err := verifyPostcondition(true); err != nil {
		t.Fatal(err)
	}
}
