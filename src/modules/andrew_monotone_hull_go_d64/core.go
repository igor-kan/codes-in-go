package mod_andrew_monotone_hull_go_d64

import "sort"

func crossProduct(o, a, b HullPoint) int64 {
    return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
}

func ConvexHull(points []HullPoint) []HullPoint {
    if len(points) == 0 {
        return nil
    }
    pts := append([]HullPoint(nil), points...)
    sort.Slice(pts, func(i, j int) bool {
        if pts[i].X == pts[j].X {
            return pts[i].Y < pts[j].Y
        }
        return pts[i].X < pts[j].X
    })
    unique := make([]HullPoint, 0, len(pts))
    for _, p := range pts {
        if len(unique) == 0 || unique[len(unique)-1] != p {
            unique = append(unique, p)
        }
    }
    if len(unique) <= 2 {
        return unique
    }
    lower := make([]HullPoint, 0, len(unique))
    for _, p := range unique {
        for len(lower) >= 2 && crossProduct(lower[len(lower)-2], lower[len(lower)-1], p) <= 0 {
            lower = lower[:len(lower)-1]
        }
        lower = append(lower, p)
    }
    upper := make([]HullPoint, 0, len(unique))
    for i := len(unique) - 1; i >= 0; i-- {
        p := unique[i]
        for len(upper) >= 2 && crossProduct(upper[len(upper)-2], upper[len(upper)-1], p) <= 0 {
            upper = upper[:len(upper)-1]
        }
        upper = append(upper, p)
    }
    hull := make([]HullPoint, 0, len(lower)+len(upper)-2)
    hull = append(hull, lower[:len(lower)-1]...)
    hull = append(hull, upper[:len(upper)-1]...)
    return hull
}

func HullDoubleArea(hull []HullPoint) int64 {
    if len(hull) < 3 {
        return 0
    }
    var sum int64
    for i := range hull {
        j := (i + 1) % len(hull)
        sum += hull[i].X*hull[j].Y - hull[j].X*hull[i].Y
    }
    if sum < 0 {
        sum = -sum
    }
    return sum
}
