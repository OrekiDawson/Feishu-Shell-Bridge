package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type RegistrationBegin struct {
	DeviceCode, UserCode, VerificationURL string
	Interval, ExpiresIn                   int
}
type RegistrationResult struct{ AppID, AppSecret, Domain, OwnerOpenID string }
type registrationState struct {
	DeviceCode, UserCode, VerificationURL, Domain string
	Interval, ExpiresIn                           int
	StartedAt                                     time.Time
}

var registrationBaseURL = accountsBase

func accountsBase(domain string) string {
	if domain == "lark" {
		return "https://accounts.larksuite.com"
	}
	return "https://accounts.feishu.cn"
}
func openBase(domain string) string {
	if domain == "lark" {
		return "https://open.larksuite.com"
	}
	return "https://open.feishu.cn"
}

func registrationRequest(ctx context.Context, domain string, values url.Values) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, registrationBaseURL(domain)+"/oauth/v1/app/registration", strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("飞书注册接口返回无效响应（HTTP %s）", resp.Status)
	}
	if resp.StatusCode >= 400 && values.Get("action") != "poll" {
		return body, fmt.Errorf("飞书注册接口 HTTP %s: %s", resp.Status, publicError(body))
	}
	return body, nil
}

func beginRegistration(ctx context.Context, domain string) (RegistrationBegin, error) {
	body, err := registrationRequest(ctx, domain, url.Values{"action": {"begin"}, "archetype": {"PersonalAgent"}, "auth_method": {"client_secret"}, "request_user_info": {"open_id tenant_brand"}})
	if err != nil {
		return RegistrationBegin{}, err
	}
	device, _ := body["device_code"].(string)
	userCode, _ := body["user_code"].(string)
	if device == "" || userCode == "" {
		return RegistrationBegin{}, errors.New("飞书注册接口未返回 device_code/user_code")
	}
	interval := intValue(body["interval"], 5)
	expires := intValue(body["expires_in"], 300)
	verification, _ := body["verification_uri_complete"].(string)
	if verification == "" {
		verification = openBase(domain) + "/page/cli?user_code=" + url.QueryEscape(userCode)
	}
	return RegistrationBegin{DeviceCode: device, UserCode: userCode, VerificationURL: verification, Interval: interval, ExpiresIn: expires}, nil
}

func pollRegistration(ctx context.Context, domain string, begin RegistrationBegin, onPoll func()) (RegistrationResult, error) {
	interval := time.Duration(maxInt(begin.Interval, 1)) * time.Second
	deadline := time.Now().Add(time.Duration(begin.ExpiresIn) * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return RegistrationResult{}, ctx.Err()
		case <-time.After(interval):
		}
		body, err := registrationRequest(ctx, domain, url.Values{"action": {"poll"}, "device_code": {begin.DeviceCode}})
		if err != nil {
			onPoll()
			continue
		}
		onPoll()
		if id, _ := body["client_id"].(string); id != "" {
			secret, _ := body["client_secret"].(string)
			if secret == "" {
				return RegistrationResult{}, errors.New("注册成功但未返回 client_secret")
			}
			owner := ""
			if ui, ok := body["user_info"].(map[string]any); ok {
				owner, _ = ui["open_id"].(string)
				if brand, _ := ui["tenant_brand"].(string); brand == "lark" {
					domain = "lark"
				}
			}
			return RegistrationResult{AppID: id, AppSecret: secret, Domain: domain, OwnerOpenID: owner}, nil
		}
		switch body["error"] {
		case "access_denied":
			return RegistrationResult{}, errors.New("用户拒绝了飞书机器人注册")
		case "expired_token", "invalid_grant":
			return RegistrationResult{}, errors.New("飞书注册二维码已过期，请重新运行 setup")
		}
		if e, _ := body["error"].(string); e == "slow_down" {
			interval += 5 * time.Second
		}
	}
	return RegistrationResult{}, errors.New("飞书机器人注册超时，请重新运行 setup")
}

func intValue(v any, fallback int) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		if i, err := strconv.Atoi(n); err == nil {
			return i
		}
	}
	return fallback
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func publicError(body map[string]any) string {
	for _, key := range []string{"error_description", "msg", "error"} {
		if s, ok := body[key].(string); ok && s != "" {
			return s
		}
	}
	return "未知错误"
}

func validateBotCredentials(ctx context.Context, result RegistrationResult) error {
	payload, _ := json.Marshal(map[string]string{"app_id": result.AppID, "app_secret": result.AppSecret})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openBase(result.Domain)+"/open-apis/auth/v3/tenant_access_token/internal", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var tokenBody map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&tokenBody); err != nil {
		return errors.New("机器人凭据验证返回无效响应")
	}
	token, _ := tokenBody["tenant_access_token"].(string)
	if resp.StatusCode >= 400 || token == "" {
		return fmt.Errorf("机器人凭据验证失败: %s", publicError(tokenBody))
	}
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, openBase(result.Domain)+"/open-apis/bot/v3/info", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var botBody map[string]any
	if err = json.NewDecoder(resp.Body).Decode(&botBody); err != nil {
		return errors.New("机器人信息验证返回无效响应")
	}
	if resp.StatusCode >= 400 || intValue(botBody["code"], 0) != 0 {
		return fmt.Errorf("机器人信息验证失败: %s", publicError(botBody))
	}
	return nil
}

func statePath(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), ".registration-state.json")
}
func saveRegistrationState(path string, state registrationState) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".registration-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err = tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
func loadRegistrationState(path string) (registrationState, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return registrationState{}, false
	}
	var s registrationState
	if json.Unmarshal(b, &s) != nil || s.DeviceCode == "" || time.Now().After(s.StartedAt.Add(time.Duration(s.ExpiresIn)*time.Second)) {
		return registrationState{}, false
	}
	return s, true
}

func registrationBegin(path, domain string) (RegistrationBegin, error) {
	if s, ok := loadRegistrationState(statePath(path)); ok && s.Domain == domain {
		remaining := int(time.Until(s.StartedAt.Add(time.Duration(s.ExpiresIn) * time.Second)).Seconds())
		return RegistrationBegin{DeviceCode: s.DeviceCode, UserCode: s.UserCode, VerificationURL: s.VerificationURL, Interval: s.Interval, ExpiresIn: remaining}, nil
	}
	return beginRegistration(context.Background(), domain)
}
