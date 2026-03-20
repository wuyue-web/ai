# WebBrute 技术设计文档

## 1. 项目概述

**Feature Name**: web-brute-tool  
**Updated**: 2026-03-20  
**Project Type**: Web 安全测试工具（图形化）

## 2. 项目架构

### 2.1 整体架构

```mermaid
graph TB
    subgraph Frontend["前端 (Vue 3 + Vite)"]
        UI["UI Components"]
        Store["Pinia State"]
        API["Wails JS API"]
    end

    subgraph Backend["后端 (Go + Wails)"]
        Wails["Wails Runtime"]
        subgraph Core["核心模块"]
            Browser["无头浏览器引擎"]
            Analyzer["页面分析器"]
            Automator["自动化操作器"]
            BruteEngine["爆破引擎"]
            StatusDetector["状态检测器"]
            CaptchaHandler["验证码处理器"]
        end
        subgraph Services["服务层"]
            TaskService["任务服务"]
            ReportService["报告服务"]
            NotifyService["通知服务"]
            ConfigService["配置服务"]
        end
        subgraph Utils["工具层"]
            Logger["日志"]
            Proxy["代理"]
            Cookie["Cookie管理"]
        end
    end

    UI --> API
    API --> Wails
    Wails --> Browser
    Wails --> TaskService
    Wails --> ConfigService
    Browser --> Analyzer
    Browser --> Automator
    Automator --> StatusDetector
    BruteEngine --> Browser
    BruteEngine --> CaptchaHandler
    TaskService --> BruteEngine
    ReportService --> Logger
    NotifyService --> Logger
```

### 2.2 技术选型

| 组件 | 技术 | 版本 | 说明 |
|------|------|------|------|
| 前端框架 | Vue 3 | 3.4+ | 组合式 API |
| UI 框架 | Element Plus | 2.5+ | Vue 3 组件库 |
| 状态管理 | Pinia | 2.1+ | Vue 3 状态管理 |
| 构建工具 | Vite | 5.0+ | 快速构建 |
| 后端框架 | Wails | 2.6+ | Go + 前端集成 |
| 无头浏览器 | chromedp | 0.9+ | Chrome/Chromium 控制 |
| 日志库 | zap | 1.26+ | 高性能日志 |
| 配置文件 | viper | 1.18+ | 配置管理 |
| JSON处理 | json-iterator | 1.1+ | 高性能 JSON |

## 3. 核心模块设计

### 3.1 无头浏览器引擎 (Browser Engine)

**文件位置**: `backend/core/browser/`

```go
// 核心接口
type BrowserEngine interface {
    // 初始化浏览器
    NewContext(ctx context.Context, opts ...ContextOption) (BrowserContext, error)
    // 执行 JavaScript
    ExecuteScript(ctx context.Context, script string) (string, error)
    // 截图
    Screenshot(ctx context.Context) ([]byte, error)
    // 关闭浏览器
    Close() error
}

type BrowserContext interface {
    // 导航
    Navigate(ctx context.Context, url string) error
    // 返回
    GoBack(ctx context.Context) error
    // 刷新
    Reload(ctx context.Context) error
    // 获取页面源码
    HTML(ctx context.Context) (string, error)
    // 获取元素
    Query(selector string) (Element, error)
    // 等待元素
    WaitFor(selector string, opts ...WaitOption) error
    // 设置代理
    SetProxy(proxy string) error
    // 设置 User-Agent
    SetUserAgent(ua string) error
    // 设置 Cookie
    SetCookies(cookies []*http.Cookie) error
    // 获取 Cookie
    GetCookies() ([]*http.Cookie, error)
    // 关闭上下文
    Close() error
}
```

**chromedp 实现**:

```go
type ChromeDPEngine struct {
    browser   *chromedp.Device
   allocator chromedp.Allocator
    executor  chromedp.Executor
}

func (e *ChromeDPEngine) NewContext(ctx context.Context, opts ...ContextOption) (BrowserContext, error) {
    allocOpts := e.buildAllocOpts(opts)
    ctxt, cancel := chromedp.NewContext(e.allocator)
    return &chromeContext{cxt: ctxt, cancel: cancel}, nil
}
```

### 3.2 页面分析器 (Page Analyzer)

**文件位置**: `backend/core/analyzer/`

