package mod_euler_partition_go_d66

type PartitionCounter interface {
    Count(n int) int64
    DistinctCount(n int) int64
    Table(n int) PartitionTable
}

type TaggedComponent interface {
	ModuleSlug() string
}
