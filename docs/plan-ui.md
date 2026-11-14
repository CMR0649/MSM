# MSM UI 前期规划

> 状态：待评审
> 分支：`dev`
> 范围：UI 外壳、交互、Web 访问入口、Java 运行时与服务器管理；文件/备份/模组等管理能力留到后续步骤
> 更新：2026-11-13

## 1. 目标与边界

MSM（Minecraft Server Manager）是 Go 编写的 Minecraft Java 版服务器管理软件。本阶段只交付 UI，但 UI 的数据结构、API 与目录结构要为后续管理功能留好接口。

本阶段目标：

- 本地 UI：Wails v3 原生窗口，系统原生标题栏，无登录。
- Web UI：与本地 UI 同一份 SPA、同一套 API；可选密码 / TOTP 二选一，或关闭验证。
- `msm --web`：不创建任何本地窗口，直接启动 Web UI。
- Windows 10 Fluent 风格：亚克力、4px 圆角、细边框、克制动效。
- 主页以列表展示服务器，不显示侧栏；服务器页改名为「仪表盘」，采用 Cloudflare 仪表盘式监控布局，保留 IP 与端口展示。
- 字体：界面 Noto Sans CJK SC > Maple Mono > 系统字体；命令行 Maple Mono > Noto Sans CJK SC > 系统字体；图标使用 IconPark。

本阶段非目标：

- 已实现 Java 运行时、服务端核心下载/安装、进程启停、控制台与实时指标；RCON、文件读写、备份、模组管理留到后续步骤。
- 上述页面先做完整 UI 骨架与空状态，数据来自 mock，接口契约先定好。
- 不做多用户、权限组；只做单管理员。

## 2. 已确认决策

| 项 | 决策 |
|---|---|
| 整体架构 | 方案 A：Wails v3 原生窗口 + 单一 SPA + 内置 HTTP/WS 服务 |
| 桌面标题栏 | 系统原生标题栏（`Frameless: false`） |
| 无头启动 | `msm --web`，不初始化 Wails、不创建窗口 |
| 前端 | Svelte 5 + Vite + TypeScript |
| 字体 | 从 `NotoSansCJKsc/` 按需子集化，Maple Mono 全量 |
| 认证 | 单管理员，无用户名；密码或 TOTP，可关闭 |
| 主题 | 跟随系统，可手动切换浅色/深色 |
| 语言 | 首版中文，文案集中管理以便后续加英文 |

## 3. 总体架构

### 3.1 运行形态

```
┌────────────────┐         HTTP / WS          ┌─────────────────────────────┐
│ Wails 原生窗口  │ ─────────────────────────▶ │ internal/server (net/http)  │
│ 本地 UI         │  http://127.0.0.1:<随机>    │  ├─ SPA（go:embed）          │
└────────────────┘                            │  ├─ /api/v1/*                │
┌────────────────┐         HTTP / WS          │  └─ /api/v1/ws               │
│ 浏览器 Web UI   │ ─────────────────────────▶ │                             │
└────────────────┘  http://<listen>:<port>     └─────────────────────────────┘
```

- `msm`：桌面模式。先启动回环 HTTP 服务（端口随机），再用 Wails 窗口加载 `http://127.0.0.1:<port>/__local?token=...`。若设置里启用了「远程访问」，再额外监听配置的地址与端口，供 Web UI 使用。
- `msm --web`：无头模式。不初始化 Wails，只启动 Web 监听；默认 `127.0.0.1:25580`，可用 `--listen 0.0.0.0` 对外，`--port` 改端口。
- `msm --web --dev-url http://127.0.0.1:5173`：开发用，SPA 从 Vite 加载，API 仍走本地服务。
- `go build -tags server`：不链接 GTK/WebKit 的纯 Go 版本，只支持 `--web` 模式；未带 `--web` 时直接报错退出。用于没有 GUI 依赖的服务器。普通二进制运行 `--web` 也需要系统里存在 WebView2 运行时/GTK 动态库，发布时同时提供 `msm-server` 产物。

本地窗口与 Web UI 共用同一个 `http.Handler`，只是监听地址和认证中间件不同。桌面外壳只负责窗口与系统集成，不向页面注入 Wails bindings，避免 `wails://` 与 `http://` 两套调用路径产生行为差异。

### 3.2 本地免登录