```go
type PageAnalyzer struct {
    html     string
    url      string
    forms    []FormInfo
    authType AuthType
}

type FormInfo struct {
    Action      string
    Method      string
    UsernameField *FieldInfo
    PasswordField *FieldInfo
    CaptchaField  *FieldInfo
    SubmitButton  *FieldInfo
}

type FieldInfo struct {
    Name       string
    ID         string
    Class      string
    Type       string
    XPath      string
    Selector   string
}

type AuthType string

const (
    AuthTypeForm   AuthType = "form"
    AuthTypeBasic  AuthType = "basic"
    AuthTypeDigest AuthType = "digest"
    AuthTypeNTLM   AuthType = "ntlm"
    AuthTypeUnknown AuthType = "unknown"
)
```

**登录页面识别流程**:

```mermaid
graph TD
    A[访问目标 URL] --> B{检测表单元素}
    B -->|有表单| C{检测密码输入框}
    B -->|无表单| D{检测 HTTP 认证头}
    C -->|有密码框| E{识别认证类型}
    C -->|无密码框| F[非登录页面]
    D -->|有 WWW-Authenticate| G[识别 HTTP 认证类型]
    D -->|无| F
    E --> H[返回表单认证]
    G --> I[返回 HTTP 认证类型]
```

### 3.3 自动化操作器 (Automator)

**文件位置**: `backend/core/automator/`

```go
type FormAutomator struct {
    browser   BrowserContext
    analyzer  *PageAnalyzer
}

type FillOptions struct {
    Username string
    Password string
    Captcha  string
}

func (a *FormAutomator) FillAndSubmit(ctx context.Context, opts FillOptions) error {
    // 1. 填充用户名
    if err := a.fillUsername(ctx, opts.Username); err != nil {
        return err
    }
    // 2. 填充密码
    if err := a.fillPassword(ctx, opts.Password); err != nil {
        return err
    }
    // 3. 填充验证码（如果有）
    if opts.Captcha != "" {
        if err := a.fillCaptcha(ctx, opts.Captcha); err != nil {
            return err
        }
    }
    // 4. 提交表单
    return a.submit(ctx)
}
```

### 3.4 状态检测器 (Status Detector)

**文件位置**: `backend/core/detector/`

```go
type StatusDetector struct {
    successRules  []SuccessRule
    failureRules  []FailureRule
    verifyURLs    []string
}

type SuccessRule struct {
    Type    string // "url", "content", "cookie", "status"
    Pattern string // 正则表达式或 URL 路径
    Action  string // "contains", "matches", "equals"
}

type DetectionResult struct {
    Success    bool
    Reason     string
    Confidence float64 // 0.0 - 1.0
}

func (d *StatusDetector) Detect(ctx context.Context, before, after *PageState) *DetectionResult {
    // 1. 检查 URL 变化
    if d.checkURLChange(before, after) {
        return &DetectionResult{Success: true, Reason: "URL redirected to protected page"}
    }
    // 2. 检查 Cookie/Session
    if d.checkCookieChange(before, after) {
        return &DetectionResult{Success: true, Reason: "Session cookie set"}
    }
    // 3. 检查内容特征
    if d.checkContentFeatures(after) {
        return &DetectionResult{Success: true, Reason: "Welcome message detected"}
    }
    // 4. 检查错误信息
    if d.checkErrorMessage(after) {
        return &DetectionResult{Success: false, Reason: "Error message detected"}
    }
    return &DetectionResult{Success: false, Reason: "Unknown status"}
}
```

### 3.5 爆破引擎 (Brute Engine)

**文件位置**: `backend/core/engine/`

```go
type BruteEngine struct {
    browser  BrowserEngine
    analyzer *PageAnalyzer
    detector *StatusDetector
    tasks    map[string]*BruteTask
    workers  int
    rateLimit time.Duration
}

type BruteMode string

const (
    ModePasswordFirst BruteMode = "password_first" // 固定用户名，遍历密码
    ModeUsernameFirst BruteMode = "username_first" // 固定密码，遍历用户名
    ModeMixed         BruteMode = "mixed"          // 笛卡尔积
    ModeSmart         BruteMode = "smart"          // 智能选择
)

func (e *BruteEngine) Start(ctx context.Context, task *BruteTask) error {
    // 1. 分析目标页面
    pageInfo, err := e.analyzer.Analyze(ctx, task.Target.URL)
    if err != nil {
        return err
    }

    // 2. 根据模式生成爆破序列
    sequences := e.generateSequences(task, pageInfo)

    // 3. 创建工作池
    pool :=.NewWorkerPool(e.workers)

    // 4. 分发爆破任务
    for _, seq := range sequences {
        pool.Submit(func() {
            e.executeBrute(ctx, task, seq)
        })
    }

    // 5. 等待完成
    return pool.Wait()
}
```

