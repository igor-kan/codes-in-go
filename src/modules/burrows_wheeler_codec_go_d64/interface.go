package mod_burrows_wheeler_codec_go_d64

type BWTTransformer interface {
    Forward(data []byte) (BWTPayload, error)
}

type TaggedComponent interface {
	ModuleSlug() string
}
