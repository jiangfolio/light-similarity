package ingest

import "path/filepath"

// Options 目录 / 压缩包摄入限制与过滤。
type Options struct {
	Language             string // 非空时按语言扩展过滤；空则用内置扩展表
	MaxSourceBytes       int    // 单文件上限
	MaxArchiveBytes      int    // 压缩包解压后总字节上限
	MaxSubmissions       int
	MaxFilesPerSubmission int
	MaxEntries           int // 压缩包内文件条目上限
}

func (o *Options) withDefaults() Options {
	out := *o
	if out.MaxSourceBytes <= 0 {
		out.MaxSourceBytes = 1 << 20
	}
	if out.MaxArchiveBytes <= 0 {
		out.MaxArchiveBytes = 64 << 20
	}
	if out.MaxSubmissions <= 0 {
		out.MaxSubmissions = 5000
	}
	if out.MaxFilesPerSubmission <= 0 {
		out.MaxFilesPerSubmission = 64
	}
	if out.MaxEntries <= 0 {
		out.MaxEntries = 20000
	}
	return out
}

func isSourceFile(path, language string) bool {
	ext := filepath.Ext(path)
	if language != "" {
		switch language {
		case "java":
			return ext == ".java"
		case "python":
			return ext == ".py"
		case "go":
			return ext == ".go"
		case "c":
			return ext == ".c" || ext == ".h"
		case "cpp":
			return ext == ".cpp" || ext == ".cc" || ext == ".cxx" || ext == ".hpp" || ext == ".hh" || ext == ".h"
		}
	}
	switch ext {
	case ".java", ".py", ".go", ".c", ".h", ".cpp", ".cc", ".cxx", ".hpp", ".hh":
		return true
	}
	return false
}

func shouldIgnoreName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return true
	}
	if name[0] == '.' {
		return true
	}
	switch name {
	case "__MACOSX", ".DS_Store", "Thumbs.db":
		return true
	}
	return false
}
