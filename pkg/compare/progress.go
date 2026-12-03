package compare

// ProgressPhase 引擎执行阶段。
const (
	PhaseTokenize = "tokenize"
	PhaseCompare  = "compare"
	PhaseDone     = "done"
)

// Progress 粗粒度任务进度，供 JobStore / API 展示。
type Progress struct {
	Phase           string `json:"phase"`
	SubmissionTotal int    `json:"submission_total"`
	SubmissionDone  int    `json:"submission_done"`
	PairTotal       int    `json:"pair_total,omitempty"`
	PairDone        int    `json:"pair_done,omitempty"`
}

// ProgressFunc 进度回调；实现方应快速返回。
type ProgressFunc func(Progress)
