package mod_liang_barsky_clip_go_d66

func LiangBarskyClip(xmin, ymin, xmax, ymax float64, p0, p1 ClipPoint) (ClipSegment, bool) {
    if xmin > xmax || ymin > ymax {
        return ClipSegment{}, false
    }
    dx := p1.X - p0.X
    dy := p1.Y - p0.Y
    p := [4]float64{-dx, dx, -dy, dy}
    q := [4]float64{p0.X - xmin, xmax - p0.X, p0.Y - ymin, ymax - p0.Y}
    t0 := 0.0
    t1 := 1.0
    for i := 0; i < 4; i++ {
        if p[i] == 0 {
            if q[i] < 0 {
                return ClipSegment{}, false
            }
            continue
        }
        r := q[i] / p[i]
        if p[i] < 0 {
            if r > t1 {
                return ClipSegment{}, false
            }
            if r > t0 {
                t0 = r
            }
        } else {
            if r < t0 {
                return ClipSegment{}, false
            }
            if r < t1 {
                t1 = r
            }
        }
    }
    return ClipSegment{
        Start: ClipPoint{X: p0.X + t0*dx, Y: p0.Y + t0*dy},
        End:   ClipPoint{X: p0.X + t1*dx, Y: p0.Y + t1*dy},
    }, true
}