1. 桌面进程启动时生成 32 字节随机 token，只保存在内存。
2. Wails 窗口加载 `/__local?token=<token>`。
3. 服务端校验：token 有效、一次性、且请求来源是回环地址（30 秒内有效）。
4. 设置 HttpOnly + SameSite=Strict 的本地会话 cookie，302 到 `/`，浏览器历史里不保留 token。
5. 本地会话只对回环请求生效；远程请求即使拿到 cookie 也不通过。

### 3.3 端口与监听

- 桌面模式回环监听使用系统分配的随机端口，避免冲突。
- Web 监听默认 `127.0.0.1:25580`；只有显式 `--listen` 或设置中选择对外地址时才绑定非回环。
- 端口被占用时明确报错并提示改端口，不静默换端口。

## 4. 目录结构

```
MSM/
├─ cmd/
│  └─ msm/
│     ├─ main.go          # 参数、配置、启动 HTTP 服务
│     ├─ desktop.go       # //go:build !server，Wails 窗口
│     └─ headless.go      # //go:build server，仅 --web
├─ internal/
│  ├─ api/                # 路由、中间件、请求/响应结构
│  ├─ auth/               # 密码、TOTP、会话、CSRF、限速
│  ├─ config/             # 配置读写、默认值、校验
│  ├─ server/             # HTTP 服务生命周期、监听、优雅退出
│  ├─ web/                # go:embed frontend/dist，SPA fallback
│  ├─ mock/               # UI 阶段的服务器与指标模拟数据
│  └─ version/            # 版本、提交号（ldflags 注入）
├─ frontend/
│  ├─ src/
│  │  ├─ lib/api/         # fetch 封装、类型、错误规范化
│  │  ├─ lib/components/  # 基础组件
│  │  ├─ lib/features/    # 业务组件（服务器列表、指标卡、图表等）
│  │  ├─ lib/stores/      # 应用状态、主题、会话
│  │  ├─ lib/router/      # 轻量 history 路由
│  │  ├─ lib/i18n/        # 文案
│  │  ├─ routes/          # 页面
│  │  └─ styles/          # tokens、reset、字体
│  └─ dist/               # 构建产物（嵌入）
├─ assets/
│  ├─ fonts/              # 生成的 woff2 + OFL 许可证 + 生成脚本
│  └─ icons/              # 如需要，按需拷贝的 SVG
├─ docs/
├─ scripts/
│  └─ fonts.py            # 子集化脚本
└─ build/                 # Taskfile、CI、打包
```

## 5. 前端架构

### 5.1 技术栈

- Svelte 5（runes）+ Vite 8 + TypeScript（strict）。
- 路由：自写约 100 行的 history 路由，服务端提供 SPA fallback；不引入额外路由库。
- 状态：`AppState` 类 + Svelte context；不引入 Redux 类状态库。
- 样式：CSS 变量作为设计令牌；Tailwind 仅用于布局工具类，不承担视觉主题。
- 图表：uPlot 1.6（大图）+ 内联 SVG（卡片迷你趋势线）。
- 图标：`@icon-park/svg`，按需 import，统一 `currentColor`。
- 动画：Svelte transition + CSS，不引入动画库。
- 测试：Go 单测（认证/配置）；Playwright 冒烟（登录、主页、仪表盘）。

### 5.2 路由

| 路径 | 页面 | 侧栏 |
|---|---|---|
| `/` | 主页（服务器列表） | 无 |
| `/servers/:id` | 重定向到仪表盘 | — |
| `/servers/:id/dashboard` | 仪表盘 | 有 |
| `/servers/:id/console` | 控制台 | 有 |
| `/servers/:id/logs` | 日志 | 有 |
| `/servers/:id/players` | 玩家 | 有 |
| `/servers/:id/files` | 文件 | 有 |
| `/servers/:id/worlds` | 世界 | 有 |
| `/servers/:id/backups` | 备份 | 有 |
| `/servers/:id/mods` | 模组 / 插件 | 有 |
| `/settings` | 设置 | 无（独立页） |
| `/login` | 登录（仅 Web） | 无 |

设置页从主页顶栏或侧栏底部进入；进入设置后不显示服务器侧栏，返回时回到来源页。

### 5.3 数据与事件

