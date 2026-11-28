package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

func runSetup(args []string) error {
	flags := flag.NewFlagSet("setup", flag.ContinueOnError)
	agent := flags.Bool("agent", false, "输出 NDJSON 并在后台轮询授权")
	manual := flags.Bool("manual", false, "跳过自动注册，手动输入已有凭据")
	domain := flags.String("domain", "feishu", "feishu 或 lark")
	timeout := flags.Int("timeout", 600, "注册超时秒数")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *domain != "feishu" && *domain != "lark" {
		return fmt.Errorf("domain 必须是 feishu 或 lark")
	}
	path := configPath()
	if *agent {
		return runAgentSetup(path, *domain, *timeout)
	}
	if !*manual {
		return runInteractiveRegistration(path, *domain, *timeout)
	}
	return runManualSetup(path)
}

func configPath() string {
	if path := os.Getenv("FEISHU_SHELL_CONFIG"); path != "" {
		return path
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(base, "feishu-shell-bridge", "config.yaml")
}

func runInteractiveRegistration(path, domain string, timeout int) error {
	ctx := context.Background()
	begin, err := registrationBegin(path, domain)
	if err != nil {
		fmt.Printf("自动注册不可用：%v\n回退到手动配置。\n", err)
		return runManualSetup(path)
	}
	if err := printQR(begin.VerificationURL); err != nil {
		return err
	}
	if err := openURL(begin.VerificationURL); err != nil {
		fmt.Fprintln(os.Stderr, "无法自动打开授权链接，请用手机飞书扫描二维码或手动打开链接")
	}
	begin.ExpiresIn = minInt(begin.ExpiresIn, timeout)
	if err := saveRegistrationState(statePath(path), registrationState{DeviceCode: begin.DeviceCode, UserCode: begin.UserCode, VerificationURL: begin.VerificationURL, Domain: domain, Interval: begin.Interval, ExpiresIn: begin.ExpiresIn, StartedAt: time.Now()}); err != nil {
		return err
	}
	fmt.Println("等待飞书扫码授权…")
	result, err := pollRegistration(ctx, domain, begin, func() { fmt.Print("."); _ = os.Stdout.Sync() })
	fmt.Println()
	if err != nil {
		return err
	}
	return finishSetup(path, result)
}

func runManualSetup(path string) error {
	if err := openDeveloperConsole(); err != nil {
		fmt.Fprintln(os.Stderr, "无法自动打开浏览器，请手动访问 https://open.feishu.cn/app")
	}
	in := bufio.NewReader(os.Stdin)
	read := func(label string) (string, error) {
		fmt.Print(label)
		s, err := in.ReadString('\n')
		return strings.TrimSpace(s), err
	}
	appID, err := read("App ID（cli_...）：")
	if err != nil {
		return err
	}
	if appID == "" {
		return errors.New("App ID 不能为空")
	}
	fmt.Print("App Secret（输入不会回显）：")
	secretBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("读取 App Secret: %w", err)
	}
	secret := strings.TrimSpace(string(secretBytes))
	if secret == "" {
		return errors.New("App Secret 不能为空")
	}
	openID, err := read("授权用户 open_id（ou_...）：")
	if err != nil {
		return err
	}
	if openID == "" {
		return errors.New("open_id 不能为空")
	}
	cfg := Config{AppID: appID, AllowedOpenIDs: []string{openID}, OwnerOpenID: openID, Domain: "feishu", OutputBatchMS: 120, MaxMessageBytes: 2800, DedupeTTL: defaultDedupeTTL}
	return writeConfigAndSecret(path, cfg, secret)
}

func finishSetup(path string, result RegistrationResult) error {
	if err := validateBotCredentials(context.Background(), result); err != nil {
		return fmt.Errorf("机器人凭据未验证，未写入配置：%w", err)
	}
	if err := finishSetupSilent(path, result); err != nil {
		return err
	}
	fmt.Printf("机器人已注册，App ID=%s\n配置已写入 %s\n配置指南：%s\n", result.AppID, path, filepath.Join(filepath.Dir(path), "feishu-shell-bridge-config-guide.md"))
	return nil
}

