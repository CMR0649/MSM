# 第三方组件与许可

MSM 以 GPL-3.0 发布。下列组件随源码或二进制分发，各自保留原许可证。

## 字体

| 组件 | 许可证 | 位置 |
|---|---|---|
| Noto Sans CJK SC | SIL Open Font License 1.1 | `frontend/public/fonts/LICENSE-NotoSansCJK.txt` |
| Maple Mono | SIL Open Font License 1.1 | `frontend/public/fonts/LICENSE-MapleMono.txt` |

嵌入的是按 GB2312 一级字 + ASCII + 常用标点生成的 woff2 子集，未修改字形。OFL 允许随软件一起分发，但不得单独售卖字体。

## 图标

| 组件 | 许可证 | 位置 |
|---|---|---|
| IconPark（`@icon-park/svg`） | Apache License 2.0 | `assets/licenses/ICONPARK-APACHE-2.0.txt` |

图标通过 `@icon-park/svg` 按需引入，未修改图标本身。

## Go 依赖

主要依赖及其许可证：

- Wails v3 — MIT
- `github.com/coder/websocket` — ISC
- `github.com/pquerna/otp` — MIT
- `golang.org/x/crypto` — BSD-3-Clause
- `golang.org/x/time` — BSD-3-Clause
- `golang.org/x/term` — BSD-3-Clause

完整依赖列表见 `go.mod` / `go.sum`。

## 前端依赖

- Svelte — MIT
- Vite — MIT
- Tailwind CSS — MIT
- uPlot — MIT
- qrcode — MIT

完整依赖列表见 `frontend/package.json` / `frontend/package-lock.json`。