**并发控制**:

```go
type WorkerPool struct {
    workers  int
    jobChan  chan func()
    wg       sync.WaitGroup
    sem      chan struct{}
}

func NewWorkerPool(workers int) *WorkerPool {
    return &WorkerPool{
        workers: workers,
        jobChan: make(chan func(), workers*2),
        sem:     make(chan struct{}, workers),
    }
}

func (p *WorkerPool) Submit(job func()) {
    p.jobChan <- job
}

func (p *WorkerPool) Start() {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker()
    }
}

func (p *WorkerPool) worker() {
    defer p.wg.Done()
    for job := range p.jobChan {
        p.sem <- struct{}{}
        job()
        <-p.sem
    }
}
```

### 3.6 验证码处理器 (Captcha Handler)

**文件位置**: `backend/core/captcha/`

```go
type CaptchaHandler interface {
    // 检测验证码
    Detect(ctx context.Context) (bool, error)
    // 获取验证码图片
    GetImage(ctx context.Context) ([]byte, error)
    // 识别验证码
    Recognize(ctx context.Context) (string, error)
}

type ManualCaptchaHandler struct{}

type OCRCaptchaHandler struct {
    api string
}

type PlatformCaptchaHandler struct {
    api    string
    apiKey string
}

func (h *ORCCaptchaHandler) Recognize(ctx context.Context) (string, error) {
    img, err := h.GetImage(ctx)
    if err != nil {
        return "", err
    }
    // 调用 OCR API
    resp, err := http.Post(h.api, "application/json", json.dumps(img))
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    var result OCRResult
    json.NewDecoder(resp.Body).Decode(&result)
    return result.Text, nil
}
```

## 4. 服务层设计

### 4.1 任务服务 (Task Service)

**文件位置**: `backend/services/task/`

```go
type TaskService struct {
    repo      TaskRepository
    engine    *BruteEngine
    notifier  *NotifyService
}

func (s *TaskService) CreateTask(ctx context.Context, req *CreateTaskRequest) (*BruteTask, error) {
    task := &BruteTask{
        ID:        uuid.New().String(),
        TargetID:  req.TargetID,
        Mode:      req.Mode,
        Status:    TaskStatusPending,
        CreatedAt: time.Now(),
    }
    return s.repo.Save(task)
}

func (s *TaskService) StartTask(ctx context.Context, taskID string) error {
    task, err := s.repo.Get(taskID)
    if err != nil {
        return err
    }
    task.Status = TaskStatusRunning
    task.StartedAt = time.Now()
    s.repo.Save(task)

    go func() {
        err := s.engine.Start(ctx, task)
        if err != nil {
            task.Status = TaskStatusFailed
            task.Error = err.Error()
        } else {
            task.Status = TaskStatusCompleted
        }
        task.FinishedAt = time.Now()
        s.repo.Save(task)
        s.notifier.NotifyTaskComplete(task)
    }()
    return nil
}

func (s *TaskService) PauseTask(ctx context.Context, taskID string) error {
    task, err := s.repo.Get(taskID)
    if err != nil {
        return err
    }
    task.Status = TaskStatusPaused
    return s.repo.Save(task)
}

func (s *TaskService) ResumeTask(ctx context.Context, taskID string) error {
    task, err := s.repo.Get(taskID)
    if err != nil {
        return err
    }
    task.Status = TaskStatusRunning
    return s.repo.Save(task)
}
```

### 4.2 报告服务 (Report Service)

**文件位置**: `backend/services/report/`