- 初始加载：`GET /api/v1/meta` 获取外壳类型、认证状态、版本。
- 页面数据：REST；实时数据：WebSocket `/api/v1/ws`，断线指数退避重连。
- 所有 API 调用集中在 `lib/api`，错误统一为 `{code, message}`，页面只处理展示。
- UI 阶段由 Go 端 `internal/mock` 提供数据，避免前端维护两套 mock 逻辑；后续替换为真实管理器。
- 指标环形缓冲只保留页面所需时间范围，切换时间范围时重新请求。

### 5.4 组件分层

- 基础：Button、IconButton、TextField、PasswordField、Select、Toggle、Checkbox、Radio、Card、Badge、StatusDot、Tooltip、Menu、Dialog、Drawer、Toast、Tabs、Table、EmptyState、Skeleton、ProgressBar、Spinner。
- 业务：AppBar、ServerSidebar、ServerListItem、MetricCard、Sparkline、TimeRangePicker、ChartPanel、ServerAddress、PowerControls、ConsoleView、LogViewer、ThemeSwitcher、AuthCard、SetupWizard。
- 页面只做布局与数据编排，不在页面里写重复的交互细节。

## 6. 设计系统（Windows 10 Fluent）

### 6.1 布局

- 间距基数 4px：4 / 8 / 12 / 16 / 20 / 24 / 32 / 40 / 48。
- 圆角：控件与卡片 4px；对话框 4px；头像/状态点用圆形。
- 侧栏：展开 240px，折叠 64px；折叠状态只留图标 + Tooltip。
- 顶部内容栏：56px；内容区内边距 24px；内容最大宽度 1440px。
- 断点：≥1280 三列指标；960–1280 两列；<960 侧栏改抽屉、指标单列；<720 列表行改为堆叠卡片。

### 6.2 颜色

浅色：

| Token | 值 |
|---|---|
| `--bg` | `#F3F3F3` |
| `--surface` | `#FFFFFF` |
| `--surface-2` | `#FAFAFA` |
| `--border` | `#E5E5E5` |
| `--text` | `#1A1A1A` |
| `--text-2` | `#5C5C5C` |
| `--text-3` | `#8A8A8A` |
| `--accent` | `#3C8527` |
| `--accent-hover` | `#34761F` |
| `--accent-subtle` | `#E8F3E4` |
| `--success` | `#107C10` |
| `--warning` | `#F7A600` |
| `--danger` | `#D13438` |
| `--info` | `#0078D4` |

深色：

| Token | 值 |
|---|---|
| `--bg` | `#1B1B1B` |
| `--surface` | `#262626` |
| `--surface-2` | `#2E2E2E` |
| `--border` | `#3A3A3A` |
| `--text` | `#F2F2F2` |
| `--text-2` | `#BDBDBD` |
| `--text-3` | `#8C8C8C` |
| `--accent` | `#6CCB5F` |
| `--accent-hover` | `#7ED970` |
| `--accent-subtle` | `#243321` |

- 强调色默认 Minecraft 绿，设置里可改为 Win10 蓝等预设色。
- 亚克力：`backdrop-filter: blur(30px) saturate(125%)` + 半透明底色；不支持时退化为不透明 `--surface`。
- 状态不只靠颜色区分，必须同时有文字或图标。

### 6.3 字体

实测（GB18030 全字符集 + ASCII，覆盖约 1.1M 个 Unicode 码位）：

| 字体 | 原始 | 子集 woff2 |
|---|---|---|
| Noto Sans CJK SC Regular | 16.4 MB | 10.16 MB |
| Noto Sans CJK SC Medium | 16.5 MB | 10.39 MB |
| Noto Sans CJK SC Bold | 17.0 MB | 10.80 MB |
| Maple Mono Regular | 263 KB | 73 KB（全量） |

- 嵌入 Regular / Medium / Bold 三个字重，合计约 31.4 MB；GB18030 之外的字符回退系统字体。
- 生成脚本 `scripts/fonts.py` 读取 `NotoSansCJKsc/*.otf` 与 `MapleMono-Regular.ttf`，输出到 `assets/fonts/`；生成的 woff2 与 OFL 许可证入库，原始 OTF 不入库。
- `font-display: swap`；预加载 Regular 与 Medium。
- 字体栈：
  - 界面：`"Noto Sans CJK SC", "Maple Mono", system-ui, -apple-system, "Segoe UI", "Microsoft YaHei", sans-serif`
  - 等宽/命令行：`"Maple Mono", "Noto Sans CJK SC", ui-monospace, "Cascadia Mono", Consolas, monospace`
