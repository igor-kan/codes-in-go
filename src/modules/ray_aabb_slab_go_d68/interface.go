package mod_ray_aabb_slab_go_d68

type SlabIntersector interface {
	IntersectRayBox(origin Vec3, direction Vec3, boxMin Vec3, boxMax Vec3) RayHit
}

type TaggedComponent interface {
	ModuleSlug() string
}
