package ingest

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// cleanEntryPath 规范化压缩包内路径，拒绝 Zip Slip / 绝对路径。
func cleanEntryPath(name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "./")
	if name == "" || strings.HasSuffix(name, "/") {
		return "", fmt.Errorf("skip directory entry")
	}
	if path.IsAbs(name) || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("absolute path rejected: %s", name)
	}
	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("path escapes archive: %s", name)
	}
	parts := strings.Split(cleaned, "/")
	for _, p := range parts {
		if shouldIgnoreName(p) {
			return "", fmt.Errorf("ignored path component: %s", name)
		}
	}
	return cleaned, nil
}

// ResolveUnderRoot 将相对 source_dir 解析到 root 下，禁止逃逸。
func ResolveUnderRoot(root, rel string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return "", fmt.Errorf("empty source_dir")
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("source_dir must be relative")
	}
	joined := filepath.Clean(filepath.Join(rootAbs, rel))
	relToRoot, err := filepath.Rel(rootAbs, joined)
	if err != nil || strings.HasPrefix(relToRoot, "..") {
		return "", fmt.Errorf("source_dir escapes SubmissionRoot")
	}
	return joined, nil
}