- 字号：
  - 展示数字 32/40（Medium）
  - 页面标题 24/32（Medium）
  - 区块标题 18/26（Medium）
  - 正文 14/22（Regular）
  - 辅助 12/18（Regular）
  - 等宽 13/20
- 只有三个字重，不再引入 Light/Black，避免包体继续增大。

### 6.4 图标

- IconPark 线性图标，尺寸 16 / 20 / 24；24px 下描边 2px。
- 颜色一律 `currentColor`，由父级文本色控制。
- 只 import 实际使用的图标；`src/lib/icons.ts` 汇总。
- 关于页列出 IconPark 的 Apache-2.0 许可证。

### 6.5 动效

| Token | 值 | 用途 |
|---|---|---|
| `--motion-fast` | 120ms | 悬停、按压、淡入 |
| `--motion-normal` | 180ms | 页面切换、抽屉 |
| `--motion-slow` | 240ms | 对话框、侧栏折叠 |

- 进入：`cubic-bezier(0.1, 0.9, 0.2, 1)`；退出：`cubic-bezier(0.7, 0, 1, 0.5)`。
- 页面切换：淡入 + 4px 上移；侧栏：宽度过渡；对话框：淡入 + 0.98 → 1 缩放。
- 不使用弹簧、回弹、视差。
- `prefers-reduced-motion: reduce` 时只保留透明度变化，时长 0。

### 6.6 无障碍

- 焦点环：2px accent，offset 2px，键盘可见、鼠标不显示。
- 状态变化通过 `aria-live="polite"` 播报；图表提供文字摘要。
- 表单 label 与错误关联；对话框焦点锁定与 Esc 关闭。
- 对比度满足 WCAG AA；快捷键 `Ctrl/Cmd + K` 聚焦搜索。
- 触摸目标不小于 32×32。

## 7. 页面规格

### 7.1 主页（无侧栏）

- 顶栏：MSM 标识、搜索框（名称/地址）、「新建服务器」主按钮、设置图标。
- 页面标题：「服务器」+ 数量。
- 列表每行：
  - 状态点 + 服务器名
  - 核心与版本（如 Paper 1.21.4）
  - 地址 `host:port`，等宽字体，复制按钮
  - 玩家 `x / y`
  - CPU、内存迷你条
  - 启动/停止按钮、进入仪表盘
- 整行可点击进入仪表盘；操作按钮阻止冒泡。
- 空状态：图标 + 「还没有服务器」+ 创建按钮。
- 窄屏：行改为卡片，字段两列堆叠。

### 7.2 仪表盘（Cloudflare 式）

- 左侧服务器侧栏：
  - 顶部：服务器名、状态徽章
  - 导航：仪表盘、控制台、日志、玩家、文件、世界、备份、模组/插件；主页与设置在侧栏底部相邻
  - 底部：设置、折叠按钮
- 主区：
  - 标题「仪表盘」+ 状态徽章 + 启动/重启/停止（停止与重启二次确认）
  - 地址条：`host:port` 等宽字体 + 复制；旁边显示核心、版本、运行时长
  - 指标卡：CPU、内存、玩家、TPS、网络、磁盘；大数字 + 单位 + 迷你趋势线；无数据显示「—」
  - 图表区：CPU/内存、玩家/TPS 两张折线图；时间范围 15m / 1h / 6h / 24h / 7d；2 秒自动刷新
  - 控制台预览：最近 20 行，等宽；点击进入控制台
- 离线状态：指标置灰，电源操作变为「启动」，地址仍显示。
- 加载用骨架屏，错误用页面内错误条，不弹全局对话框。

### 7.3 其余服务器页（UI 骨架）

- 控制台：全高终端视图，输入框 + 发送；mock 日志流。
- 日志：按级别/关键字过滤，虚拟滚动。
- 玩家：在线列表（头像占位、名称、延迟、操作菜单）。
- 文件：双栏（目录树 + 列表/编辑器占位）。
- 世界：世界列表与属性占位。
- 备份：备份列表与创建按钮占位。
- 模组/插件：列表与导入按钮占位。
- 所有页面共用页面标题、面包屑风格与空状态组件；明确标注「将在管理功能阶段接入」。

### 7.4 设置（独立页）

单列布局，最大宽度 840px，分组：

