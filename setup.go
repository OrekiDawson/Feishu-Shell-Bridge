package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

// runSetup opens the developer console for QR login and writes secrets only
// to a local 0600 config file. The QR scan itself remains in the user's browser.
func runSetup() error {
	path := os.Getenv("FEISHU_SHELL_CONFIG")
	if path == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		path = filepath.Join(base, "feishu-shell-bridge", "config.yaml")
	}
	const consoleURL = "https://open.feishu.cn/app"
	if err := printQR(consoleURL); err != nil {
		return fmt.Errorf("生成登录二维码: %w", err)
	}
	if err := openDeveloperConsole(); err != nil {
		fmt.Fprintln(os.Stderr, "无法自动打开浏览器，请手动访问 "+consoleURL)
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
		return fmt.Errorf("App ID 不能为空")
	}
	fmt.Print("App Secret（输入不会回显）：")
	secretBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("读取 App Secret: %w", err)
	}
	secret := strings.TrimSpace(string(secretBytes))
	if secret == "" {
		return fmt.Errorf("App Secret 不能为空")
	}
	openID, err := read("授权用户 open_id（ou_...）：")
	if err != nil {
		return err
	}
	if openID == "" {
		return fmt.Errorf("open_id 不能为空")
	}
	cfg := Config{AppID: appID, AppSecret: secret, AllowedOpenIDs: []string{openID}, OutputBatchMS: 120, MaxMessageBytes: 2800, DedupeTTL: defaultDedupeTTL}
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	fmt.Printf("配置已写入 %s（权限 600）\n", path)
	return nil
}

func printQR(url string) error {
	q, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return err
	}
	fmt.Printf("\n请用飞书扫一扫登录开发者后台：\n%s\n链接：%s\n\n扫码完成后回到此终端继续。\n", q.ToString(false), url)
	return nil
}

func openDeveloperConsole() error {
	url := "https://open.feishu.cn/app"
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
