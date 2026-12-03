package mod_bron_kerbosch_cliques_go_d65

type CliqueEnumerator interface {
    Enumerate(nodes int, edges []BKEdge) CliqueReport
}

type TaggedComponent interface {
	ModuleSlug() string
}