1. 通用：语言、关闭行为、程序目录（只读）。
2. 外观：主题（跟随系统/浅色/深色）、强调色、动效（正常/减少）。
3. 远程访问（仅本地回环访问）：启用 Web UI、监听地址、端口、TLS、当前状态，以及访问验证的初始化/重新初始化；远程 Web UI 不显示该设置。切换启用状态或修改监听后立即生效，无保存按钮。
4. Java 管理：读取系统 Java、托管 Java 列表、启用/禁用、删除、下载 Zulu JDK、重新扫描。
5. 关于：版本号、GitHub、自由软件声明；许可单独一节，逐项展示软件名称并弹窗显示协议文本。

TLS 未启用且监听非回环时显示黄色警告；验证方式为「关闭」时显示红色警告并要求二次确认。

### 7.5 登录与初始化

- Web UI 登录：仅非回环访问需要；居中卡片，宽度 400px；密码模式为密码框；TOTP 模式为 6 位数字输入；错误信息不区分「密码错」与「用户不存在」；限速。
- 回环访问视为本地 UI，不要求登录，并拥有本地设置权限。
- 初始化与重新初始化只在本地回环访问中进行：第一次在本地设置中启用 Web UI 时弹出初始化弹窗；重新初始化也只在本地设置中提供。
- 无头 `--web` 首次运行由命令行交互提示完成初始化。
- 选择：关闭验证 / 密码 / TOTP；密码二次确认；TOTP 二维码 + 密钥 + 验证码；关闭验证需要风险确认。

### 7.6 创建服务器（UI 骨架）

- 居中 Dialog，三步（步骤不显示序号）：
  1. 选择核心：Vanilla、Snapshot、Paper、Purpur、Fabric、Forge、NeoForge、Quilt、Spigot。
  2. 选择 Minecraft 版本、对应核心版本（构建号 / Loader / Forge 等）、内存与端口；显示自动匹配的 Java，缺失时提示下载/启用。
  3. 确认名称、Java 与目录。
- UI 阶段点击「创建」只走 mock 并插入列表；下载逻辑在后续步骤接入。
- 表单校验与错误展示在 UI 阶段完成。

### 7.7 Java 运行时

- 便携目录：配置为可执行文件同目录的 `MSM.conf`，Java 根目录为同目录的 `java/`。
- 托管布局：`java/J8`、`J16`、`J17`、`J21`、`J25`，解压后直接是 `bin/java`。
- 下载：Azul Metadata API 选择标准 Zulu JDK（排除 FX/CRaC/musl），校验 SHA-256，流式进度，解压后原子安装。
- 系统 Java：扫描 `JAVA_HOME`、`PATH` 与常见目录，读取 `java.version`/`java.vendor`/`os.arch`；去重。
- 禁用：保留列表但自动选择跳过；系统 Java 可禁用不可删除；托管 Java 可删除，运行中的服务器使用的 Java 禁止删除。
- 优先级：启用的托管 Java > 启用的系统 Java。
- 版本映射：≤1.16.5→8，1.17/1.17.1→16，1.18–1.20.4→17，1.20.5–1.21.11→21，≥26.1→25；快照经 Mojang version manifest 的 `javaVersion.majorVersion` 解析。

## 8. API 草案

