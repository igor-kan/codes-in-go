package mod_huffman_prefix_codec_go_d64

import (
    "container/heap"
    "sort"
    "strings"
)

type huffmanNode struct {
    Weight int64
    Symbol byte
    Left   int
    Right  int
    Leaf   bool
    Order  int
}

type huffmanItem struct {
    Weight int64
    Order  int
    Node   int
}

type huffmanHeap []huffmanItem

func (h huffmanHeap) Len() int { return len(h) }
func (h huffmanHeap) Less(i, j int) bool {
    if h[i].Weight == h[j].Weight {
        return h[i].Order < h[j].Order
    }
    return h[i].Weight < h[j].Weight
}
func (h huffmanHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *huffmanHeap) Push(x interface{}) {
    *h = append(*h, x.(huffmanItem))
}
func (h *huffmanHeap) Pop() interface{} {
    old := *h
    n := len(old)
    item := old[n-1]
    *h = old[:n-1]
    return item
}

type HuffmanCodec struct {
    Codes map[byte]string
    Root  int
    Nodes []huffmanNode
}

func BuildHuffman(freqs map[byte]int64) (*HuffmanCodec, error) {
    symbols := make([]byte, 0, len(freqs))
    for s, f := range freqs {
        if f < 0 {
            return nil, ErrHuffmanInvalid
        }
        if f > 0 {
            symbols = append(symbols, s)
        }
    }
    if len(symbols) == 0 {
        return nil, ErrHuffmanEmpty
    }
    sort.Slice(symbols, func(i, j int) bool { return symbols[i] < symbols[j] })
    nodes := make([]huffmanNode, 0, 2*len(symbols))
    var pq huffmanHeap
    order := 0
    for _, s := range symbols {
        idx := len(nodes)
        nodes = append(nodes, huffmanNode{Weight: freqs[s], Symbol: s, Left: -1, Right: -1, Leaf: true, Order: order})
        heap.Push(&pq, huffmanItem{Weight: freqs[s], Order: order, Node: idx})
        order++
    }
    if len(symbols) == 1 {
        return &HuffmanCodec{Codes: map[byte]string{symbols[0]: "0"}, Root: 0, Nodes: nodes}, nil
    }
    for pq.Len() > 1 {
        a := heap.Pop(&pq).(huffmanItem)
        b := heap.Pop(&pq).(huffmanItem)
        idx := len(nodes)
        nodes = append(nodes, huffmanNode{Weight: a.Weight + b.Weight, Symbol: 0, Left: a.Node, Right: b.Node, Leaf: false, Order: order})
        heap.Push(&pq, huffmanItem{Weight: a.Weight + b.Weight, Order: order, Node: idx})
        order++
    }
    root := heap.Pop(&pq).(huffmanItem).Node
    codes := make(map[byte]string, len(symbols))
    type frame struct {
        Node int
        Bits string
    }
    stack := []frame{{Node: root, Bits: ""}}
    for len(stack) > 0 {
        fr := stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        nd := nodes[fr.Node]
        if nd.Leaf {
            codes[nd.Symbol] = fr.Bits
            continue
        }
        stack = append(stack, frame{Node: nd.Right, Bits: fr.Bits + "1"})
        stack = append(stack, frame{Node: nd.Left, Bits: fr.Bits + "0"})
    }
    return &HuffmanCodec{Codes: codes, Root: root, Nodes: nodes}, nil
}

func (c *HuffmanCodec) Encode(data []byte) (string, error) {
    if c == nil {
        return "", ErrHuffmanInvalid
    }
    var b strings.Builder
    for _, s := range data {
        code, ok := c.Codes[s]
        if !ok {
            return "", ErrHuffmanInvalid
        }
        b.WriteString(code)
    }
    return b.String(), nil
}

func (c *HuffmanCodec) Decode(bits string) ([]byte, error) {
    if c == nil || c.Root < 0 || c.Root >= len(c.Nodes) {
        return nil, ErrHuffmanInvalid
    }
    out := make([]byte, 0, len(bits))
    if c.Nodes[c.Root].Leaf {
        for i := 0; i < len(bits); i++ {
            if bits[i] != '0' {
                return nil, ErrHuffmanInvalid
            }
            out = append(out, c.Nodes[c.Root].Symbol)
        }
        return out, nil
    }
    node := c.Root
    for i := 0; i < len(bits); i++ {
        ch := bits[i]
        if ch != '0' && ch != '1' {
            return nil, ErrHuffmanInvalid
        }
        if ch == '0' {
            node = c.Nodes[node].Left
        } else {
            node = c.Nodes[node].Right
        }
        if node < 0 || node >= len(c.Nodes) {
            return nil, ErrHuffmanInvariant
        }
        nd := c.Nodes[node]
        if nd.Leaf {
            out = append(out, nd.Symbol)
            node = c.Root
        }
    }
    if node != c.Root {
        return nil, ErrHuffmanInvalid
    }
    return out, nil
}

func (c *HuffmanCodec) Table() []HuffmanCode {
    out := make([]HuffmanCode, 0, len(c.Codes))
    for s, code := range c.Codes {
        out = append(out, HuffmanCode{Symbol: s, Bits: code})
    }
    sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
    return out
}
