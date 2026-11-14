# MSM · Minecraft Server Manager

用 Go、Wails v3 与 Svelte 5 编写的 Minecraft Java 版服务器管理器。

当前完成 **UI、Java 运行时与服务器管理**：本地窗口与 Web UI 共用同一份前端与 API；Java 运行时可扫描、下载、启用/禁用与删除；可下载/安装服务端核心、启停服务器、查看实时指标与操作控制台。

![主页](docs/screenshots/server-real-home.png)

![仪表盘](docs/screenshots/server-real-dashboard.png)

## 已实现

- 本地 UI（Wails v3 原生窗口，系统原生标题栏）与 Web UI 完全共用页面与接口。
- `msm --web`：只启动 Web UI，不创建本地窗口。
- 主页：无侧栏的服务器列表，支持搜索、启停、复制地址、新建服务器弹窗（核心下载、EULA、自动匹配 Java）。
- 仪表盘：读取真实进程的 CPU / 内存 / 玩家人数，保留控制台预览。
- 控制台：实时日志、命令输入；日志/玩家/文件/备份/模组页面仍为骨架。
- 服务器设置：以表单修改 `server.properties` 与内存分配。
- 世界：查看世界种子，启用/禁用常用游戏规则。
- 备份：将世界存档压缩到 `backup/`，可从备份恢复。
- 导入：主页可导入由导出功能生成的服务器 ZIP。
- 设置：主题、强调色、远程访问、验证方式（仅本地）、Java 管理、关于、许可。
- Web 访问验证：关闭 / 密码 / TOTP；本机回环访问免验证，远程访问需要验证；初始化与重新初始化只在本地回环访问中提供。
- 服务端核心：Vanilla、Snapshot、Paper、Purpur、Fabric、Quilt、Forge、NeoForge、Spigot；使用所选 Java 运行，支持 EULA、server.properties、启停与重启。
- Minecraft 与核心/加载器版本从官方 API 或 BMCLAPI 获取，创建时默认不选择。
- 下载源：设置页可在官方源与 BMCLAPI 之间切换。
- Java 管理：读取系统 Java、扫描 `./java/J8|J16|J17|J21|J25`、Zulu JDK 下载（校验 SHA-256）、启用/禁用、删除（仅托管运行时）；托管 Java 优先。
- Java 版本按 Minecraft 版本自动匹配，快照版本通过 Mojang version manifest 解析；新建服务器时缺失 Java 可直接下载。
- Noto Sans CJK SC 的 GB18030 子集（Regular / Medium / Bold）与 Maple Mono 本地嵌入；IconPark 图标。
- 深色/浅色主题、响应式布局、`prefers-reduced-motion` 支持。

![控制台](docs/screenshots/server-real-console.png)

![Java 管理](docs/screenshots/java-manager.png)

![服务器设置](docs/screenshots/server-settings.png)

![世界](docs/screenshots/server-world.png)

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

`--web` 默认只监听回环地址。首次运行时，如果尚未初始化，终端会提示完成密码 / TOTP / 关闭验证的选择；在桌面模式下，第一次在设置里启用 Web UI 时会直接打开初始化弹窗。

本机回环访问（包括在浏览器打开 `127.0.0.1` / `localhost`）视为本地 UI，不要求登录，并显示远程访问与验证设置；其他地址访问 Web UI 才需要密码或 TOTP。远程访问设置和重新初始化只在本地回环访问中提供。

远程访问设置只在本地回环访问中显示；切换启用状态或修改监听地址/端口后立即启动或停止监听，没有保存按钮。

忘记密码或验证器：

```bash
./bin/msm auth reset   # 清除验证配置；桌面模式在设置里重新初始化，--web 模式下次启动会提示
```

MSM 是便携程序：配置保存在可执行文件同目录的 `MSM.conf`，Java 下载到同目录的 `java/J8|J16|J17|J21|J25`，服务器数据在同目录的 `servers/`（`servers.json` 与各实例目录）。程序目录需要可写。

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

## Java 版本对应

| Minecraft | Java |
|---|---|
| ≤ 1.16.5 | 8 |
| 1.17 / 1.17.1 | 16 |
| 1.18 – 1.20.4 | 17 |
| 1.20.5 – 1.21.11 | 21 |
| ≥ 26.1 | 25 |

Java 下载源统一为 Azul Zulu JDK；快照版本读取 Mojang version manifest 的 `javaVersion.majorVersion`。

核心下载源可在设置中选择官方源或 [BMCLAPI](https://bmclapidoc.bangbang93.com/)。BMCLAPI 覆盖 Minecraft、Fabric、Forge、NeoForge；Paper、Purpur、Spigot 与 Quilt 仍使用官方源。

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
- `internal/java/`：Java 扫描、版本映射、Zulu 下载、解压与运行时管理。
- `internal/mock/`：服务器实例、进程、控制台与指标管理（包名沿用历史名称）。
- `internal/cores/`：各服务端核心的下载与安装。
- `internal/web/`：嵌入的前端产物。
- `frontend/`：Svelte 5 + Vite 工程。
- `docs/plan-ui.md`：UI 前期规划。
- `docs/screenshots/`：界面截图。

## 许可

本项目使用 GPL-3.0授权

本项目使用 Noto Sans CJK、Maple Mono 并遵循其 OFL-1.1 协议
