package lang

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

// Registry 语言前端注册表；按 language 名或文件后缀解析。
type Registry struct {
	mu   sync.RWMutex
	byLang map[string]Frontend
	byExt  map[string]Frontend
}

// NewRegistry 空注册表。
func NewRegistry() *Registry {
	return &Registry{
		byLang: make(map[string]Frontend),
		byExt:  make(map[string]Frontend),
	}
}

// Register 注册前端；重复 language 覆盖。
func (r *Registry) Register(f Frontend) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lang := strings.ToLower(strings.TrimSpace(f.Language()))
	r.byLang[lang] = f
	for _, ext := range f.Extensions() {
		e := strings.ToLower(ext)
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		r.byExt[e] = f
	}
}

// Get 按语言名查找。
func (r *Registry) Get(language string) (Frontend, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.byLang[strings.ToLower(strings.TrimSpace(language))]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	return f, nil
}

// Resolve 优先 language，否则按 filename 后缀推断。
func (r *Registry) Resolve(language, filename string) (Frontend, error) {
	if strings.TrimSpace(language) != "" {
		return r.Get(language)
	}
	ext := strings.ToLower(filepath.Ext(filename))
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.byExt[ext]
	if !ok {
		return nil, fmt.Errorf("cannot infer language from %q", filename)
	}
	return f, nil
}

// Languages 已注册语言列表。
func (r *Registry) Languages() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.byLang))
	for k := range r.byLang {
		out = append(out, k)
	}
	return out
}

// Default 内置 C/C++/Java/Python/Go 注册表。
func Default() *Registry {
	r := NewRegistry()
	MustRegisterDefaults(r)
	return r
}
