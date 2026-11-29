package mod_robdd_reduce_go_d62

const (
	bddOpAnd = iota
	bddOpOr
	bddOpXor
)

type bddNode struct {
	variable int
	low      int
	high     int
}

type bddNodeKey struct {
	variable int
	low      int
	high     int
}

type bddApplyKey struct {
	op int
	a  int
	b  int
}

type bddSatKey struct {
	node  int
	level int
}

type Robdd struct {
	n         int
	nodes     []bddNode
	unique    map[bddNodeKey]int
	applyMemo map[bddApplyKey]int
	notMemo   map[int]int
	satMemo   map[bddSatKey]uint64
}

func NewRobdd(n int) *Robdd {
	if n < 0 {
		n = 0
	}
	r := &Robdd{
		n:         n,
		nodes:     []bddNode{{variable: n}, {variable: n}},
		unique:    make(map[bddNodeKey]int),
		applyMemo: make(map[bddApplyKey]int),
		notMemo:   make(map[int]int),
		satMemo:   make(map[bddSatKey]uint64),
	}
	return r
}

func (r *Robdd) varOf(id int) int {
	if id == BddFalse || id == BddTrue {
		return r.n
	}
	return r.nodes[id].variable
}

func (r *Robdd) mk(variable, low, high int) int {
	if low == high {
		return low
	}
	key := bddNodeKey{variable: variable, low: low, high: high}
	if id, ok := r.unique[key]; ok {
		return id
	}
	id := len(r.nodes)
	r.nodes = append(r.nodes, bddNode{variable: variable, low: low, high: high})
	r.unique[key] = id
	return id
}

func (r *Robdd) Variable(i int) int {
	if i < 0 || i >= r.n {
		return BddFalse
	}
	return r.mk(i, BddFalse, BddTrue)
}

func (r *Robdd) Not(a int) int {
	if a == BddFalse {
		return BddTrue
	}
	if a == BddTrue {
		return BddFalse
	}
	if id, ok := r.notMemo[a]; ok {
		return id
	}
	node := r.nodes[a]
	res := r.mk(node.variable, r.Not(node.low), r.Not(node.high))
	r.notMemo[a] = res
	return res
}

func (r *Robdd) apply(op, a, b int) int {
	if op == bddOpAnd {
		if a == BddFalse || b == BddFalse {
			return BddFalse
		}
		if a == BddTrue {
			return b
		}
		if b == BddTrue {
			return a
		}
	} else if op == bddOpOr {
		if a == BddTrue || b == BddTrue {
			return BddTrue
		}
		if a == BddFalse {
			return b
		}
		if b == BddFalse {
			return a
		}
	} else {
		if a == BddFalse {
			return b
		}
		if b == BddFalse {
			return a
		}
		if a == BddTrue {
			return r.Not(b)
		}
		if b == BddTrue {
			return r.Not(a)
		}
	}
	key := bddApplyKey{op: op, a: a, b: b}
	if id, ok := r.applyMemo[key]; ok {
		return id
	}
	va := r.varOf(a)
	vb := r.varOf(b)
	v := va
	if vb < v {
		v = vb
	}
	aLow, aHigh := a, a
	if va == v {
		aLow = r.nodes[a].low
		aHigh = r.nodes[a].high
	}
	bLow, bHigh := b, b
	if vb == v {
		bLow = r.nodes[b].low
		bHigh = r.nodes[b].high
	}
	low := r.apply(op, aLow, bLow)
	high := r.apply(op, aHigh, bHigh)
	res := r.mk(v, low, high)
	r.applyMemo[key] = res
	return res
}

func (r *Robdd) And(a, b int) int { return r.apply(bddOpAnd, a, b) }

func (r *Robdd) Or(a, b int) int { return r.apply(bddOpOr, a, b) }

func (r *Robdd) Xor(a, b int) int { return r.apply(bddOpXor, a, b) }

func (r *Robdd) Evaluate(root int, assignment []bool) bool {
	node := root
	for node != BddFalse && node != BddTrue {
		v := r.nodes[node].variable
		if v < 0 || v >= len(assignment) {
			return false
		}
		if assignment[v] {
			node = r.nodes[node].high
		} else {
			node = r.nodes[node].low
		}
	}
	return node == BddTrue
}

func (r *Robdd) sat(node, level int) uint64 {
	if node == BddFalse {
		return 0
	}
	if node == BddTrue {
		if level >= r.n {
			return 1
		}
		return uint64(1) << uint(r.n-level)
	}
	key := bddSatKey{node: node, level: level}
	if v, ok := r.satMemo[key]; ok {
		return v
	}
	v := r.nodes[node].variable
	free := v - level
	if free < 0 {
		free = 0
	}
	res := (r.sat(r.nodes[node].low, v+1) + r.sat(r.nodes[node].high, v+1)) << uint(free)
	r.satMemo[key] = res
	return res
}

func (r *Robdd) SatCount(root int) uint64 {
	return r.sat(root, 0)
}

func (r *Robdd) NodeCount() int {
	return len(r.nodes)
}

func (r *Robdd) Stats() BddStats {
	return BddStats{Nodes: len(r.nodes), Vars: r.n}
}

var _ BooleanDiagram = (*Robdd)(nil)
