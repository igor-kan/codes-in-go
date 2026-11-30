package mod_rendezvous_hrw_hash_go_d63

import "sort"

const rendezvousSeed = uint64(0x9e3779b97f4a7c15)

func fnv64(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func rendezvousScore(key, node string) uint64 {
	keyHash := mix64(fnv64(key))
	nodeHash := mix64(fnv64(node) + rendezvousSeed)
	return mix64(keyHash ^ nodeHash)
}

type RendezvousRing struct {
	nodes []string
}

func NewRendezvousRing(nodes []string) (*RendezvousRing, error) {
	if len(nodes) == 0 {
		return nil, ErrRendezvousEmpty
	}
	seen := make(map[string]struct{}, len(nodes))
	for _, node := range nodes {
		if node == "" {
			return nil, ErrRendezvousInvalid
		}
		if _, dup := seen[node]; dup {
			return nil, ErrRendezvousInvalid
		}
		seen[node] = struct{}{}
	}
	return &RendezvousRing{nodes: append([]string(nil), nodes...)}, nil
}

func (r *RendezvousRing) Select(key string) RendezvousPick {
	if r == nil || len(r.nodes) == 0 {
		return RendezvousPick{}
	}
	best := RendezvousPick{}
	for _, node := range r.nodes {
		score := rendezvousScore(key, node)
		if !best.Found || score > best.Score || (score == best.Score && node < best.Node) {
			best = RendezvousPick{Node: node, Score: score, Found: true}
		}
	}
	return best
}

func (r *RendezvousRing) TopN(key string, n int) []RendezvousPick {
	if r == nil || n <= 0 {
		return nil
	}
	picks := make([]RendezvousPick, 0, len(r.nodes))
	for _, node := range r.nodes {
		picks = append(picks, RendezvousPick{Node: node, Score: rendezvousScore(key, node), Found: true})
	}
	sort.Slice(picks, func(i, j int) bool {
		if picks[i].Score == picks[j].Score {
			return picks[i].Node < picks[j].Node
		}
		return picks[i].Score > picks[j].Score
	})
	if n > len(picks) {
		n = len(picks)
	}
	return picks[:n]
}

func Placement(key string, ring *RendezvousRing, n int) PlacementReport {
	return PlacementReport{Key: key, Picks: ring.TopN(key, n)}
}
