package engine

import (
	"sync"
	"time"

	"webbrute/backend/models"
)

type CredentialSequence struct {
	Username string
	Password string
}

type SequenceGenerator struct {
	mode          models.BruteMode
	usernames     []string
	passwords     []string
	fixedUsername string
	fixedPassword string
}

func NewSequenceGenerator(mode models.BruteMode, usernames, passwords []string) *SequenceGenerator {
	return &SequenceGenerator{
		mode:      mode,
		usernames: usernames,
		passwords: passwords,
	}
}

func (g *SequenceGenerator) SetFixedUsername(username string) {
	g.fixedUsername = username
}

func (g *SequenceGenerator) SetFixedPassword(password string) {
	g.fixedPassword = password
}

func (g *SequenceGenerator) Generate() []CredentialSequence {
	var sequences []CredentialSequence

	switch g.mode {
	case models.ModePasswordFirst:
		sequences = g.generatePasswordFirst()
	case models.ModeUsernameFirst:
		sequences = g.generateUsernameFirst()
	case models.ModeMixed:
		sequences = g.generateMixed()
	case models.ModeSmart:
		sequences = g.generateSmart()
	default:
		sequences = g.generatePasswordFirst()
	}

	return sequences
}

func (g *SequenceGenerator) generatePasswordFirst() []CredentialSequence {
	var sequences []CredentialSequence
	username := g.fixedUsername
	if username == "" && len(g.usernames) > 0 {
		username = g.usernames[0]
	}
	for _, password := range g.passwords {
		sequences = append(sequences, CredentialSequence{
			Username: username,
			Password: password,
		})
	}
	return sequences
}

func (g *SequenceGenerator) generateUsernameFirst() []CredentialSequence {
	var sequences []CredentialSequence
	password := g.fixedPassword
	if password == "" && len(g.passwords) > 0 {
		password = g.passwords[0]
	}
	for _, username := range g.usernames {
		sequences = append(sequences, CredentialSequence{
			Username: username,
			Password: password,
		})
	}
	return sequences
}

func (g *SequenceGenerator) generateMixed() []CredentialSequence {
	var sequences []CredentialSequence
	for _, username := range g.usernames {
		for _, password := range g.passwords {
			sequences = append(sequences, CredentialSequence{
				Username: username,
				Password: password,
			})
		}
	}
	return sequences
}

func (g *SequenceGenerator) generateSmart() []CredentialSequence {
	if len(g.passwords) > len(g.usernames) {
		return g.generatePasswordFirst()
	}
	return g.generateUsernameFirst()
}

func (g *SequenceGenerator) TotalCount() int {
	switch g.mode {
	case models.ModePasswordFirst:
		return len(g.passwords)
	case models.ModeUsernameFirst:
		return len(g.usernames)
	case models.ModeMixed:
		return len(g.usernames) * len(g.passwords)
	case models.ModeSmart:
		if len(g.passwords) > len(g.usernames) {
			return len(g.passwords)
		}
		return len(g.usernames)
	default:
		return len(g.passwords)
	}
}

type ProgressTracker struct {
	mu           sync.RWMutex
	currentIdx   int
	totalCount   int
	successCount int
	failedCount  int
	results      []*models.Result
	status       string
}

func NewProgressTracker(total int) *ProgressTracker {
	return &ProgressTracker{
		totalCount: total,
		results:    make([]*models.Result, 0),
		status:     "pending",
	}
}

func (p *ProgressTracker) Increment(username, password, status, reason string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.currentIdx++

	result := &models.Result{
		Username:  username,
		Password:  password,
		Status:    status,
		Reason:    reason,
		Timestamp: time.Now(),
	}
	p.results = append(p.results, result)

	if status == string(models.ResultStatusSuccess) {
		p.successCount++
	} else {
		p.failedCount++
	}
}

func (p *ProgressTracker) Progress() (int, int, int, float64) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	progress := 0.0
	if p.totalCount > 0 {
		progress = float64(p.currentIdx) / float64(p.totalCount) * 100
	}
	return p.currentIdx, p.successCount, p.failedCount, progress
}

func (p *ProgressTracker) GetResults() []*models.Result {
	p.mu.RLock()
	defer p.mu.RUnlock()
	results := make([]*models.Result, len(p.results))
	copy(results, p.results)
	return results
}

func (p *ProgressTracker) SetStatus(status string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status = status
}

func (p *ProgressTracker) GetStatus() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.status
}

type TaskContext struct {
	ctx struct {
		done chan struct{}
	}
	mu        sync.RWMutex
	isPaused  bool
	isStopped bool
}

func NewTaskContext() *TaskContext {
	return &TaskContext{
		ctx: struct{ done chan struct{} }{done: make(chan struct{})},
	}
}

func (tc *TaskContext) Pause() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.isPaused = true
}

func (tc *TaskContext) Resume() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.isPaused = false
}

func (tc *TaskContext) Stop() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.isStopped = true
	close(tc.ctx.done)
}

func (tc *TaskContext) IsPaused() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.isPaused
}

func (tc *TaskContext) IsStopped() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.isStopped
}

func (tc *TaskContext) WaitIfPaused() {
	for tc.IsPaused() {
		time.Sleep(100 * time.Millisecond)
	}
}

func (tc *TaskContext) Done() <-chan struct{} {
	return tc.ctx.done
}
