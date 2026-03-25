package toutiao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/example/toutiao-mcp-server/configs"
	"github.com/example/toutiao-mcp-server/cookies"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	log "github.com/sirupsen/logrus"
)

// loginSuccessURLFragments 登录成功后的 URL 片段列表
var loginSuccessURLFragments = []string{
	"www.toutiao.com/?is_new_connect",
	"mp.toutiao.com/profile",
	"creator.toutiao.com",
	"mp.toutiao.com/dashboard",
}

// IsLoginSuccessURL 判断 URL 是否表示登录成功
func IsLoginSuccessURL(url string) bool {
	for _, fragment := range loginSuccessURLFragments {
		if strings.Contains(url, fragment) {
			return true
		}
	}
	return false
}

// ValidateLoginRequest 校验登录请求参数
func ValidateLoginRequest(username, password string) error {
	if strings.TrimSpace(username) == "" {
		return fmt.Errorf("username is required")
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("password is required")
	}
	return nil
}

// LoginAction 登录操作
type LoginAction struct {
	page        *rod.Page
	cookieStore cookies.Cookier
}

// NewLoginAction 创建登录操作
func NewLoginAction(page *rod.Page, cookieStore cookies.Cookier) *LoginAction {
	return &LoginAction{page: page, cookieStore: cookieStore}
}

// Login 执行登录流程
func (a *LoginAction) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	if err := ValidateLoginRequest(username, password); err != nil {
		return nil, err
	}

	// 导航到登录页
	log.Info("Navigating to login page...")
	if err := a.page.Navigate(configs.LoginPage); err != nil {
		return nil, fmt.Errorf("failed to navigate to login page: %w", err)
	}
	if err := a.page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("failed to wait for page load: %w", err)
	}

	// 尝试自动填写账密
	log.Info("Attempting to fill credentials...")
	a.tryFillCredentials(username, password)

	// 轮询等待登录成功（支持人工补充验证码等）
	log.Info("Waiting for login to complete (you may need to complete captcha manually)...")
	if err := a.waitForLoginSuccess(ctx); err != nil {
		return nil, err
	}

	// 保存 Cookie
	if err := a.saveBrowserCookies(); err != nil {
		log.Warnf("Failed to save cookies: %v", err)
	}

	return &LoginResponse{
		Success: true,
		Message: "Login successful",
	}, nil
}

// tryFillCredentials 尝试自动填写账密（不报错，因为页面选择器可能变化）
func (a *LoginAction) tryFillCredentials(username, password string) {
	// 尝试多个选择器找到用户名输入框
	selectors := strings.Split(LoginUsernameInput, ", ")
	for _, sel := range selectors {
		el, err := a.page.Timeout(3 * time.Second).Element(sel)
		if err == nil && el != nil {
			_ = el.Input(username)
			log.Infof("Username filled using selector: %s", sel)
			break
		}
	}

	// 尝试多个选择器找到密码输入框
	pwdSelectors := strings.Split(LoginPasswordInput, ", ")
	for _, sel := range pwdSelectors {
		el, err := a.page.Timeout(3 * time.Second).Element(sel)
		if err == nil && el != nil {
			_ = el.Input(password)
			log.Infof("Password filled using selector: %s", sel)
			break
		}
	}

	// 尝试点击登录按钮
	btnSelectors := strings.Split(LoginSubmitButton, ", ")
	for _, sel := range btnSelectors {
		el, err := a.page.Timeout(3 * time.Second).Element(sel)
		if err == nil && el != nil {
			_ = el.Click(proto.InputMouseButtonLeft, 1)
			log.Infof("Login button clicked using selector: %s", sel)
			break
		}
	}
}

// waitForLoginSuccess 轮询等待登录成功
func (a *LoginAction) waitForLoginSuccess(ctx context.Context) error {
	timeout := 300 * time.Second
	interval := 1 * time.Second
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		info, err := a.page.Info()
		if err == nil && IsLoginSuccessURL(info.URL) {
			log.Infof("Login success detected, URL: %s", info.URL)
			return nil
		}

		elapsed := time.Since(deadline.Add(-timeout))
		if int(elapsed.Seconds())%30 == 0 && elapsed.Seconds() > 0 {
			log.Infof("Still waiting for login... (%d seconds elapsed)", int(elapsed.Seconds()))
		}

		time.Sleep(interval)
	}

	return fmt.Errorf("login timeout after %v", timeout)
}

// saveBrowserCookies 从浏览器保存 Cookie
func (a *LoginAction) saveBrowserCookies() error {
	browserCookies, err := a.page.Cookies(nil)
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	type cookieEntry struct {
		Name     string `json:"name"`
		Value    string `json:"value"`
		Domain   string `json:"domain"`
		Path     string `json:"path"`
		Expires  int64  `json:"expires,omitempty"`
		HTTPOnly bool   `json:"httpOnly"`
		Secure   bool   `json:"secure"`
	}

	var entries []cookieEntry
	for _, c := range browserCookies {
		entries = append(entries, cookieEntry{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  int64(c.Expires),
			HTTPOnly: c.HTTPOnly,
			Secure:   c.Secure,
		})
	}

	data, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("failed to marshal cookies: %w", err)
	}

	return a.cookieStore.SaveCookies(data)
}

// CheckLoginStatus 检查登录状态（通过 HTTP 请求）
func CheckLoginStatus(cookieStore cookies.Cookier) (*LoginStatusResponse, error) {
	data, err := cookieStore.LoadCookies()
	if err != nil || data == nil {
		return &LoginStatusResponse{
			LoggedIn: false,
			Message:  "No cookies found",
		}, nil
	}

	// 构建带 Cookie 的 HTTP 请求
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", configs.Homepage, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 解析 Cookie 并注入
	var cookieList []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(data, &cookieList); err != nil {
		return &LoginStatusResponse{
			LoggedIn: false,
			Message:  "Invalid cookie format",
		}, nil
	}

	for _, c := range cookieList {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}

	resp, err := client.Do(req)
	if err != nil {
		return &LoginStatusResponse{
			LoggedIn: false,
			Message:  fmt.Sprintf("Request failed: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	// 检查是否被重定向到登录页
	finalURL := resp.Request.URL.String()
	if strings.Contains(finalURL, "login") || strings.Contains(finalURL, "auth") {
		return &LoginStatusResponse{
			LoggedIn: false,
			Message:  "Redirected to login page",
		}, nil
	}

	return &LoginStatusResponse{
		LoggedIn: true,
		Message:  "Logged in",
	}, nil
}
