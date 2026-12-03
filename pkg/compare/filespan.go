package compare

import "github.com/jiangbyte/light-similarity/pkg/tokenize"

// FileMeta 提交内单文件元数据（含源码正文，供业务前端展示）。
type FileMeta struct {
	Path    string `json:"path"`
	Bytes   int    `json:"bytes"`
	Content string `json:"content,omitempty"`
}

// FileSpan 合并 token 流中单文件的半开区间 [Start, End)。
type FileSpan struct {
	Path  string
	Start int
	End   int
}

// SubmissionMeta 提交级文件清单（写入 manifest）。
type SubmissionMeta struct {
	ID    string     `json:"id"`
	Files []FileMeta `json:"files"`
}

// FilePaths 提取 path 列表。
func FilePaths(files []FileMeta) []string {
	out := make([]string, len(files))
	for i, f := range files {
		out[i] = f.Path
	}
	return out
}

// RemapMatch 将全局 token 下标映射为文件内下标 + 源码行/列；跨文件或缺行号则返回 false。
func RemapMatch(m Match, aTokens, bTokens []tokenize.Token, aSpans, bSpans []FileSpan) (Match, bool) {
	// 1. 两侧区间须完全落在各自某一个文件 span 内
	as, okA := spanContaining(aSpans, m.AStart, m.AEnd)
	bs, okB := spanContaining(bSpans, m.BStart, m.BEnd)
	if !okA || !okB {
		return Match{}, false
	}
	// 2. 用全局下标取首/末 token 的行列；Line<=0 视为无效
	aFirst, aLast, ok := endpointTokens(aTokens, m.AStart, m.AEnd)
	if !ok {
		return Match{}, false
	}
	bFirst, bLast, ok := endpointTokens(bTokens, m.BStart, m.BEnd)
	if !ok {
		return Match{}, false
	}
	// 3. 转为文件内下标并带上 path / 行列
	return Match{
		AFile:      as.Path,
		BFile:      bs.Path,
		AStart:     m.AStart - as.Start,
		AEnd:       m.AEnd - as.Start,
		BStart:     m.BStart - bs.Start,
		BEnd:       m.BEnd - bs.Start,
		Length:     m.Length,
		AStartLine: aFirst.Line,
		AEndLine:   aLast.Line,
		AStartCol:  aFirst.Column,
		AEndCol:    aLast.Column,
		BStartLine: bFirst.Line,
		BEndLine:   bLast.Line,
		BStartCol:  bFirst.Column,
		BEndCol:    bLast.Column,
	}, true
}

// RemapMatches 批量映射；无法映射的 tile 丢弃。
func RemapMatches(ms []Match, aTokens, bTokens []tokenize.Token, aSpans, bSpans []FileSpan) []Match {
	if len(ms) == 0 {
		return nil
	}
	out := make([]Match, 0, len(ms))
	for _, m := range ms {
		rm, ok := RemapMatch(m, aTokens, bTokens, aSpans, bSpans)
		if ok {
			out = append(out, rm)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func spanContaining(spans []FileSpan, start, end int) (FileSpan, bool) {
	for _, s := range spans {
		if start >= s.Start && end <= s.End && start < end {
			return s, true
		}
	}
	return FileSpan{}, false
}

// endpointTokens 取半开区间 [start,end) 的首末 token；越界或 Line<=0 失败。
func endpointTokens(toks []tokenize.Token, start, end int) (first, last tokenize.Token, ok bool) {
	if start < 0 || end <= start || end > len(toks) {
		return tokenize.Token{}, tokenize.Token{}, false
	}
	first, last = toks[start], toks[end-1]
	if first.Line <= 0 || last.Line <= 0 {
		return tokenize.Token{}, tokenize.Token{}, false
	}
	return first, last, true
}
