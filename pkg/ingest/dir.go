package ingest

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

// LoadDir 从目录加载提交：有子目录则每子目录一份；否则扁平每源文件一份。
func LoadDir(root string, opt Options) ([]compare.SubmissionInput, error) {
	opt = opt.withDefaults()
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	hasSubdir := false
	for _, e := range entries {
		if e.IsDir() && !shouldIgnoreName(e.Name()) {
			hasSubdir = true
			break
		}
	}

	var files []fileEntry
	if hasSubdir {
		for _, e := range entries {
			if !e.IsDir() || shouldIgnoreName(e.Name()) {
				continue
			}
			subRoot := filepath.Join(root, e.Name())
			err := filepath.Walk(subRoot, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.IsDir() {
					if shouldIgnoreName(info.Name()) && path != subRoot {
						return filepath.SkipDir
					}
					return nil
				}
				if shouldIgnoreName(info.Name()) {
					return nil
				}
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				rel = filepath.ToSlash(rel)
				if !isSourceFile(rel, opt.Language) {
					return nil
				}
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				files = append(files, fileEntry{Path: rel, Content: b})
				return nil
			})
			if err != nil {
				return nil, err
			}
		}
	} else {
		for _, e := range entries {
			if e.IsDir() || shouldIgnoreName(e.Name()) {
				continue
			}
			p := filepath.Join(root, e.Name())
			if !isSourceFile(e.Name(), opt.Language) {
				continue
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			files = append(files, fileEntry{Path: e.Name(), Content: b})
		}
	}

	out, err := groupEntries(files, opt)
	if err != nil {
		return nil, err
	}
	if len(out) < 2 {
		return nil, fmt.Errorf("need at least 2 submissions, got %d", len(out))
	}
	return out, nil
}
