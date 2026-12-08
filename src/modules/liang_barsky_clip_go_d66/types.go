package mod_liang_barsky_clip_go_d66

type ClipPoint struct {
    X float64
    Y float64
}

type ClipSegment struct {
    Start ClipPoint
    End   ClipPoint
}

type ModuleMeta struct {
	Slug    string
	Version int
}
