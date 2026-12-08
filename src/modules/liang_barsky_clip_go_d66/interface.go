package mod_liang_barsky_clip_go_d66

type LineClipper interface {
    Clip(xmin, ymin, xmax, ymax float64, start, end ClipPoint) (ClipSegment, bool)
}

type TaggedComponent interface {
	ModuleSlug() string
}
