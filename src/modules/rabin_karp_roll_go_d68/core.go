package mod_rabin_karp_roll_go_d68

const rkBase uint64 = 131

func FindAllOccurrences(text string, pattern string) MatchList {
	n := len(text)
	m := len(pattern)
	if m == 0 || m > n {
		return MatchList{Positions: []int{}, Hash: 0}
	}
	var high uint64 = 1
	for i := 0; i < m-1; i++ {
		high *= rkBase
	}
	var ph uint64
	for i := 0; i < m; i++ {
		ph = ph*rkBase + uint64(pattern[i])
	}
	var th uint64
	for i := 0; i < m; i++ {
		th = th*rkBase + uint64(text[i])
	}
	positions := make([]int, 0)
	for i := 0; ; i++ {
		if th == ph && text[i:i+m] == pattern {
			positions = append(positions, i)
		}
		if i+m >= n {
			break
		}
		th = (th-uint64(text[i])*high)*rkBase + uint64(text[i+m])
	}
	return MatchList{Positions: positions, Hash: ph}
}
