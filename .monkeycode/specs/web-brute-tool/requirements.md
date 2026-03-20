# WebBrute - Web 弱口令爆破工具需求文档

## 1. 项目概述

**项目名称**: WebBrute  
**项目类型**: Web 安全测试工具（图形化）  
**核心功能**: 基于无头浏览器的 Web 应用弱口令爆破工具，支持自动化登录页面识别、多种认证机制检测、并发爆破、验证码处理等功能。  
**目标用户**: 安全测试工程师、渗透测试人员、Web 安全研究人员

## 2. 技术栈

| 组件 | 技术选型 | 说明 |
|------|----------|------|
| 后端框架 | Wails | Go + 前端框架 |
| 无头浏览器 | chromedp | Google Chrome/Chromium 无头模式 |
| 前端框架 | Vue 3 + Vite | 响应式 UI |
| 配置文件 | JSON/YAML | 灵活配置 |
| 日志 | zap | 高性能日志库 |

## 3. 功能需求

### 3.1 目标管理

#### REQ-TARGET-001: 目标 URL 配置
- 支持单个目标 URL 输入
- 支持从文件批量导入目标 URL（每行一个）
- 支持目标分组管理
- 支持目标元数据（名称、描述、标签）

#### REQ-TARGET-002: 认证类型配置
- 支持手动指定认证类型
- 支持自动检测认证类型
- 支持的认证类型：
  - 表单认证 (Form-based)
  - HTTP Basic 认证
  - HTTP Digest 认证
  - NTLM 认证

### 3.2 字典管理

#### REQ-DICT-001: 用户名字典
- 支持从文件导入用户名字典（每行一个）
- 支持内置常见用户名列表
- 支持用户名字典预处理（大小写、组合）

#### REQ-DICT-002: 密码字典
- 支持从文件导入密码字典（每行一个）
- 支持内置常见弱口令列表
- 支持密码字典预处理（规则变换）

### 3.3 登录页面分析

#### REQ-PAGE-001: 登录页面检测
- WHEN 访问目标 URL，THEN 系统 SHALL 自动判断是否为登录页面
- 检测特征：
  - 表单元素存在（`<form>` 标签）
  - 密码输入框存在（`<input type="password">`）
  - 登录/提交按钮存在
  - 用户名输入框存在
  - 典型登录页面元素（欢迎信息、登录链接）

#### REQ-PAGE-002: 认证类型识别
- WHEN 分析登录页面，THEN 系统 SHALL 识别认证机制
- 识别逻辑：
  - 存在表单 + 密码输入框 → 表单认证
  - 存在 `<input type="password">` 且无表单 → HTTP Basic
  - 响应头包含 `WWW-Authenticate` → HTTP Basic/Digest/NTLM

#### REQ-PAGE-003: 登录组件定位
- WHEN 分析登录表单，THEN 系统 SHALL 自动定位关键组件
- 定位方式：
  - 用户名输入框：name、id、class、XPath、CSS selector
  - 密码输入框：name、id、class、XPath、CSS selector
  - 登录按钮：name、id、class、XPath、text content
  - 验证码输入框：name、id、class、XPath

### 3.4 自动化登录操作

#### REQ-AUTO-001: 表单填充
- WHEN 定位到登录组件，THEN 系统 SHALL 支持自动填充
- 支持填充策略：
  - 用户名填充
  - 密码填充
  - 验证码填充（手动/自动）

#### REQ-AUTO-002: 登录触发
- WHEN 表单填充完成，THEN 系统 SHALL 支持多种触发方式
- 触发方式：
  - 点击登录按钮
  - 表单提交事件
  - 键盘事件（Enter）

### 3.5 登录状态判断

#### REQ-STATUS-001: 成功判断
- WHEN 执行登录操作，THEN 系统 SHALL 通过多种指标判断成功
- 成功指标：
  - HTTP 状态码变化（302/303 跳转）
  - 响应内容包含欢迎信息
  - 响应内容包含用户特定元素（用户名、头像）
  - Cookie/Session 建立
  - URL 跳转到受保护页面

#### REQ-STATUS-002: 失败判断
- WHEN 登录失败，THEN 系统 SHALL 检测失败原因
- 失败指标：
  - 错误提示信息出现
  - HTTP 状态码保持（200）
  - 响应内容包含错误信息
  - 验证码错误提示

#### REQ-STATUS-003: 自定义规则
- 支持用户自定义成功/失败判断规则（正则表达式）
- 支持规则优先级配置

### 3.6 爆破模式

#### REQ-BRUTE-001: 密码优先模式
- WHEN 启用密码优先模式，THEN 系统 SHALL 固定用户名，遍历密码字典
- 遍历顺序：按密码字典顺序

