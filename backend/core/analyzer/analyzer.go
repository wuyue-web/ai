package analyzer

import (
	"regexp"
	"strings"
)

type FormInfo struct {
	Action        string
	Method        string
	UsernameField *FieldInfo
	PasswordField *FieldInfo
	CaptchaField  *FieldInfo
	SubmitButton  *FieldInfo
	FormSelector  string
}

type FieldInfo struct {
	Name     string
	ID       string
	Class    string
	Type     string
	XPath    string
	Selector string
}

type AuthType string

const (
	AuthTypeForm    AuthType = "form"
	AuthTypeBasic   AuthType = "basic"
	AuthTypeDigest  AuthType = "digest"
	AuthTypeNTLM    AuthType = "ntlm"
	AuthTypeUnknown AuthType = "unknown"
)

type PageInfo struct {
	URL        string
	Title      string
	HTML       string
	AuthType   AuthType
	IsLogin    bool
	Forms      []FormInfo
	HasCaptcha bool
	CaptchaImg string
}

func AnalyzeHTML(url, title, html string) *PageInfo {
	info := &PageInfo{
		URL:      url,
		Title:    title,
		HTML:     html,
		AuthType: AuthTypeUnknown,
		IsLogin:  false,
	}

	info.detectLoginPage()
	info.detectAuthType()
	info.detectForms()

	return info
}

func (p *PageInfo) detectLoginPage() {
	loginIndicators := []string{
		"login", "signin", "sign-in", "log-in", "username", "password",
		"登录", "账号", "用户名", "密码", "signin", "authent",
	}

	htmlLower := strings.ToLower(p.HTML)

	for _, indicator := range loginIndicators {
		if strings.Contains(htmlLower, indicator) {
			p.IsLogin = true
			break
		}
	}

	formPattern := regexp.MustCompile(`<form[^>]*>`)
	if formPattern.MatchString(p.HTML) {
		p.IsLogin = true
	}

	passwordInput := regexp.MustCompile(`<input[^>]*type=["']?password["']?[^>]*>`)
	if passwordInput.MatchString(p.HTML) {
		p.IsLogin = true
	}
}

func (p *PageInfo) detectAuthType() {
	if strings.Contains(p.HTML, `<form`) || strings.Contains(p.HTML, `<input`) {
		p.AuthType = AuthTypeForm
		return
	}

	if strings.Contains(p.HTML, `www-authenticate`) {
		if strings.Contains(p.HTML, `digest`) {
			p.AuthType = AuthTypeDigest
		} else if strings.Contains(p.HTML, `ntlm`) {
			p.AuthType = AuthTypeNTLM
		} else {
			p.AuthType = AuthTypeBasic
		}
		return
	}

	p.AuthType = AuthTypeUnknown
}

func (p *PageInfo) detectForms() {
	formRegex := regexp.MustCompile(`<form[^>]*>([\s\S]*?)</form>`)
	formMatches := formRegex.FindAllStringSubmatch(p.HTML, -1)

	inputRegex := regexp.MustCompile(`<input[^>]*>`)
	passwordRegex := regexp.MustCompile(`type=["']?password["']?`)
	submitRegex := regexp.MustCompile(`<button[^>]*>|<input[^>]*type=["']?submit["']?[^>]*>`)

	for _, formMatch := range formMatches {
		formTag := formMatch[0]
		formContent := formMatch[1]

		form := FormInfo{
			FormSelector: formTag,
		}

		if action := extractAttribute(formTag, "action"); action != "" {
			form.Action = action
		}
		if method := extractAttribute(formTag, "method"); method != "" {
			form.Method = method
		}

		inputs := inputRegex.FindAllString(formContent, -1)
		for _, input := range inputs {
			field := parseInput(input)
			if field == nil {
				continue
			}

			if passwordRegex.MatchString(input) {
				form.PasswordField = field
			} else if isUsernameField(field) {
				form.UsernameField = field
			} else if isCaptchaField(field) {
				form.CaptchaField = field
			}
		}

		submitButtons := submitRegex.FindAllString(formContent, -1)
		if len(submitButtons) > 0 {
			form.SubmitButton = parseInput(submitButtons[0])
		}

		if form.UsernameField != nil && form.PasswordField != nil {
			p.Forms = append(p.Forms, form)
		}
	}
}

func parseInput(inputTag string) *FieldInfo {
	field := &FieldInfo{}

	field.Name = extractAttribute(inputTag, "name")
	field.ID = extractAttribute(inputTag, "id")
	field.Class = extractAttribute(inputTag, "class")
	field.Type = extractAttribute(inputTag, "type")

	if field.Name != "" {
		field.Selector = `input[name="` + field.Name + `"]`
	} else if field.ID != "" {
		field.Selector = `#` + field.ID
	} else if field.Class != "" {
		field.Selector = `.` + strings.Split(field.Class, " ")[0]
	} else {
		return nil
	}

	return field
}

func extractAttribute(tag, attr string) string {
	pattern := regexp.MustCompile(attr + `=["']?([^"'\s>]+)`)
	match := pattern.FindStringSubmatch(tag)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}

func isUsernameField(field *FieldInfo) bool {
	if field == nil {
		return false
	}
	usernameIndicators := []string{"user", "name", "login", "email", "account", "账号", "用户名"}
	nameLower := strings.ToLower(field.Name)
	for _, indicator := range usernameIndicators {
		if strings.Contains(nameLower, indicator) {
			return true
		}
	}
	return false
}

func isCaptchaField(field *FieldInfo) bool {
	if field == nil {
		return false
	}
	captchaIndicators := []string{"captcha", "verify", "code", "验证码", "captcha", "recaptcha"}
	nameLower := strings.ToLower(field.Name)
	for _, indicator := range captchaIndicators {
		if strings.Contains(nameLower, indicator) {
			return true
		}
	}
	return false
}
