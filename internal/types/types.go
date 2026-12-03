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

// CompareParams 可逐任务覆盖的比对参数（缺省走 yaml）。
type CompareParams struct {
	Language          string   `json:"language,optional"`
	MinMatch          int      `json:"min_match,optional"`
	Threshold         float64  `json:"threshold,optional"`
	TopK              int      `json:"top_k,optional"`
	Workers           int      `json:"workers,optional"`            // GST 并发；>0 覆盖 MaxConcurrent
	TokenizeWorkers   int      `json:"tokenize_workers,optional"`   // >0 覆盖；0 复用 workers/配置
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

// MatchSpan 匹配片段（token 下标）。
type MatchSpan struct {
	AStart int `json:"a_start"`
	AEnd   int `json:"a_end"`
	BStart int `json:"b_start"`
	BEnd   int `json:"b_end"`
	Length int `json:"length"`
}

// PairOut 一对结果。
type PairOut struct {
	A          string      `json:"a"`
	B          string      `json:"b"`
	Similarity float64     `json:"similarity"`
	Matches    []MatchSpan `json:"matches,omitempty"`
}

// ParseErrorOut 单文件解析失败。
type ParseErrorOut struct {
	Submission string `json:"submission"`
	File       string `json:"file"`
	Error      string `json:"error"`
}

// CompareResp 比对响应。
type CompareResp struct {
	Pairs       []PairOut       `json:"pairs"`
	ParseErrors []ParseErrorOut `json:"parse_errors,omitempty"`
}

// JobSubmitReq 异步批量任务；submissions 与 source_dir 二选一。
type JobSubmitReq struct {
	CompareParams
	Submissions []SubmissionIn `json:"submissions,optional"`
	SourceDir   string         `json:"source_dir,optional"` // 相对 SubmissionRoot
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

// JobGetResp 任务状态与结果。
type JobGetResp struct {
	Id              string          `json:"id"`
	Status          string          `json:"status"`
	Phase           string          `json:"phase,omitempty"`
	SubmissionTotal int             `json:"submission_total,omitempty"`
	SubmissionDone  int             `json:"submission_done,omitempty"`
	PairTotal       int             `json:"pair_total,omitempty"`
	PairDone        int             `json:"pair_done,omitempty"`
	Pairs           []PairOut       `json:"pairs,omitempty"`
	ParseErrors     []ParseErrorOut `json:"parse_errors,omitempty"`
	Error           string          `json:"error,omitempty"`
	CreatedAt       int64           `json:"created_at"`
	UpdatedAt       int64           `json:"updated_at"`
}
