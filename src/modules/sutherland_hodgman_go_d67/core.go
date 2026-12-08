package mod_sutherland_hodgman_go_d67

func shIntersect(p, q PolyPoint, a, b, c float64) PolyPoint {
	denom := a*(q.X-p.X) + b*(q.Y-p.Y)
	if denom == 0 {
		return p
	}
	t := (c - (a*p.X + b*p.Y)) / denom
	return PolyPoint{X: p.X + t*(q.X-p.X), Y: p.Y + t*(q.Y-p.Y)}
}

func shClipAgainst(poly []PolyPoint, a, b, c float64) []PolyPoint {
	if len(poly) == 0 {
		return nil
	}
	out := make([]PolyPoint, 0, len(poly)+4)
	prev := poly[len(poly)-1]
	prevInside := a*prev.X+b*prev.Y <= c
	for _, cur := range poly {
		curInside := a*cur.X+b*cur.Y <= c
		if curInside {
			if !prevInside {
				out = append(out, shIntersect(prev, cur, a, b, c))
			}
			out = append(out, cur)
		} else if prevInside {
			out = append(out, shIntersect(prev, cur, a, b, c))
		}
		prev = cur
		prevInside = curInside
	}
	return out
}

func ClipPolygon(polygon []PolyPoint, xmin float64, ymin float64, xmax float64, ymax float64) PolyResult {
	if len(polygon) == 0 || xmin > xmax || ymin > ymax {
		return PolyResult{Vertices: []PolyPoint{}, Inside: false}
	}
	current := make([]PolyPoint, len(polygon))
	copy(current, polygon)
	planes := [4][3]float64{
		{-1, 0, -xmin},
		{1, 0, xmax},
		{0, -1, -ymin},
		{0, 1, ymax},
	}
	for _, plane := range planes {
		current = shClipAgainst(current, plane[0], plane[1], plane[2])
		if len(current) == 0 {
			return PolyResult{Vertices: []PolyPoint{}, Inside: false}
		}
	}
	return PolyResult{Vertices: current, Inside: true}
}
