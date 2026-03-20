package services

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"webbrute/backend/core/browser"
	"webbrute/backend/core/engine"
	"webbrute/backend/models"
	"webbrute/backend/utils"
)

type TargetService struct {
	mu      sync.RWMutex
	targets map[string]*models.Target
}

func NewTargetService() *TargetService {
	return &TargetService{
		targets: make(map[string]*models.Target),
	}
}

func (s *TargetService) Create(target *models.Target) (*models.Target, error) {
	target.ID = uuid.New().String()
	target.CreatedAt = time.Now()
	target.UpdatedAt = time.Now()

	s.mu.Lock()
	s.targets[target.ID] = target
	s.mu.Unlock()

	return target, nil
}

func (s *TargetService) Get(id string) (*models.Target, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	target, ok := s.targets[id]
	if !ok {
		return nil, nil
	}
	return target, nil
}

func (s *TargetService) List() []*models.Target {
	s.mu.RLock()
	defer s.mu.RUnlock()

	targets := make([]*models.Target, 0, len(s.targets))
	for _, target := range s.targets {
		targets = append(targets, target)
	}
	return targets
}

func (s *TargetService) Update(id string, target *models.Target) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.targets[id]; ok {
		target.ID = existing.ID
		target.CreatedAt = existing.CreatedAt
		target.UpdatedAt = time.Now()
		s.targets[id] = target
	}
	return nil
}

func (s *TargetService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.targets, id)
	return nil
}

type TaskService struct {
	mu      sync.RWMutex
	tasks   map[string]*models.BruteTask
	results map[string][]*models.Result
	engine  *engine.BruteEngine
	running map[string]context.CancelFunc
}

func NewTaskService() *TaskService {
	browserEngine := browser.NewChromeDPEngine()
	bruteEngine := engine.NewBruteEngine()
	bruteEngine.SetBrowser(browserEngine)

	return &TaskService{
		tasks:   make(map[string]*models.BruteTask),
		results: make(map[string][]*models.Result),
		engine:  bruteEngine,
		running: make(map[string]context.CancelFunc),
	}
}

func (s *TaskService) Create(req *models.CreateTaskRequest) (*models.BruteTask, error) {
	task := &models.BruteTask{
		ID:        uuid.New().String(),
		Name:      req.Name,
		TargetID:  req.TargetID,
		TargetURL: req.TargetURL,
		Mode:      req.Mode,
		Status:    string(models.TaskStatusPending),
		CreatedAt: time.Now(),
		Options:   req.Options,
	}

	if task.Options.MaxConcurrent == 0 {
		task.Options.MaxConcurrent = 5
	}
	if task.Options.Interval == 0 {
		task.Options.Interval = 1.0
	}

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	utils.Info("Task created", zap.String("task_id", task.ID), zap.String("target", task.TargetURL))
	return task, nil
}

func (s *TaskService) Get(id string) (*models.BruteTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, nil
	}
	return task, nil
}

func (s *TaskService) List() []*models.BruteTask {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*models.BruteTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (s *TaskService) Start(id string) error {
	s.mu.RLock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.RUnlock()
		return nil
	}
	s.mu.RUnlock()

	ctx, cancel := context.WithCancel(context.Background())

	s.mu.Lock()
	s.running[id] = cancel
	task.Status = string(models.TaskStatusRunning)
	task.StartedAt = time.Now()
	s.mu.Unlock()

	go func() {
		tracker, err := s.engine.ExecuteBrute(ctx, task, &task.Options)
		if err != nil {
			utils.Error("Task execution failed", zap.Error(err))
			s.mu.Lock()
			task.Status = string(models.TaskStatusFailed)
			task.Error = err.Error()
			s.mu.Unlock()
		} else {
			results := tracker.GetResults()
			s.mu.Lock()
			s.results[id] = results
			task.Status = string(models.TaskStatusCompleted)
			task.FinishedAt = time.Now()
			task.SuccessCount = 0
			task.FailedCount = 0
			for _, r := range results {
				if r.IsSuccess() {
					task.SuccessCount++
				} else {
					task.FailedCount++
				}
			}
			s.mu.Unlock()
		}

		s.mu.Lock()
		delete(s.running, id)
		s.mu.Unlock()

		utils.Info("Task completed", zap.String("task_id", id))
	}()

	return nil
}

func (s *TaskService) Pause(id string) error {
	s.mu.RLock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.RUnlock()
		return nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	task.Status = string(models.TaskStatusPaused)
	s.mu.Unlock()

	return nil
}

func (s *TaskService) Resume(id string) error {
	s.mu.RLock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.RUnlock()
		return nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	task.Status = string(models.TaskStatusRunning)
	s.mu.Unlock()

	return nil
}

func (s *TaskService) Stop(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cancel, ok := s.running[id]; ok {
		cancel()
		delete(s.running, id)
	}

	if task, ok := s.tasks[id]; ok {
		task.Status = string(models.TaskStatusStopped)
		task.FinishedAt = time.Now()
	}

	return nil
}

func (s *TaskService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tasks, id)
	delete(s.results, id)
	delete(s.running, id)

	return nil
}

func (s *TaskService) Progress(id string) (*models.BruteTask, error) {
	s.mu.RLock()
	task, ok := s.tasks[id]
	s.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	return task, nil
}

func (s *TaskService) Results(id string) ([]*models.Result, error) {
	s.mu.RLock()
	results, ok := s.results[id]
	s.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	return results, nil
}

func (s *TaskService) Analyze(ctx context.Context, url string) (string, error) {
	pageInfo, err := s.engine.AnalyzeTarget(ctx, url)
	if err != nil {
		return "", err
	}

	result := map[string]interface{}{
		"url":         pageInfo.URL,
		"title":       pageInfo.Title,
		"auth_type":   string(pageInfo.AuthType),
		"is_login":    pageInfo.IsLogin,
		"has_captcha": pageInfo.HasCaptcha,
	}
	data, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s *TaskService) Export(id string, format string) ([]byte, error) {
	s.mu.RLock()
	task, ok := s.tasks[id]
	results, _ := s.results[id]
	s.mu.RUnlock()

	if !ok {
		return nil, nil
	}

	switch format {
	case "json":
		report := models.Report{
			TaskID:       task.ID,
			TargetURL:    task.TargetURL,
			Mode:         task.Mode,
			Status:       task.Status,
			TotalCount:   task.TotalCount,
			SuccessCount: task.SuccessCount,
			FailedCount:  task.FailedCount,
			Results:      results,
			GeneratedAt:  time.Now(),
		}
		return json.MarshalIndent(report, "", "  ")
	case "csv":
		return s.exportCSV(task, results)
	default:
		return nil, nil
	}
}

func (s *TaskService) exportCSV(task *models.BruteTask, results []*models.Result) ([]byte, error) {
	var csv string
	csv += "username,password,status,reason,timestamp\n"
	for _, r := range results {
		csv += r.Username + "," + r.Password + "," + r.Status + "," + r.Reason + "," + r.Timestamp.Format(time.RFC3339) + "\n"
	}
	return []byte(csv), nil
}

func (s *TaskService) Close() error {
	return s.engine.Close()
}
