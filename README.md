# MSM · Minecraft Server Manager

MSM 是一个使用 Go、Wails v3 与 Svelte 5 编写的 Minecraft Java 版服务器管理器，提供本地桌面窗口和 Web UI。

## 编译

需要 Go 1.26+、Node.js 22+ 与 npm。Linux 桌面构建还需要 GTK4 和 WebKitGTK 6.0。

```bash
cd frontend
npm ci
npm run build

cd ..
go build -o bin/msm ./cmd/msm
go build -tags server -o bin/msm-server ./cmd/msm
```

Windows 桌面版本可添加 `-ldflags="-H windowsgui"`，进一步避免启动时创建控制台窗口。

`bin/msm` 是桌面版本；`bin/msm-server` 使用 `-tags server` 构建，不链接 GTK/WebKit，可通过 `--web` 以纯 Web 模式运行。

## 许可

本项目使用 GPL-3.0授权

本项目使用 Noto Sans CJK、Maple Mono 并遵循其 OFL-1.1 协议
