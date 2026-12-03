package types

// HealthResp 健康检查。
type HealthResp struct {
	Status    string   `json:"status"`
	Languages []string `json:"languages"`
}

// FileContent 单文件内容。
type FileContent struct {
	Path    string `json:"path,optional"`
	Content string `json:"content"`
}

// SubmissionIn 一份提交。
type SubmissionIn struct {
	Id    string        `json:"id"`
	Files []FileContent `json:"files"`
}

// CompareParams 可逐任务覆盖的比对参数（缺省走代码默认）。
type CompareParams struct {
	Language          string   `json:"language,optional"`
	MinMatch          int      `json:"min_match,optional"`
	Threshold         float64  `json:"threshold,optional"`
	TopK              int      `json:"top_k,optional"`
	Workers           int      `json:"workers,optional"`
	TokenizeWorkers   int      `json:"tokenize_workers,optional"`
	NGramSize         int      `json:"ngram_size,optional"`
	MaxCandidatePairs int      `json:"max_candidate_pairs,optional"`
	MaxMatches        int      `json:"max_matches,optional"`
	EnableLSH         *bool    `json:"enable_lsh,optional"`
	OmitMatches       *bool    `json:"omit_matches,optional"`
}

// CompareReq 两两或小批量同步比对。
type CompareReq struct {
	CompareParams
	Submissions []SubmissionIn `json:"submissions"`
}

// CompareResp 同步比对摘要（明细见 pairs_file）。
type CompareResp struct {
	RunId           string  `json:"run_id"`
	Status          string  `json:"status"`
	PairCount       int     `json:"pair_count"`
	ParseErrorCount int     `json:"parse_error_count"`
	MaxSimilarity   float64 `json:"max_similarity"`
	OutputDir       string  `json:"output_dir"`
	PairsFile       string  `json:"pairs_file"`
	ManifestFile    string  `json:"manifest_file"`
	ParseErrorsFile string  `json:"parse_errors_file,optional"`
}

// JobSubmitReq 异步批量任务；submissions 与 source_dir 二选一。
type JobSubmitReq struct {
	CompareParams
	Submissions []SubmissionIn `json:"submissions,optional"`
	SourceDir   string         `json:"source_dir,optional"`
}

// JobSubmitResp 任务受理。
type JobSubmitResp struct {
	Id     string `json:"id"`
	Status string `json:"status"`
}

// JobGetReq 查询任务。
type JobGetReq struct {
	Id string `path:"id"`
}

// JobGetResp 任务状态与落盘摘要。
type JobGetResp struct {
	Id              string  `json:"id"`
	Status          string  `json:"status"`
	Phase           string  `json:"phase,optional"`
	SubmissionTotal int     `json:"submission_total,optional"`
	SubmissionDone  int     `json:"submission_done,optional"`
	PairTotal       int     `json:"pair_total,optional"`
	PairDone        int     `json:"pair_done,optional"`
	PairCount       int     `json:"pair_count,optional"`
	ParseErrorCount int     `json:"parse_error_count,optional"`
	MaxSimilarity   float64 `json:"max_similarity,optional"`
	OutputDir       string  `json:"output_dir,optional"`
	PairsFile       string  `json:"pairs_file,optional"`
	ManifestFile    string  `json:"manifest_file,optional"`
	ParseErrorsFile string  `json:"parse_errors_file,optional"`
	Error           string  `json:"error,optional"`
	CreatedAt       int64   `json:"created_at"`
	UpdatedAt       int64   `json:"updated_at"`
}

// ResultGetReq 下载落盘明细。
type ResultGetReq struct {
	RunId string `path:"run_id"`
	File  string `form:"file,optional"` // pairs|manifest|parse_errors
}