统一前缀 `/api/v1`，JSON；错误格式 `{ "error": { "code": "...", "message": "..." } }`。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/meta` | 外壳类型、版本、认证状态、初始化状态 |
| GET | `/servers` | 服务器列表 |
| GET | `/servers/{id}` | 服务器详情 |
| POST | `/servers` | 创建（UI 阶段 mock） |
| POST | `/servers/{id}/power` | `{action: start\|stop\|restart}` |
| GET | `/servers/{id}/metrics?range=1h` | 指标序列 |
| GET | `/servers/{id}/console?limit=50` | 控制台历史 |
| WS | `/api/v1/ws` | 状态、指标、控制台、通知 || GET | `/auth/state` | 是否已初始化、模式、当前会话 |
| POST | `/auth/setup` | 初始化，仅本地窗口会话 |
| POST | `/auth/login` | `{password}` 或 `{code}` |
| POST | `/auth/logout` | 退出 |
| POST | `/auth/password` | 修改密码（已认证） |
| POST | `/auth/totp/setup` | 生成密钥与 otpauth URL |
| POST | `/auth/totp/enable` | 验证码确认 |
| POST | `/auth/mode` | 切换验证方式 |
| POST | `/web/reinitialize` | 重新初始化，仅本地窗口会话 |
| DELETE | `/auth/sessions` | 退出所有会话 |

WS 消息：

```json
{ "type": "metrics", "serverId": "...", "data": { "cpu": 12.4, "memory": 1024, "players": 3, "tps": 20.0 } }
{ "type": "status", "serverId": "...", "status": "running" }
{ "type": "console", "serverId": "...", "line": "[12:00:00] ..." }
```

## 9. 认证与安全

- 密码：Argon2id（time=3, memory=64MB, threads=2, keyLen=32），随机盐；最小 8 位。
- TOTP：RFC 6238，SHA1、6 位、30 秒、±1 窗口、防重放；密钥 20 字节。
- 会话：随机 32 字节 ID，内存存储，12 小时绝对过期；cookie `msm_session`，HttpOnly、SameSite=Strict，TLS 时加 Secure。
- CSRF：`msm_csrf` 非 HttpOnly cookie + 请求头 `X-MSM-CSRF` 双提交；同时校验 `Origin` / `Sec-Fetch-Site`。
- 登录限速：每 IP 每分钟 5 次，连续失败指数退避；不泄露具体失败原因。
- 反向代理场景只在配置了受信代理时读取 `X-Forwarded-For`。
- 安全头：CSP、`X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer`、`frame-ancestors 'none'`；TLS 时加 HSTS。
- 本地 token 只对回环、一次性、30 秒有效。
- 静态资源全部本地，不引用 CDN。
- `--web` 默认只监听回环；对外监听且验证为关闭时，终端与页面都显示醒目警告。
- 不建议在公网明文 HTTP 上使用密码/TOTP；文档说明用反向代理或 TLS。

## 10. 构建、开发与发布

### 10.1 命令

```bash
# 前端
cd frontend && pnpm install && pnpm build

# 桌面版
go build -o msm ./cmd/msm
./msm

# 无头 Web UI
./msm --web
./msm --web --listen 0.0.0.0 --port 25580

# 纯 Go 无头版（不链接 GTK/WebKit）
go build -tags server -o msm-server ./cmd/msm
./msm-server --web
```

开发：`./msm --web --dev-url http://127.0.0.1:5173`，Vite 代理 `/api`（含 WebSocket）到 `127.0.0.1:25580`。

### 10.2 字体

```bash
python3 scripts/fonts.py \
  --noto NotoSansCJKsc \
  --maple MapleMono-Regular.ttf \
  --out assets/fonts
```

生成 Regular/Medium/Bold 三份 woff2 与许可证副本；输出文件入库，原始 OTF 不入库。

### 10.3 CI

- Linux：前端构建、Go 测试、`-tags server` 构建、桌面构建（GTK4/WebKitGTK 6.0）。
- Windows：桌面构建（WebView2）、`-tags server` 构建。
- 发布产物：`msm-windows-amd64.exe`、`msm-linux-amd64`、`msm-server-linux-amd64`。
- 版本号与提交号通过 ldflags 注入。

## 11. 实施阶段（UI）

| 阶段 | 内容 | 完成标准 |
|---|---|---|
| P0 骨架 | go module、cmd、配置、HTTP 服务、embed、Svelte 工程、字体管线 | `msm --web` 返回占位页；`msm` 打开原生窗口 |
| P1 设计系统 | tokens、字体、图标、基础组件、主题切换、组件画廊 | 画廊页覆盖全部基础组件，浅/深色正常 |
| P2 外壳与主页 | 路由、顶栏、侧栏、服务器列表、mock API | 主页列表与空状态完成，可进入仪表盘 |
| P3 仪表盘 | 指标卡、图表、地址条、电源操作、控制台预览、WS 模拟 | 数据实时刷新，离线/加载/错误状态完整 |
| P4 设置与认证 | 设置页、初始化、登录、密码、TOTP、会话、CSRF、限速 | 三种验证模式均可用；本地无登录、只负责初始化与重新初始化；Web UI 只登录 |
| P5 其余页面 | 控制台、日志、玩家、文件、世界、备份、核心、模组骨架 | 所有导航可达，空状态统一，无死链 |
| P6 打磨 | 响应式、无障碍、动效、E2E、截图 | 验收清单全部通过 |

每阶段单独提交到 `dev`，提交信息只写改动；全部验收后再合并 `main`。

