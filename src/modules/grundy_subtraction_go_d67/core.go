package mod_grundy_subtraction_go_d67

func SubtractionGrundy(maxPile int, moves []int) GrundyTable {
	if maxPile < 0 {
		return GrundyTable{Values: []int{}, Wins: []bool{}}
	}
	legal := make([]int, 0, len(moves))
	for _, m := range moves {
		if m > 0 {
			legal = append(legal, m)
		}
	}
	values := make([]int, maxPile+1)
	wins := make([]bool, maxPile+1)
	seen := make([]bool, len(legal)+2)
	for pile := 1; pile <= maxPile; pile++ {
		for i := range seen {
			seen[i] = false
		}
		for _, m := range legal {
			if m <= pile {
				g := values[pile-m]
				if g < len(seen) {
					seen[g] = true
				}
			}
		}
		mex := 0
		for mex < len(seen) && seen[mex] {
			mex++
		}
		values[pile] = mex
		wins[pile] = mex != 0
	}
	return GrundyTable{Values: values, Wins: wins}
}
