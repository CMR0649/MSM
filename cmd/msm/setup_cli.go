package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/CMR0649/MSM/internal/auth"
	"github.com/CMR0649/MSM/internal/config"
	"golang.org/x/term"
)

func interactiveSetup(m *auth.Manager) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("Web UI 尚未初始化，请在终端中交互初始化，或先在本地界面完成初始化")
	}
	fmt.Println("Web UI 尚未初始化。")
	fmt.Print("是否现在初始化？[y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && strings.TrimSpace(answer) == "" {
		return fmt.Errorf("未初始化，已退出")
	}
	if !strings.EqualFold(strings.TrimSpace(answer), "y") {
		return fmt.Errorf("未初始化，已退出")
	}

	fmt.Println("1) 密码")
	fmt.Println("2) 2FA (TOTP)")
	fmt.Println("3) 关闭验证")
	fmt.Print("选择验证方式 [1-3]: ")
	choice, _ := reader.ReadString('\n')
	switch strings.TrimSpace(choice) {
	case "1":
		password, err := readPassword("密码（至少 8 位）: ")
		if err != nil {
			return err
		}
		confirm, err := readPassword("确认密码: ")
		if err != nil {
			return err
		}
		if password != confirm {
			return fmt.Errorf("两次输入的密码不一致")
		}
		if err := m.Setup(config.ModePassword, password, ""); err != nil {
			return err
		}
	case "2":
		secret, url, err := m.BeginTOTP()
		if err != nil {
			return err
		}
		fmt.Println("密钥:", secret)
		fmt.Println("链接:", url)
		fmt.Print("6 位验证码: ")
		code, _ := reader.ReadString('\n')
		if err := m.Setup(config.ModeTOTP, "", strings.TrimSpace(code)); err != nil {
			return err
		}
	case "3":
		fmt.Print("关闭验证后任何人都能访问，确认？[y/N] ")
		confirm, _ := reader.ReadString('\n')
		if !strings.EqualFold(strings.TrimSpace(confirm), "y") {
			return fmt.Errorf("已取消")
		}
		if err := m.Setup(config.ModeNone, "", ""); err != nil {
			return err
		}
	default:
		return fmt.Errorf("无效的选择")
	}
	fmt.Println("初始化完成。")
	return nil
}

func readPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(value)), nil
	}
	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}
