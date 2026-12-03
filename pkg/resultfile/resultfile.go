package resultfile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

const (
	FilePairs       = "pairs.jsonl"
	FileManifest    = "manifest.json"
	FileParseErrors = "parse_errors.jsonl"
)

// ParamsSnapshot 写入 manifest 的比对参数快照。
type ParamsSnapshot struct {
	Language          string  `json:"language,omitempty"`
	MinMatch          int     `json:"min_match,omitempty"`
	Threshold         float64 `json:"threshold,omitempty"`
	TopK              int     `json:"top_k,omitempty"`
	OmitMatches       bool    `json:"omit_matches"`
	MaxMatches        int     `json:"max_matches,omitempty"`
	EnableLSH         bool    `json:"enable_lsh"`
	NGramSize         int     `json:"ngram_size,omitempty"`
	MaxCandidatePairs int     `json:"max_candidate_pairs,omitempty"`
}

// Manifest 一次运行元信息。
type Manifest struct {
	RunID           string                   `json:"run_id"`
	CreatedAt       int64                    `json:"created_at"`
	Language        string                   `json:"language,omitempty"`
	Params          ParamsSnapshot           `json:"params"`
	Submissions     []compare.SubmissionMeta `json:"submissions"`
	PairCount       int                      `json:"pair_count"`
	ParseErrorCount int                      `json:"parse_error_count"`
	MaxSimilarity   float64                  `json:"max_similarity"`
}

// Summary 协议侧摘要（不含 pairs 明细）。
type Summary struct {
	RunID           string  `json:"run_id"`
	PairCount       int     `json:"pair_count"`
	ParseErrorCount int     `json:"parse_error_count"`
	MaxSimilarity   float64 `json:"max_similarity"`
	OutputDir       string  `json:"output_dir"`
	PairsFile       string  `json:"pairs_file"`
	ManifestFile    string  `json:"manifest_file"`
	ParseErrorsFile string  `json:"parse_errors_file,omitempty"`
}

// Store 结果落盘根。
type Store struct {
	Root string
}

// New 创建 Store；root 空则用 ./outputs。
func New(root string) *Store {
	root = strings.TrimSpace(root)
	if root == "" {
		root = "outputs"
	}
	return &Store{Root: root}
}

// Write 将引擎结果写入 {Root}/{runID}/，返回摘要。
func (s *Store) Write(runID string, res compare.EngineResult, opt compare.EngineOptions) (Summary, error) {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return Summary{}, fmt.Errorf("run_id 为空")
	}
	if err := validatePairs(res.Pairs); err != nil {
		return Summary{}, err
	}

	absDir, err := safeJoin(s.Root, runID)
	if err != nil {
		return Summary{}, err
	}
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return Summary{}, fmt.Errorf("创建输出目录失败: %w", err)
	}

	maxSim := 0.0
	for _, p := range res.Pairs {
		if p.Similarity > maxSim {
			maxSim = p.Similarity
		}
	}

	// 1. pairs.jsonl
	pairsRel := filepath.ToSlash(filepath.Join(runID, FilePairs))
	if err := writeJSONL(filepath.Join(absDir, FilePairs), res.Pairs); err != nil {
		return Summary{}, err
	}

	// 2. parse_errors.jsonl（有错才写）
	parseRel := ""
	if len(res.ParseErrors) > 0 {
		parseRel = filepath.ToSlash(filepath.Join(runID, FileParseErrors))
		if err := writeJSONL(filepath.Join(absDir, FileParseErrors), res.ParseErrors); err != nil {
			return Summary{}, err
		}
	}

	// 3. manifest.json
	man := Manifest{
		RunID:     runID,
		CreatedAt: time.Now().Unix(),
		Language:  opt.Language,
		Params: ParamsSnapshot{
			Language:          opt.Language,
			MinMatch:          opt.MinMatch,
			Threshold:         opt.Threshold,
			TopK:              opt.TopK,
			OmitMatches:       opt.OmitMatches,
			MaxMatches:        opt.MaxMatches,
			EnableLSH:         opt.EnableLSH,
			NGramSize:         opt.NGramSize,
			MaxCandidatePairs: opt.MaxCandidatePairs,
		},
		Submissions:     res.Submissions,
		PairCount:       len(res.Pairs),
		ParseErrorCount: len(res.ParseErrors),
		MaxSimilarity:   maxSim,
	}
	manPath := filepath.Join(absDir, FileManifest)
	raw, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return Summary{}, err
	}
	if err := os.WriteFile(manPath, append(raw, '\n'), 0o644); err != nil {
		return Summary{}, fmt.Errorf("写入 manifest 失败: %w", err)
	}

	return Summary{
		RunID:           runID,
		PairCount:       len(res.Pairs),
		ParseErrorCount: len(res.ParseErrors),
		MaxSimilarity:   maxSim,
		OutputDir:       runID,
		PairsFile:       pairsRel,
		ManifestFile:    filepath.ToSlash(filepath.Join(runID, FileManifest)),
		ParseErrorsFile: parseRel,
	}, nil
}

// AbsPath 解析相对 OutputRoot 的安全绝对路径。
func (s *Store) AbsPath(rel string) (string, error) {
	return safeJoin(s.Root, rel)
}

// Open 打开结果目录内文件（pairs|manifest|parse_errors）。
func (s *Store) Open(runID, which string) (*os.File, string, error) {
	name := ""
	switch which {
	case "", "pairs":
		name = FilePairs
	case "manifest":
		name = FileManifest
	case "parse_errors":
		name = FileParseErrors
	default:
		return nil, "", fmt.Errorf("未知文件类型: %s", which)
	}
	abs, err := safeJoin(s.Root, runID, name)
	if err != nil {
		return nil, "", err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, "", err
	}
	return f, name, nil
}

// RemoveRun 删除整个 run 目录。
func (s *Store) RemoveRun(runID string) error {
	abs, err := safeJoin(s.Root, runID)
	if err != nil {
		return err
	}
	return os.RemoveAll(abs)
}

func validatePairs(pairs []compare.PairResult) error {
	for i, p := range pairs {
		if strings.TrimSpace(p.A) == "" || strings.TrimSpace(p.B) == "" {
			return fmt.Errorf("pairs[%d] 缺少提交 id", i)
		}
		if len(p.AFiles) == 0 || len(p.BFiles) == 0 {
			return fmt.Errorf("pairs[%d] 缺少 a_files/b_files", i)
		}
		for j, m := range p.Matches {
			if strings.TrimSpace(m.AFile) == "" || strings.TrimSpace(m.BFile) == "" {
				return fmt.Errorf("pairs[%d].matches[%d] 缺少 a_file/b_file", i, j)
			}
			if m.AStartLine < 1 || m.AEndLine < 1 || m.BStartLine < 1 || m.BEndLine < 1 {
				return fmt.Errorf("pairs[%d].matches[%d] 缺少源码行号", i, j)
			}
		}
	}
	return nil
}

func writeJSONL[T any](path string, rows []T) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建 %s 失败: %w", filepath.Base(path), err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			return fmt.Errorf("写入 %s 失败: %w", filepath.Base(path), err)
		}
	}
	return nil
}

// safeJoin 将 root 与相对段拼接，禁止 .. 逃逸。
func safeJoin(root string, parts ...string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	joined := absRoot
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		clean := filepath.Clean(p)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || filepath.IsAbs(clean) {
			return "", fmt.Errorf("非法路径")
		}
		joined = filepath.Join(joined, clean)
	}
	rel, err := filepath.Rel(absRoot, joined)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("非法路径")
	}
	return joined, nil
}
