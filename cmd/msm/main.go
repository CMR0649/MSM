package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/CMR0649/MSM/internal/config"
	"github.com/CMR0649/MSM/internal/server"
	"github.com/CMR0649/MSM/internal/version"
)

func main() {
	if handleAuthReset() {
		return
	}
	var (
		webMode     bool
		listen      string
		port        int
		devURL      string
		dataDir     string
		showVersion bool
	)
	flag.BoolVar(&webMode, "web", false, "只启动 Web UI，不创建本地窗口")
	flag.StringVar(&listen, "listen", "", "Web UI 监听地址，默认取配置（127.0.0.1）")
	flag.IntVar(&port, "port", 0, "Web UI 端口，默认取配置（25580）")
	flag.StringVar(&devURL, "dev-url", "", "开发模式：从 Vite 开发服务器加载前端")
	flag.StringVar(&dataDir, "data-dir", "", "数据目录，默认使用系统用户配置目录下的 MSM")
	flag.BoolVar(&showVersion, "version", false, "打印版本并退出")
	flag.Parse()

	if showVersion {
		fmt.Println("MSM " + version.String())
		return
	}
	if devURL != "" && !webMode {
		log.Fatal("--dev-url 需要与 --web 一起使用")
	}
	if dataDir != "" {
		if err := os.Setenv("MSM_DATA_DIR", dataDir); err != nil {
			log.Fatal(err)
		}
	}

	cfgPath, err := config.DefaultPath()
	if err != nil {
		log.Fatalf("无法确定配置目录: %v", err)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}
	if webMode {
		cfg.Web.Enabled = true
		if listen != "" {
			cfg.Web.Listen = listen
		}
		if port != 0 {
			cfg.Web.Port = port
		}
	}

	shell := "desktop"
	if webMode {
		shell = "web"
	}
	app := server.New(cfg, cfgPath, shell, devURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app.StartBackground(ctx)

	if webMode {
		addr := net.JoinHostPort(cfg.Web.Listen, strconv.Itoa(cfg.Web.Port))
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			log.Fatalf("Web UI 监听失败（%s）: %v", addr, err)
		}
		printWebURL(cfg)
		if err := app.Serve(ctx, ln); err != nil {
			log.Fatal(err)
		}
		return
	}

	localLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("本地服务监听失败: %v", err)
	}
	localURL := app.LocalURL(localLn.Addr().String())
	go func() {
		if err := app.Serve(ctx, localLn); err != nil {
			log.Printf("本地服务退出: %v", err)
		}
	}()

	if cfg.Web.Enabled {
		addr := net.JoinHostPort(cfg.Web.Listen, strconv.Itoa(cfg.Web.Port))
		webLn, err := net.Listen("tcp", addr)
		if err != nil {
			log.Printf("Web UI 监听失败（%s）: %v", addr, err)
		} else {
			log.Printf("Web UI 已启用: %s", displayURL(cfg.Web.Listen, cfg.Web.Port))
			go func() {
				if err := app.Serve(ctx, webLn); err != nil {
					log.Printf("Web UI 退出: %v", err)
				}
			}()
		}
	}

	if err := runDesktop(app, localURL); err != nil {
		log.Fatalf("桌面窗口启动失败: %v", err)
	}
	stop()
}

func handleAuthReset() bool {
	args := os.Args[1:]
	reset := false
	for i, arg := range args {
		if arg == "--data-dir" && i+1 < len(args) {
			_ = os.Setenv("MSM_DATA_DIR", args[i+1])
		}
		if arg == "auth" && i+1 < len(args) && args[i+1] == "reset" {
			reset = true
		}
	}
	if !reset {
		return false
	}
	path, err := config.DefaultPath()
	if err != nil {
		log.Fatalf("无法确定配置目录: %v", err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}
	cfg.Auth = config.Auth{}
	if err := cfg.Save(path); err != nil {
		log.Fatalf("写入配置失败: %v", err)
	}
	fmt.Println("已清除访问验证配置，请重启 MSM 后重新初始化。")
	return true
}

func printWebURL(cfg *config.Config) {
	url := displayURL(cfg.Web.Listen, cfg.Web.Port)
	fmt.Printf("MSM Web UI: %s\n", url)
	if cfg.Auth.Mode == config.ModeUnset {
		fmt.Println("首次使用请在本机打开上面的地址完成初始化。")
	}
	if cfg.Web.Listen != "127.0.0.1" && cfg.Web.Listen != "localhost" {
		fmt.Println("当前监听非回环地址，请确认已设置密码或 TOTP。")
	}
}

func displayURL(host string, port int) string {
	h := host
	if host == "" || host == "0.0.0.0" || host == "::" {
		h = "127.0.0.1"
	}
	return fmt.Sprintf("http://%s:%d", h, port)
}