```go
type ReportService struct {
    resultRepo ResultRepository
    taskRepo   TaskRepository
}

func (s *ReportService) GenerateReport(ctx context.Context, taskID string, format string) ([]byte, error) {
    task, err := s.taskRepo.Get(taskID)
    if err != nil {
        return nil, err
    }
    results, err := s.resultRepo.ListByTask(taskID)
    if err != nil {
        return nil, err
    }

    switch format {
    case "json":
        return s.generateJSON(task, results)
    case "csv":
        return s.generateCSV(task, results)
    case "txt":
        return s.generateText(task, results)
    default:
        return nil, errors.New("unsupported format")
    }
}

func (s *ReportService) generateJSON(task *BruteTask, results []*Result) ([]byte, error) {
    report := Report{
        TaskID:       task.ID,
        TargetURL:    task.Target.URL,
        Mode:         task.Mode,
        Status:       task.Status,
        TotalCount:   task.TotalCount,
        SuccessCount: task.SuccessCount,
        FailedCount:  task.FailedCount,
        Duration:     task.FinishedAt.Sub(task.StartedAt),
        Results:      results,
        GeneratedAt:  time.Now(),
    }
    return json.MarshalIndent(report, "", "  ")
}
```

### 4.3 通知服务 (Notify Service)

**文件位置**: `backend/services/notify/`

```go
type NotifyService struct {
    webhookURL string
    httpClient *http.Client
}

func (s *NotifyService) NotifySuccess(taskID, targetURL, username, password string) error {
    if s.webhookURL == "" {
        return nil
    }
    payload := WebHookPayload{
        Event: "brute_success",
        Data: SuccessData{
            TaskID:    taskID,
            TargetURL: targetURL,
            Username:  username,
            Password:  password,
            Timestamp: time.Now(),
        },
    }
    return s.sendWebHook(payload)
}

func (s *NotifyService) sendWebHook(payload WebHookPayload) error {
    data, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", s.webhookURL, bytes.NewReader(data))
    req.Header.Set("Content-Type", "application/json")
    resp, err := s.httpClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    return nil
}
```

## 5. Wails 前端集成

### 5.1 Go 方法导出

**文件位置**: `backend/main.go`

```go
package main

import (
    "github.com/webbrute/backend/core/browser"
    "github.com/webbrute/backend/core/engine"
    "github.com/webbrute/backend/services/task"
    "github.com/webbrute/backend/services/report"
    "github.com/wailsapp/wails/v2/pkg/runtime"
)

func main() {
    app := wails.CreateApp(&wails.AppConfig{
        Title:  "WebBrute",
        Width:  1280,
        Height: 720,
    })

    // 注册服务
    browserEngine := browser.NewChromeDPEngine()
    bruteEngine := engine.NewBruteEngine(browserEngine)
    taskService := task.NewTaskService(bruteEngine)
    reportService := report.NewReportService()

    // 绑定到前端
    app.Bind(taskService)
    app.Bind(reportService)

    app.Run()
}
```

### 5.2 前端 API 封装

**文件位置**: `frontend/src/api/brute.ts`

```typescript
import { Call } from '@wails/runtime'

export interface Target {
  id: string
  name: string
  url: string
  authType: string
  group: string
}

export interface BruteTask {
  id: string
  targetId: string
  mode: 'password_first' | 'username_first' | 'mixed' | 'smart'
  status: 'pending' | 'running' | 'paused' | 'completed' | 'failed'
  progress: number
}

export const targetAPI = {
  list: () => Call('TargetList'),
  create: (target: Omit<Target, 'id'>) => Call('TargetCreate', target),
  update: (id: string, target: Partial<Target>) => Call('TargetUpdate', id, target),
  delete: (id: string) => Call('TargetDelete', id),
}

export const taskAPI = {
  create: (req: CreateTaskRequest) => Call('TaskCreate', req),
  start: (id: string) => Call('TaskStart', id),
  pause: (id: string) => Call('TaskPause', id),
  resume: (id: string) => Call('TaskResume', id),
  stop: (id: string) => Call('TaskStop', id),
  getProgress: (id: string) => Call('TaskGetProgress', id),
}

export const reportAPI = {
  generate: (taskId: string, format: 'json' | 'csv' | 'txt') => Call('ReportGenerate', taskId, format),
  download: (taskId: string) => Call('ReportDownload', taskId),
}
```

## 6. 目录结构

