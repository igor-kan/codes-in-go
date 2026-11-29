package mod_tdigest_quantile_go_d62

import (
	"math"
	"sort"
)

type TDigest struct {
	compression float64
	centroids   []Centroid
	count       int64
	min         float64
	max         float64
}

func NewTDigest(compression float64) *TDigest {
	if compression < 10 {
		compression = 10
	}
	return &TDigest{compression: compression}
}

func (d *TDigest) Add(x float64) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return
	}
	if d.count == 0 {
		d.min, d.max = x, x
	} else {
		if x < d.min {
			d.min = x
		}
		if x > d.max {
			d.max = x
		}
	}
	d.centroids = append(d.centroids, Centroid{Mean: x, Weight: 1})
	d.count++
	if len(d.centroids) > int(4*d.compression)+16 {
		d.Compress()
	}
}

func (d *TDigest) scale(q float64) float64 {
	if q <= 0 {
		return 0
	}
	if q >= 1 {
		return d.compression
	}
	return d.compression * (math.Asin(2*q-1)/math.Pi + 0.5)
}

func (d *TDigest) Compress() {
	if len(d.centroids) < 2 {
		return
	}
	sort.Slice(d.centroids, func(i, j int) bool { return d.centroids[i].Mean < d.centroids[j].Mean })
	out := make([]Centroid, 0, len(d.centroids))
	total := float64(d.count)
	accum := 0.0
	i := 0
	for i < len(d.centroids) {
		cur := d.centroids[i]
		kStart := d.scale(accum / total)
		accum += cur.Weight
		i++
		for i < len(d.centroids) {
			next := d.centroids[i]
			if d.scale((accum+next.Weight)/total)-kStart > 1 {
				break
			}
			w := cur.Weight + next.Weight
			cur.Mean = (cur.Mean*cur.Weight + next.Mean*next.Weight) / w
			cur.Weight = w
			accum += next.Weight
			i++
		}
		out = append(out, cur)
	}
	d.centroids = out
}

func (d *TDigest) Merge(other *TDigest) {
	if other == nil || other.count == 0 {
		return
	}
	if d.count == 0 {
		d.min, d.max = other.min, other.max
	} else {
		if other.min < d.min {
			d.min = other.min
		}
		if other.max > d.max {
			d.max = other.max
		}
	}
	d.centroids = append(d.centroids, other.centroids...)
	d.count += other.count
	d.Compress()
}

func (d *TDigest) Quantile(q float64) float64 {
	if d.count == 0 {
		return math.NaN()
	}
	if q <= 0 {
		return d.min
	}
	if q >= 1 {
		return d.max
	}
	if len(d.centroids) == 1 {
		return d.centroids[0].Mean
	}
	centers := make([]float64, len(d.centroids))
	cum := 0.0
	total := float64(d.count)
	for i, c := range d.centroids {
		centers[i] = (cum + c.Weight/2) / total
		cum += c.Weight
	}
	if q <= centers[0] {
		t := q / centers[0]
		return d.min + (d.centroids[0].Mean-d.min)*t
	}
	last := len(centers) - 1
	if q >= centers[last] {
		t := (q - centers[last]) / (1 - centers[last])
		return d.centroids[last].Mean + (d.max-d.centroids[last].Mean)*t
	}
	for i := 0; i < last; i++ {
		if q >= centers[i] && q <= centers[i+1] {
			span := centers[i+1] - centers[i]
			if span <= 0 {
				return (d.centroids[i].Mean + d.centroids[i+1].Mean) / 2
			}
			t := (q - centers[i]) / span
			return d.centroids[i].Mean + (d.centroids[i+1].Mean-d.centroids[i].Mean)*t
		}
	}
	return d.max
}

func (d *TDigest) Count() int64 { return d.count }

func (d *TDigest) Min() float64 { return d.min }

func (d *TDigest) Max() float64 { return d.max }

func (d *TDigest) Summary() DigestSummary {
	return DigestSummary{Count: d.count, Min: d.min, Max: d.max, Bins: len(d.centroids)}
}

var _ DigestSketch = (*TDigest)(nil)