## 12. 验收标准

- `msm` 打开原生窗口，内容与浏览器访问完全一致；`msm --web` 不出现任何窗口。
- 同一时间，本地窗口与 Web UI 可同时操作，数据一致。
- 主页无侧栏、列表展示；仪表盘有侧栏、Cloudflare 式监控布局，IP 与端口始终可见。
- 浅色/深色、窄屏（390px）与桌面（1280px）无横向滚动、无遮挡。
- 字体与图标均来自本地嵌入，断网可用；生僻字回退系统字体。
- 动效克制且可被 `prefers-reduced-motion` 关闭。
- Web 认证：关闭 / 密码 / TOTP 三种模式均通过；初始化与重新初始化仅本地窗口；Web UI 不出现验证设置。
- 键盘可完成登录、导航、启停操作；对比度与焦点可见。
- Playwright 冒烟通过；Go 单测覆盖认证与配置。

## 13. 风险与对策

| 风险 | 对策 |
|---|---|
| Wails v3 仍在快速迭代 | 锁定 v3.0.x 小版本，升级前跑完整回归 |
| 普通二进制 `--web` 仍依赖 WebView2/GTK/WebKit 动态库 | 提供 `-tags server` 的纯 Go `msm-server`；文档写清 |
| Windows 10 未安装 WebView2 | 启动时检测并给出安装指引；Win10/11 通常已随 Edge 安装 |
| GB18030 之外字符缺字 | 回退系统字体 |
| 指标（TPS/MSPT）依赖后续管理功能 | UI 阶段显示「—」并预留数据结构 |
| WebKitGTK 与 Chromium 渲染差异 | 关键页面双引擎截图对比；亚克力降级 |
| 原生标题栏深浅色与应用主题不一致 | 接受系统行为；必要时后续加窗口主题设置 |
| TOTP 丢失 | `msm auth reset` 本机重置；文档说明 |
| 端口冲突 | 启动时检测并明确报错；支持 `--port` |

## 14. 待确认（默认值，如无异议按此执行）

1. 强调色默认 Minecraft 绿 `#3C8527`，设置中提供 Win10 蓝等预设。
2. Web 默认端口 `25580`；`--web` 默认只监听 `127.0.0.1`，对外需 `--listen 0.0.0.0`。
3. Web 初始化与重新初始化只允许在本地窗口完成；`--web` 首次运行由命令行交互完成。
4. 首版仅中文界面。
5. 嵌入 Noto Regular/Medium/Bold 三个 GB18030 子集字重（约 31.4 MB）。
6. 托盘、开机自启、单实例放到管理功能阶段。


### 7.8 服务器管理（已接入）

- 服务器数据持久化到程序目录的 `servers/servers.json`，实例目录为 `servers/<id>/`。
- 新建服务器下载/安装核心，写入 EULA 与 `server.properties`，进程就绪后由用户启动。
- 支持核心：
  - Vanilla / Snapshot：Mojang version manifest + server jar。
  - Paper：Fill v3 API。
  - Purpur：Purpur API。
  - Fabric：Fabric Meta server launcher。
  - Quilt：Quilt Installer。
  - Forge / NeoForge：官方 installer 的 `--installServer`。
  - Spigot：官方 BuildTools 编译。
- 启动参数按 Java 版本与内存配置生成；Forge/NeoForge 使用 `run.sh` / `run.bat` 与 `user_jvm_args.txt`。
- 控制台通过进程 stdin/stdout 双向工作；日志按行推送到 WebSocket。
- 指标读取 Linux `/proc` 的 CPU/内存，玩家数从日志解析；TPS 暂以 20 展示。
- 退出 MSM 时向运行中的服务器发送 stop，超时后终止。


### 7.9 设置、世界与版本源

- 服务器设置页：以表单修改常用 `server.properties` 项与内存上限。
- 世界页：从 `level.dat` 读取种子和游戏规则；停止服务器时可切换常用规则。
- 创建服务器：Minecraft 版本、核心/加载器版本均由 API 获取，默认不选择；Java 版本匹配后显示。
- 下载源：官方源 / BMCLAPI。BMCLAPI 覆盖 Minecraft、Fabric、Forge、NeoForge；Paper、Purpur、Spigot、Quilt 使用官方源。
- 控制台：修复空日志/重复时间戳导致的渲染异常，空状态显示“暂无日志”。
