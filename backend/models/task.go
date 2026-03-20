package models

import "time"

type BruteTask struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	TargetID     string      `json:"target_id"`
	TargetURL    string      `json:"target_url"`
	Mode         string      `json:"mode"`
	Status       string      `json:"status"`
	Progress     float64     `json:"progress"`
	CurrentIdx   int         `json:"current_idx"`
	TotalCount   int         `json:"total_count"`
	SuccessCount int         `json:"success_count"`
	FailedCount  int         `json:"failed_count"`
	Username     string      `json:"username"`
	Password     string      `json:"password"`
	Options      TaskOptions `json:"options"`
	CreatedAt    time.Time   `json:"created_at"`
	StartedAt    time.Time   `json:"started_at"`
	FinishedAt   time.Time   `json:"finished_at"`
	Error        string      `json:"error,omitempty"`
}

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusPaused    TaskStatus = "paused"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusStopped   TaskStatus = "stopped"
)

type BruteMode string

const (
	ModePasswordFirst BruteMode = "password_first"
	ModeUsernameFirst BruteMode = "username_first"
	ModeMixed         BruteMode = "mixed"
	ModeSmart         BruteMode = "smart"
)

type CreateTaskRequest struct {
	Name         string            `json:"name"`
	TargetID     string            `json:"target_id"`
	TargetURL    string            `json:"target_url"`
	AuthType     string            `json:"auth_type"`
	VerifyURL    string            `json:"verify_url"`
	Mode         string            `json:"mode"`
	Username     string            `json:"username"`
	Password     string            `json:"password"`
	UsernameDict string            `json:"username_dict"`
	PasswordDict string            `json:"password_dict"`
	Headers      map[string]string `json:"headers"`
	Proxy        string            `json:"proxy"`
	Options      TaskOptions       `json:"options"`
}

type TaskOptions struct {
	MaxConcurrent  int     `json:"max_concurrent"`
	Interval       float64 `json:"interval"`
	CaptchaEnabled bool    `json:"captcha_enabled"`
	SmartDelay     bool    `json:"smart_delay"`
	StopOnSuccess  bool    `json:"stop_on_success"`
}
