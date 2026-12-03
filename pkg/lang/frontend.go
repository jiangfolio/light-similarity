package lang

import "github.com/jiangbyte/light-similarity/pkg/tokenize"

// Frontend 可插拔语言前端：把源码变为统一结构 token 流。
type Frontend interface {
	Language() string
	Extensions() []string
	Tokenize(filename string, src []byte) ([]tokenize.Token, error)
}
