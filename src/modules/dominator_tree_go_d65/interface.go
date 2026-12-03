package mod_dominator_tree_go_d65

type DominatorEngine interface {
    Analyze(nodes int, edges []DomEdge) DomInfo
}

type TaggedComponent interface {
	ModuleSlug() string
}
