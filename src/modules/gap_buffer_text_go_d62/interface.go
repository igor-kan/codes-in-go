package mod_gap_buffer_text_go_d62

type EditableText interface {
	Insert(text string)
	DeleteBack(n int) int
	MoveLeft(n int) int
	MoveRight(n int) int
	Cursor() int
	Len() int
	Text() string
}

type TaggedComponent interface {
	ModuleSlug() string
}