#### REQ-BRUTE-002: 用户名优先模式
- WHEN 启用用户名优先模式，THEN 系统 SHALL 固定密码，遍历用户名字典

#### REQ-BRUTE-003: 混合模式
- WHEN 启用混合模式，THEN 系统 SHALL 遍历用户名和密码组合
- 支持组合策略：笛卡尔积

#### REQ-BRUTE-004: 智能模式
- WHEN 启用智能模式，THEN 系统 SHALL 根据目标特征自动选择最优策略
- 智能策略：
  - 小字典优先混合模式
  - 大字典优先密码优先模式

### 3.7 并发控制

#### REQ-CONCURRENT-001: 单目标并发
- WHEN 对单个目标爆破，THEN 系统 SHALL 支持多线程并发
- 支持配置项：
  - 最大并发数（1-100）
  - 请求间隔（0-10 秒）

#### REQ-CONCURRENT-002: 多目标并发
- WHEN 对多个目标爆破，THEN 系统 SHALL 支持批量并发
- 支持配置项：
  - 最大同时爆破目标数
  - 每个目标的并发数

#### REQ-CONCURRENT-003: 速率控制
- 支持设置请求间隔
- 支持智能延迟（根据响应时间动态调整）
- 支持退避策略（触发防护时自动降速）

### 3.8 验证码处理

#### REQ-CAPTCHA-001: 验证码识别
- WHEN 检测到验证码，THEN 系统 SHALL 支持处理
- 支持处理方式：
  - 手动输入
  - 自动识别（OCR）
  - 第三方打码平台集成

#### REQ-CAPTCHA-002: 验证码组件识别
- WHEN 分析登录页面，THEN 系统 SHALL 自动识别验证码组件
- 识别特征：
  - 验证码图片元素
  - 验证码输入框
  - 验证码刷新按钮

### 3.9 代理支持

#### REQ-PROXY-001: 代理配置
- 支持 HTTP 代理
- 支持 HTTPS 代理
- 支持 SOCKS5 代理
- 支持代理链/代理池

### 3.10 通知与报告

#### REQ-REPORT-001: 结果报告
- WHEN 爆破完成，THEN 系统 SHALL 生成详细报告
- 报告内容：
  - 目标列表
  - 成功/失败统计
  - 发现的弱口令清单
  - 爆破耗时
  - 详细日志

#### REQ-REPORT-002: 报告格式
- 支持 JSON 格式
- 支持 CSV 格式
- 支持 TXT 格式

#### REQ-REPORT-003: 实时日志
- 支持控制台实时输出
- 支持日志级别调整（DEBUG/INFO/WARN/ERROR）
- 支持日志文件持久化

#### REQ-REPORT-004: WebHook 通知
- 支持爆破成功时推送 WebHook
- 支持配置 WebHook URL

### 3.11 附加功能

#### REQ-EXTRA-001: User-Agent 随机化
- 支持随机 User-Agent
- 支持自定义 User-Agent 列表

#### REQ-EXTRA-002: Cookie 持久化
- 支持保存 Cookie
- 支持加载 Cookie

#### REQ-EXTRA-003: 暂停/恢复
- WHEN 爆破进行中，THEN 系统 SHALL 支持暂停
- WHEN 爆破已暂停，THEN 系统 SHALL 支持恢复

#### REQ-EXTRA-004: 自定义请求头
- 支持添加自定义 HTTP 请求头
- 支持请求头模板

## 4. 图形界面需求

### 4.1 布局结构

| 区域 | 功能 |
|------|------|
| 顶部导航栏 | Logo、项目名称、快速操作 |
| 左侧边栏 | 功能模块导航（目标管理、爆破任务、日志、报告） |
| 主工作区 | 核心功能界面 |
| 底部状态栏 | 任务状态、系统资源 |

### 4.2 功能模块界面

#### UI-TARGET: 目标管理界面
- 目标列表（表格形式）
- 添加/编辑/删除目标
- 批量导入/导出
- 目标分组

#### UI-BRUTE: 爆破任务界面
- 任务配置面板
- 字典配置
- 爆破进度展示
- 实时结果展示

#### UI-LOG: 日志界面
- 实时日志流
- 日志过滤
- 日志搜索

#### UI-REPORT: 报告界面
- 报告列表
- 报告预览
- 报告导出

### 4.3 交互设计

- 所有操作需要进度反馈
- 支持键盘快捷键
- 支持深色/浅色主题切换
- 响应式布局（最小 1280x720）

## 5. 配置文件格式

### 5.1 全局配置 (config.yaml)

