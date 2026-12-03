package types

// HealthResp 健康检查。
type HealthResp struct {
	Status     string   `json:"status"`
	Languages  []string `json:"languages"`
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

// CompareReq 两两或小批量同步比对。
type CompareReq struct {
	Language  string         `json:"language,optional"`
	Submissions []SubmissionIn `json:"submissions"`
	MinMatch  int            `json:"min_match,optional"`
	Threshold float64        `json:"threshold,optional"`
	TopK      int            `json:"top_k,optional"`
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

// JobSubmitReq 异步批量任务。
type JobSubmitReq struct {
	Language    string         `json:"language,optional"`
	Submissions []SubmissionIn `json:"submissions"`
	MinMatch    int            `json:"min_match,optional"`
	Threshold   float64        `json:"threshold,optional"`
	TopK        int            `json:"top_k,optional"`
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
	Id          string          `json:"id"`
	Status      string          `json:"status"`
	Pairs       []PairOut       `json:"pairs,omitempty"`
	ParseErrors []ParseErrorOut `json:"parse_errors,omitempty"`
	Error       string          `json:"error,omitempty"`
	CreatedAt   int64           `json:"created_at"`
	UpdatedAt   int64           `json:"updated_at"`
}
