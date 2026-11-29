package mod_critbit_tree_go_d62

import "sort"

const critBitNone = -1

type CritBitTree struct {
	nodes []CritBitNode
	root  int
	size  int
}

func NewCritBitTree() *CritBitTree {
	return &CritBitTree{root: critBitNone}
}

func critBitAt(key string, bitIndex int) bool {
	byteIndex := bitIndex >> 3
	var b byte
	if byteIndex < len(key) {
		b = key[byteIndex]
	}
	return b&(0x80>>uint(bitIndex&7)) != 0
}

func critBitValidKey(key string) bool {
	for i := 0; i < len(key); i++ {
		if key[i] == 0 {
			return false
		}
	}
	return true
}

func critBitFirstDiff(a, b string) int {
	i := 0
	for critBitAt(a, i) == critBitAt(b, i) {
		i++
	}
	return i
}

func critBitHasPrefix(key, prefix string) bool {
	if len(key) < len(prefix) {
		return false
	}
	return key[:len(prefix)] == prefix
}

func (t *CritBitTree) addNode(n CritBitNode) int {
	t.nodes = append(t.nodes, n)
	return len(t.nodes) - 1
}

func (t *CritBitTree) join(crit, a, b int) int {
	newKey := t.nodes[b].key
	bit := byte(0x80 >> uint(crit&7))
	left, right := a, b
	byteIndex := crit >> 3
	if byteIndex >= len(newKey) || newKey[byteIndex]&bit == 0 {
		left, right = b, a
	}
	return t.addNode(CritBitNode{crit: crit, left: left, right: right})
}

func (t *CritBitTree) insertAt(node, leaf, crit int) int {
	if node == critBitNone {
		return leaf
	}
	if t.nodes[node].leaf || crit < t.nodes[node].crit {
		return t.join(crit, node, leaf)
	}
	pos := t.nodes[node].crit
	if critBitAt(t.nodes[leaf].key, pos) {
		child := t.insertAt(t.nodes[node].right, leaf, crit)
		t.nodes[node].right = child
	} else {
		child := t.insertAt(t.nodes[node].left, leaf, crit)
		t.nodes[node].left = child
	}
	return node
}

func (t *CritBitTree) Put(key string, val int64) bool {
	if !critBitValidKey(key) {
		return false
	}
	leaf := t.addNode(CritBitNode{key: key, val: val, leaf: true})
	if t.root == critBitNone {
		t.root = leaf
		t.size++
		return true
	}
	found := t.root
	for !t.nodes[found].leaf {
		if critBitAt(key, t.nodes[found].crit) {
			found = t.nodes[found].right
		} else {
			found = t.nodes[found].left
		}
	}
	if t.nodes[found].key == key {
		t.nodes[found].val = val
		t.nodes = t.nodes[:len(t.nodes)-1]
		return true
	}
	crit := critBitFirstDiff(key, t.nodes[found].key)
	t.root = t.insertAt(t.root, leaf, crit)
	t.size++
	return true
}

func (t *CritBitTree) Get(key string) (int64, bool) {
	node := t.root
	if node == critBitNone {
		return 0, false
	}
	for !t.nodes[node].leaf {
		if critBitAt(key, t.nodes[node].crit) {
			node = t.nodes[node].right
		} else {
			node = t.nodes[node].left
		}
	}
	if t.nodes[node].key == key {
		return t.nodes[node].val, true
	}
	return 0, false
}

func (t *CritBitTree) WithPrefix(prefix string) []PrefixMatch {
	out := []PrefixMatch{}
	if t.root == critBitNone {
		return out
	}
	prefixBits := len(prefix) * 8
	var collect func(int)
	collect = func(n int) {
		if t.nodes[n].leaf {
			if critBitHasPrefix(t.nodes[n].key, prefix) {
				out = append(out, PrefixMatch{Key: t.nodes[n].key, Val: t.nodes[n].val})
			}
			return
		}
		collect(t.nodes[n].left)
		collect(t.nodes[n].right)
	}
	var walk func(int)
	walk = func(n int) {
		if t.nodes[n].leaf || t.nodes[n].crit >= prefixBits {
			collect(n)
			return
		}
		if critBitAt(prefix, t.nodes[n].crit) {
			walk(t.nodes[n].right)
		} else {
			walk(t.nodes[n].left)
		}
	}
	walk(t.root)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func (t *CritBitTree) Size() int {
	return t.size
}

var _ PrefixIndex = (*CritBitTree)(nil)