```yaml
app:
  name: "WebBrute"
  version: "1.0.0"
  theme: "dark"

browser:
  headless: true
  user_agent: "Mozilla/5.0 ..."
  timeout: 30
  proxy: ""

brute:
  max_concurrent: 10
  request_interval: 1
  smart_delay: true

captcha:
  mode: "manual"  # manual, ocr, platform
  ocr_api: ""
  platform_api: ""

notification:
  webhook_url: ""
  enable_success_notify: true

log:
  level: "info"
  file: "./logs/webbrute.log"
```

### 5.2 爆破任务配置 (task.json)

```json
{
  "task_name": "test_target",
  "target": {
    "url": "https://example.com/login",
    "auth_type": "form",
    "verify_url": "https://example.com/dashboard"
  },
  "credentials": {
    "username_dict": "./dicts/usernames.txt",
    "password_dict": "./dicts/passwords.txt",
    "username": "admin"
  },
  "brute_mode": "password_first",
  "options": {
    "max_concurrent": 10,
    "request_interval": 1,
    "captcha_enabled": false
  }
}
```

## 6. 数据模型

### 6.1 目标 (Target)

```go
type Target struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    URL         string            `json:"url"`
    AuthType    string            `json:"auth_type"`
    Group       string            `json:"group"`
    VerifyURL   string            `json:"verify_url"`
    Headers     map[string]string `json:"headers"`
    Proxy       string            `json:"proxy"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}
```

### 6.2 爆破任务 (BruteTask)

```go
type BruteTask struct {
    ID          string            `json:"id"`
    TargetID    string            `json:"target_id"`
    Mode        string            `json:"mode"`
    Status      string            `json:"status"`
    Progress    float64           `json:"progress"`
    CurrentIdx  int               `json:"current_idx"`
    TotalCount  int               `json:"total_count"`
    SuccessCount int              `json:"success_count"`
    FailedCount  int              `json:"failed_count"`
    CreatedAt   time.Time         `json:"created_at"`
    StartedAt   time.Time         `json:"started_at"`
    FinishedAt  time.Time         `json:"finished_at"`
}
```

### 6.3 结果 (Result)

```go
type Result struct {
    TaskID      string    `json:"task_id"`
    TargetURL   string    `json:"target_url"`
    Username    string    `json:"username"`
    Password    string    `json:"password"`
    Status      string    `json:"status"`
    Reason      string    `json:"reason"`
    Timestamp   time.Time `json:"timestamp"`
}
```

## 7. 验收标准

### 7.1 功能验收

| ID | 验收项 | 验收条件 |
|----|--------|----------|
| AC-001 | 目标管理 | 可以添加、编辑、删除目标 |
| AC-002 | 批量导入 | 可以从文件导入多个目标 |
| AC-003 | 页面识别 | 可以自动识别登录页面 |
| AC-004 | 组件定位 | 可以自动定位用户名/密码输入框 |
| AC-005 | 表单认证 | 可以成功爆破表单认证目标 |
| AC-006 | Basic 认证 | 可以成功爆破 HTTP Basic 认证 |
| AC-007 | 爆破模式 | 支持密码优先/用户名优先/混合模式 |
| AC-008 | 并发控制 | 可以配置并发数和请求间隔 |
| AC-009 | 进度展示 | 可以实时显示爆破进度 |
| AC-010 | 结果保存 | 可以将结果保存为 JSON/CSV |
| AC-011 | 日志输出 | 可以实时输出操作日志 |
| AC-012 | 暂停恢复 | 可以暂停和恢复爆破任务 |

### 7.2 性能验收

| ID | 验收项 | 验收条件 |
|----|--------|----------|
| PC-001 | 启动时间 | 应用启动时间 < 5 秒 |
| PC-002 | 内存占用 | 空闲状态内存占用 < 200MB |
| PC-003 | 并发效率 | 10 并发时，每秒处理 >= 5 请求 |

### 7.3 界面验收

| ID | 验收项 | 验收条件 |
|----|--------|----------|
| UC-001 | 响应式 | 窗口缩放时布局正常 |
| UC-002 | 主题切换 | 支持深色/浅色主题 |
| UC-003 | 操作反馈 | 所有操作有进度反馈 |

## 8. 术语表

| 术语 | 定义 |
|------|------|
| 无头浏览器 | 不显示界面的浏览器，通过程序控制操作网页 |
| 弱口令 | 强度较低的密码，容易被猜测或破解 |
| 爆破 | 通过大量尝试来破解密码的行为 |
| 表单认证 | 通过 HTML 表单提交用户名密码的认证方式 |
| HTTP Basic | HTTP 基本认证，Base64 编码传输凭据 |
| HTTP Digest | HTTP 摘要认证，更安全的认证方式 |
| NTLM | Windows NT LAN Manager 认证协议 |
| 验证码 | 用于防止自动操作的图片挑战 |
| 并发 | 同时执行多个任务的能力 |
