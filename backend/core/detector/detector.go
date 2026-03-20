package detector

import (
	"strings"
)

type FailureRule struct {
	Type    string
	Pattern string
}

type PageState struct {
	URL     string
	Title   string
	HTML    string
	Cookies []string
	Status  int
}

type DetectionResult struct {
	Success    bool
	Reason     string
	Confidence float64
}

func DetectLoginResult(beforeURL, afterURL, afterHTML string) *DetectionResult {
	if checkURLRedirect(beforeURL, afterURL) {
		return &DetectionResult{
			Success:    true,
			Reason:     "Redirected to protected page",
			Confidence: 0.9,
		}
	}

	if checkContentSuccess(afterHTML) {
		return &DetectionResult{
			Success:    true,
			Reason:     "Success indicators found in response",
			Confidence: 0.8,
		}
	}

	if checkFailureIndicators(afterHTML) {
		return &DetectionResult{
			Success:    false,
			Reason:     "Failure indicators found",
			Confidence: 0.9,
		}
	}

	return &DetectionResult{
		Success:    false,
		Reason:     "Unknown status",
		Confidence: 0.5,
	}
}

func checkURLRedirect(beforeURL, afterURL string) bool {
	if beforeURL == afterURL {
		return false
	}

	protectPatterns := []string{
		"dashboard", "home", "profile", "welcome", "account", "settings",
		"admin", "manage", "user", "panel", "index",
	}

	afterURLLower := strings.ToLower(afterURL)
	for _, pattern := range protectPatterns {
		if strings.Contains(afterURLLower, pattern) {
			return true
		}
	}

	return false
}

func checkContentSuccess(html string) bool {
	successPatterns := []string{
		"欢迎", "welcome", "登录成功", "login success", "logged in",
		"sign out", "logout", "个人中心", "profile", "dashboard",
	}

	content := strings.ToLower(html)
	for _, pattern := range successPatterns {
		if strings.Contains(content, pattern) {
			return true
		}
	}

	return false
}

func checkFailureIndicators(html string) bool {
	content := strings.ToLower(html)

	failurePatterns := []string{
		"incorrect", "wrong", "invalid", "failed", "error",
		"错误", "失败", "不正确", "incorrect credentials",
		"invalid credentials", "locked", "disabled", "expired",
		"登录失败", "密码错误", "用户名错误",
	}

	for _, pattern := range failurePatterns {
		if strings.Contains(content, pattern) {
			return true
		}
	}

	return false
}
