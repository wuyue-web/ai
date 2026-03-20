package models

import "time"

type Result struct {
	TaskID    string    `json:"task_id"`
	TargetURL string    `json:"target_url"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	Duration  int64     `json:"duration"`
	Timestamp time.Time `json:"timestamp"`
}

func (r *Result) IsSuccess() bool {
	return r.Status == string(ResultStatusSuccess)
}

type ResultStatus string

const (
	ResultStatusSuccess ResultStatus = "success"
	ResultStatusFailed  ResultStatus = "failed"
	ResultStatusError   ResultStatus = "error"
	ResultStatusSkipped ResultStatus = "skipped"
)

type Report struct {
	TaskID       string    `json:"task_id"`
	TargetURL    string    `json:"target_url"`
	Mode         string    `json:"mode"`
	Status       string    `json:"status"`
	TotalCount   int       `json:"total_count"`
	SuccessCount int       `json:"success_count"`
	FailedCount  int       `json:"failed_count"`
	Duration     float64   `json:"duration"`
	Results      []*Result `json:"results"`
	GeneratedAt  time.Time `json:"generated_at"`
}
