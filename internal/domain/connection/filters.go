package connection

// ConnectionFilter 过滤条件。
type ConnectionFilter struct {
	Page   int
	Size   int
	Search string
	Device string
}
