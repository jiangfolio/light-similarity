package ingest

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

// fileEntry 压缩包/目录收集到的源文件。
type fileEntry struct {
	Path    string // 相对路径，用 /
	Content []byte
}

// groupEntries 顶层目录=提交；无顶层目录则扁平每文件一份提交。
func groupEntries(entries []fileEntry, opt Options) ([]compare.SubmissionInput, error) {
	opt = opt.withDefaults()
	if len(entries) == 0 {
		return nil, fmt.Errorf("no source files found")
	}

	hasTopDir := false
	for _, e := range entries {
		if strings.Contains(e.Path, "/") {
			hasTopDir = true
			break
		}
	}

	type bucket struct {
		id    string
		files []compare.FileInput
	}
	buckets := make(map[string]*bucket)
	order := make([]string, 0)

	add := func(id, path string, content []byte) error {
		b, ok := buckets[id]
		if !ok {
			if len(buckets) >= opt.MaxSubmissions {
				return fmt.Errorf("too many submissions: max %d", opt.MaxSubmissions)
			}
			b = &bucket{id: id}
			buckets[id] = b
			order = append(order, id)
		}
		if len(b.files) >= opt.MaxFilesPerSubmission {
			return fmt.Errorf("submission %s: too many files (max %d)", id, opt.MaxFilesPerSubmission)
		}
		b.files = append(b.files, compare.FileInput{Path: path, Content: content})
		return nil
	}

	for _, e := range entries {
		if len(e.Content) > opt.MaxSourceBytes {
			return nil, fmt.Errorf("file too large: %s (%d > %d)", e.Path, len(e.Content), opt.MaxSourceBytes)
		}
		if !isSourceFile(e.Path, opt.Language) {
			continue
		}
		if hasTopDir {
			parts := strings.SplitN(e.Path, "/", 2)
			if len(parts) < 2 {
				// 有顶层目录布局时，忽略根下散落文件
				continue
			}
			if err := add(parts[0], e.Path, e.Content); err != nil {
				return nil, err
			}
		} else {
			if err := add(e.Path, e.Path, e.Content); err != nil {
				return nil, err
			}
		}
	}

	if len(order) == 0 {
		return nil, fmt.Errorf("no source files matched language filter")
	}
	sort.Strings(order)
	out := make([]compare.SubmissionInput, 0, len(order))
	for _, id := range order {
		b := buckets[id]
		out = append(out, compare.SubmissionInput{ID: b.id, Files: b.files})
	}
	if len(out) > opt.MaxSubmissions {
		return nil, fmt.Errorf("too many submissions: max %d", opt.MaxSubmissions)
	}
	return out, nil
}
