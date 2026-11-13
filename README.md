# MSM · Minecraft Server Manager

用 Go、Wails v3 与 Svelte 5 编写的 Minecraft Java 版服务器管理器。

当前完成 **UI 阶段**：本地窗口与 Web UI 共用同一份前端与 API，服务器数据来自模拟层。Java 运行时下载、服务端核心安装与进程管理在后续步骤接入。

![主页](docs/screenshots/home-light.png)

![仪表盘](docs/screenshots/dashboard-light.png)

## 已实现

- 本地 UI（Wails v3 原生窗口，系统原生标题栏）与 Web UI 完全共用页面与接口。
- `msm --web`：只启动 Web UI，不创建本地窗口。
- 主页：无侧栏的服务器列表，支持搜索、启停、复制地址、创建服务器向导（模拟，可选核心版本）。
- 仪表盘：Cloudflare 式监控布局，CPU / 内存 / 玩家 / TPS / 网络 / 磁盘卡片，实时图表与控制台预览。
- 控制台、日志、玩家、文件、世界、备份、模组/插件页面骨架。
- 设置：主题、强调色、远程访问、验证方式（仅 Web）、关于、许可。
- Web 访问验证：关闭 / 密码 / TOTP；初始化与重新初始化只能在本地窗口完成。
- Noto Sans CJK SC 的 GB18030 子集（Regular / Medium / Bold）与 Maple Mono 本地嵌入；IconPark 图标。
- 深色/浅色主题、响应式布局、`prefers-reduced-motion` 支持。

![深色仪表盘](docs/screenshots/dashboard-dark.png)

## 环境要求

- Go 1.26+
- Node.js 22+ 与 npm
- Linux 桌面：GTK4 + WebKitGTK 6.0（Arch：`gtk4 webkitgtk-6.0`）
- Windows：WebView2 运行时（Win10/11 通常已自带）
- macOS：尚未验证

## 构建

```bash
cd frontend
npm ci
npm run build

cd ..
go build -o bin/msm ./cmd/msm
go build -tags server -o bin/msm-server ./cmd/msm
```

`go build -tags server` 生成不链接 GTK/WebKit 的纯 Go 版本，只能以 `--web` 运行，适合没有桌面环境的服务器。

## 运行

```bash
./bin/msm                          # 本地窗口
./bin/msm --web                    # Web UI：http://127.0.0.1:25580
./bin/msm --web --listen 0.0.0.0   # 对外监听（请先启用密码或 TOTP）
./bin/msm --web --port 25580
```

`--web` 默认只监听回环地址。首次运行时，如果尚未初始化，终端会提示完成密码 / TOTP / 关闭验证的选择；在桌面模式下，第一次在设置里启用 Web UI 时会直接打开初始化弹窗，之后也只能在本地窗口重新初始化。Web UI 只保留登录，不提供验证设置或远程访问设置；远程访问只在本地窗口修改。

桌面模式保存远程访问设置后会立即启动或停止监听；Web UI 模式下的监听变更仍需重启。

忘记密码或验证器：

```bash
./bin/msm auth reset   # 清除验证配置；桌面模式在设置里重新初始化，--web 模式下次启动会提示
```

数据目录默认是系统用户配置目录下的 `MSM`（Linux：`~/.config/MSM`），可用 `--data-dir` 指定。

## 开发

```bash
# 终端 1：API 服务
./bin/msm --web --port 25580

# 终端 2：Vite 开发服务器（代理 /api 到 25580）
cd frontend
npm run dev
```

也可以让桌面窗口直接加载 Vite：

```bash
./bin/msm --web --dev-url http://127.0.0.1:5173
```

检查与测试：

```bash
go test ./...
go vet ./...
cd frontend && npm run check
```

浏览器冒烟测试（需要已初始化的实例；目前支持密码模式）：

```bash
cd frontend
MSM_URL=http://127.0.0.1:25580 MSM_PASSWORD=你的密码 npm run test:e2e
```

## 字体

字体源文件不进入仓库。生成网页子集：

```bash
python3 scripts/fonts.py \
  --noto ../NotoSansCJKsc \
  --maple ../MapleMono-Regular.ttf \
  --out frontend/public/fonts
```

生成物（woff2 与 OFL 许可证）会提交到 `frontend/public/fonts/`，构建时复制进 `internal/web/dist` 并嵌入二进制。

## 目录

- `cmd/msm/`：桌面 / `--web` 入口，`-tags server` 时只保留无头逻辑。
- `internal/server/`：HTTP 路由、中间件、WebSocket。
- `internal/auth/`：密码、TOTP、会话、CSRF、限速。
- `internal/mock/`：UI 阶段的服务器与指标模拟层。
- `internal/web/`：嵌入的前端产物。
- `frontend/`：Svelte 5 + Vite 工程。
- `docs/plan-ui.md`：UI 前期规划。
- `docs/screenshots/`：界面截图。

## 许可

项目使用 GPL-3.0，见 [LICENSE](LICENSE)。第三方组件与字体许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