func finishSetupSilent(path string, result RegistrationResult) error {
	if result.OwnerOpenID == "" {
		return errors.New("注册成功但未返回创建者 open_id，拒绝写入未授权配置")
	}
	cfg := Config{AppID: result.AppID, AllowedOpenIDs: []string{result.OwnerOpenID}, OwnerOpenID: result.OwnerOpenID, Domain: result.Domain, OutputBatchMS: 120, MaxMessageBytes: 2800, DedupeTTL: defaultDedupeTTL}
	if err := writeConfigAndSecret(path, cfg, result.AppSecret); err != nil {
		return err
	}
	_ = os.Remove(statePath(path))
	guide := filepath.Join(filepath.Dir(path), "feishu-shell-bridge-config-guide.md")
	return atomicPrivateWrite(guide, []byte(configurationGuide(result)))
}

func writeConfigAndSecret(path string, cfg Config, secret string) error {
	secretPath := filepath.Join(filepath.Dir(path), "credentials")
	cfg.CredentialsFile = secretPath
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if err := atomicPrivateWrite(secretPath, []byte(secret+"\n")); err != nil {
		return err
	}
	return atomicPrivateWrite(path, b)
}

func atomicPrivateWrite(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".write-*")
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

func configurationGuide(r RegistrationResult) string {
	host := "feishu.cn"
	if r.Domain == "lark" {
		host = "larksuite.com"
	}
	return fmt.Sprintf("# Feishu Shell Bridge 配置指南\n\nApp ID: `%s`\n\n已自动完成：扫码注册机器人、获取凭据、创建者 open_id 白名单、WebSocket 连接模式。\n\n请在应用后台确认/补充以下最小配置：\n\n- 机器人能力已启用\n- 权限：`im:message.p2p_msg:readonly`、`im:message:send_as_bot`\n- 事件：`im.message.receive_v1`\n- 事件接收方式：WebSocket 长连接\n- 如需发布/管理员审批，请按飞书后台提示完成后再启动服务。\n\n应用后台：https://open.%s/app/%s\n", r.AppID, host, url.PathEscape(r.AppID))
}

func runAgentSetup(path, domain string, timeout int) error {
	emit := func(v any) { b, _ := json.Marshal(v); fmt.Println(string(b)) }
	emit(map[string]any{"type": "progress", "step": "init", "status": "started"})
	begin, err := registrationBegin(path, domain)
	if err != nil {
		emit(map[string]any{"type": "failed", "step": "bot_registration", "reason": "registration_failed", "retryable": true, "message": err.Error()})
		return err
	}
	begin.ExpiresIn = minInt(begin.ExpiresIn, timeout)
	_ = saveRegistrationState(statePath(path), registrationState{DeviceCode: begin.DeviceCode, UserCode: begin.UserCode, VerificationURL: begin.VerificationURL, Domain: domain, Interval: begin.Interval, ExpiresIn: begin.ExpiresIn, StartedAt: time.Now()})
	emit(map[string]any{"type": "progress", "step": "bot_registration", "status": "started"})
	emit(map[string]any{"type": "action_required", "step": "bot_registration", "verification_url": begin.VerificationURL, "user_code": begin.UserCode, "expires_in": begin.ExpiresIn})
	result, err := pollRegistration(context.Background(), domain, begin, func() {})
	if err != nil {
		emit(map[string]any{"type": "failed", "step": "bot_registration", "reason": "registration_failed", "retryable": true, "message": err.Error()})
		return err
	}
	emit(map[string]any{"type": "progress", "step": "bot_credentials_validation", "status": "started"})
	if err := validateBotCredentials(context.Background(), result); err != nil {
		emit(map[string]any{"type": "failed", "step": "bot_credentials_validation", "reason": "error", "retryable": true, "message": err.Error()})
		return err
	}
	emit(map[string]any{"type": "progress", "step": "bot_credentials_validation", "status": "completed"})
	if err := finishSetupSilent(path, result); err != nil {
		emit(map[string]any{"type": "failed", "step": "config", "reason": "error", "retryable": false, "message": err.Error()})
		return err
	}
	emit(map[string]any{"type": "progress", "step": "bot_registration", "status": "completed", "detail": map[string]any{"app_id": result.AppID, "brand": result.Domain}})
	emit(map[string]any{"type": "completed", "config_dir": filepath.Dir(path), "app_id": result.AppID, "service_status": "not_started", "guide_file_url": "file://" + filepath.Join(filepath.Dir(path), "feishu-shell-bridge-config-guide.md")})
	return nil
}

func printQR(link string) error {
	q, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		return err
	}
	fmt.Printf("\n请用飞书扫一扫完成机器人注册：\n%s\n授权链接：%s\n\n扫码完成后程序会自动轮询注册结果。\n", q.ToString(false), link)
	return nil
}
func openDeveloperConsole() error { return openURL("https://open.feishu.cn/app") }
func openURL(link string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", link)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	return cmd.Start()
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
