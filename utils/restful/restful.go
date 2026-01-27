package restful

type Code int

const (
	Success Code = iota
	Fail
)

type Restful[T any] struct {
	Code Code   `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

type Pagination[T any] struct {
	Total int64 `json:"total"`
	Items []T   `json:"items"`
}
