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