```
webbrute/
├── backend/
│   ├── main.go                    # Wails 入口
│   ├── core/
│   │   ├── browser/                # 无头浏览器引擎
│   │   │   ├── chromedp.go         # chromedp 实现
│   │   │   ├── interface.go       # 接口定义
│   │   │   └── context.go         # 浏览器上下文
│   │   ├── analyzer/               # 页面分析器
│   │   │   ├── analyzer.go        # 分析器
│   │   │   ├── detector.go        # 表单检测
│   │   │   └── auth.go             # 认证类型识别
│   │   ├── automator/              # 自动化操作器
│   │   │   ├── automator.go        # 自动化操作
│   │   │   ├── filler.go          # 表单填充
│   │   │   └── submitter.go        # 表单提交
│   │   ├── detector/              # 状态检测器
│   │   │   ├── detector.go         # 状态检测
│   │   │   └── rules.go            # 检测规则
│   │   ├── engine/                # 爆破引擎
│   │   │   ├── engine.go          # 引擎主逻辑
│   │   │   ├── pool.go             # 工作池
│   │   │   └── sequences.go        # 爆破序列
│   │   └── captcha/                # 验证码处理
│   │       ├── handler.go         # 处理接口
│   │       ├── manual.go          # 手动处理
│   │       └── ocr.go             # OCR 识别
│   ├── services/
│   │   ├── task/                   # 任务服务
│   │   │   ├── service.go
│   │   │   └── repository.go
│   │   ├── report/                # 报告服务
│   │   │   ├── service.go
│   │   │   └── generator.go
│   │   ├── notify/                # 通知服务
│   │   │   └── service.go
│   │   └── config/                # 配置服务
│   │       └── service.go
│   ├── models/                     # 数据模型
│   │   ├── target.go
│   │   ├── task.go
│   │   └── result.go
│   └── utils/                      # 工具函数
│       ├── logger.go
│       ├── proxy.go
│       └── cookie.go
├── frontend/
│   ├── src/
│   │   ├── main.ts
│   │   ├── App.vue
│   │   ├── api/
│   │   │   └── brute.ts            # API 封装
│   │   ├── stores/
│   │   │   ├── task.ts            # 任务状态
│   │   │   └── target.ts           # 目标状态
│   │   ├── views/
│   │   │   ├── TargetView.vue      # 目标管理
│   │   │   ├── BruteView.vue       # 爆破任务
│   │   │   ├── LogView.vue         # 日志查看
│   │   │   └── ReportView.vue      # 报告查看
│   │   └── components/
│   │       ├── TargetTable.vue
│   │       ├── TaskConfig.vue
│   │       ├── ProgressBar.vue
│   │       └── LogStream.vue
│   ├── index.html
│   ├── package.json
│   └── vite.config.ts
├── configs/
│   ├── config.yaml
│   └── default_dicts/
│       ├── usernames.txt
│       └── passwords.txt
├── specs/
│   └── web-brute-tool/
│       ├── requirements.md
│       └── design.md
└── README.md
```

## 7. 错误处理策略

| 错误类型 | 处理策略 | 重试机制 |
|----------|----------|----------|
| 网络超时 | 等待后重试 | 3 次，指数退避 |
| 页面加载失败 | 刷新页面重试 | 3 次 |
| 元素定位失败 | 等待后重试 | 2 次 |
| 验证码识别失败 | 手动输入或跳过 | 不重试 |
| 代理连接失败 | 切换代理 | 3 次 |
| 目标防护触发 | 降低速率 | 退避 5 秒 |

## 8. 测试策略

### 8.1 单元测试

- 页面分析器测试：验证各种登录页面的识别准确率
- 爆破引擎测试：验证不同模式的序列生成
- 状态检测器测试：验证成功/失败判断准确性

### 8.2 集成测试

- 完整爆破流程测试：使用 DVWA、OWASP WebGoat 等靶场
- 多目标并发测试：验证并发控制和资源管理
- 暂停恢复测试：验证状态持久化

### 8.3 性能测试

- 单目标爆破速度测试
- 多目标并发吞吐量测试
- 内存占用监控

## 9. 参考资料

- [chromedp](https://github.com/chromedp/chromedp) - Go Chrome DevTools Protocol 库
- [Wails](https://wails.io/) - Go + 前端框架
- [Vue 3](https://vuejs.org/) - 前端框架
- [Element Plus](https://element-plus.org/) - Vue 3 UI 组件库
