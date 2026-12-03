package lang

import (
	"github.com/jiangbyte/light-similarity/pkg/lang/c"
	"github.com/jiangbyte/light-similarity/pkg/lang/cpp"
	"github.com/jiangbyte/light-similarity/pkg/lang/golang"
	"github.com/jiangbyte/light-similarity/pkg/lang/java"
	"github.com/jiangbyte/light-similarity/pkg/lang/python"
)

// MustRegisterDefaults 注册首版内置语言前端。
func MustRegisterDefaults(r *Registry) {
	r.Register(java.Frontend{})
	r.Register(python.Frontend{})
	r.Register(golang.Frontend{})
	r.Register(c.Frontend{})
	r.Register(cpp.Frontend{})
}
