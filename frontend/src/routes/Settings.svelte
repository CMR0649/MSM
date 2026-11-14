<script lang="ts">
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Brand from '$lib/features/Brand.svelte'
  import Button from '$lib/components/Button.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Toggle from '$lib/components/Toggle.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import SetupDialog from '$lib/features/SetupDialog.svelte'
  import JavaManager from '$lib/features/JavaManager.svelte'
  import { app } from '$lib/stores/app.svelte'
  import { theme, accents } from '$lib/stores/theme.svelte'
  import type { ThemeMode } from '$lib/stores/theme.svelte'
  import { api } from '$lib/api/client'
  import { navigate } from '$lib/router/router.svelte'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import gplText from '$lib/licenses/gpl-3.0.txt?raw'
  import notoText from '$lib/licenses/noto-sans-cjk-sc.txt?raw'
  import mapleText from '$lib/licenses/maple-mono.txt?raw'
  import iconparkText from '$lib/licenses/iconpark.txt?raw'

  const themeOptions: { id: ThemeMode; label: string }[] = [
    { id: 'system', label: '跟随系统' },
    { id: 'light', label: '浅色' },
    { id: 'dark', label: '深色' },
  ]
  const modeLabel: Record<string, string> = {
    none: '关闭验证',
    password: '密码',
    totp: '2FA · TOTP',
    '': '未初始化',
  }
  const licenses = [
    { name: 'MSM', text: gplText },
    { name: 'Noto Sans CJK SC', text: notoText },
    { name: 'Maple Mono', text: mapleText },
    { name: 'IconPark', text: iconparkText },
  ]

  let downloadSource = $state<'official' | 'bmcl'>(app.meta?.downloadSource ?? 'official')
  let updatingSource = $state(false)
  let proxyEnabled = $state(app.meta?.proxy?.enabled ?? false)
  let proxyType = $state<'http' | 'socks5'>((app.meta?.proxy?.type as 'http' | 'socks5') ?? 'http')
  let proxyHost = $state(app.meta?.proxy?.host ?? '')
  let proxyPort = $state(String(app.meta?.proxy?.port || 80))
  let savingProxy = $state(false)
  let proxyError = $state('')
  let webEnabled = $state(app.meta?.web.enabled ?? false)
  let listen = $state(app.meta?.web.listen ?? '127.0.0.1')
  let port = $state(String(app.meta?.web.port ?? 25580))
  let applyingWeb = $state(false)
  let pendingEnable = $state(false)
  let webError = $state('')

  let setupOpen = $state(false)
  let reinitOpen = $state(false)
  let licenseOpen = $state(false)
  let licenseTitle = $state('')
  let licenseText = $state('')

  const auth = $derived(app.meta?.auth)
  const shell = $derived(app.meta?.shell ?? 'web')
  const currentMode = $derived(auth?.mode ?? '')
  const localUI = $derived(auth?.local === true && isLoopbackBrowser())
  const nonLoopback = $derived(
    listen !== '127.0.0.1' && listen !== 'localhost' && listen !== '::1',
  )

  function isLoopbackBrowser() {
    const host = window.location.hostname
    return host === '127.0.0.1' || host === 'localhost' || host === '::1' || host === '[::1]'
  }

  async function setDownloadSource(source: 'official' | 'bmcl') {
    if (source === downloadSource || updatingSource) return
    updatingSource = true
    try {
      await api.updateDownloadSource(source)
      downloadSource = source
      if (app.meta) app.meta.downloadSource = source
      toast.success('下载源已更新')
    } catch (error) {
      toast.error(errorMessage(error))
    } finally {
      updatingSource = false
    }
  }

  async function saveProxy() {
    proxyError = ''
    const port = Number(proxyPort)
    if (!Number.isInteger(port) || port < 1 || port > 65535) {
      proxyError = '端口需要在 1–65535 之间'
      return
    }
    if (proxyEnabled && !proxyHost.trim()) {
      proxyError = '代理服务器不能为空'
      return
    }
    savingProxy = true
    try {
      const res = await api.updateProxy({
        enabled: proxyEnabled,
        type: proxyType,
        host: proxyHost.trim(),
        port,
      })
      if (app.meta) app.meta.proxy = res.proxy
      toast.success('代理设置已保存，重启后生效')
    } catch (error) {
      proxyError = errorMessage(error)
    } finally {
      savingProxy = false
    }
  }

  function onWebToggle(value: boolean) {
    if (!localUI) {
      webEnabled = app.meta?.web.enabled ?? false
      return
    }
    if (value && currentMode === '') {
      webEnabled = false
      pendingEnable = true
      setupOpen = true
      return
    }
    pendingEnable = false
    webEnabled = value
    void applyWeb(value, true)
  }

  async function applyWeb(enabled = webEnabled, notify = false) {
    if (!localUI || applyingWeb) return
    webError = ''
    const previous = app.meta?.web.enabled ?? false
    const parsedPort = Number(port)
    const portValid = Number.isInteger(parsedPort) && parsedPort >= 1 && parsedPort <= 65535
    const listenValue = listen.trim()
    if (enabled && (!portValid || !listenValue)) {
      webError = !portValid ? '端口需要在 1–65535 之间' : '请填写监听地址'
      webEnabled = previous
      return
    }
    const portNumber = portValid ? parsedPort : (app.meta?.web.port ?? 25580)
    const listenToUse = listenValue || (app.meta?.web.listen ?? '127.0.0.1')
    applyingWeb = true
    try {
      await api.updateWeb({ enabled, listen: listenToUse, port: portNumber })
      if (app.meta) {
        app.meta.web = { enabled, listen: listenToUse, port: portNumber }
      }
      if (notify) toast.success(enabled ? 'Web UI 已启用' : 'Web UI 已关闭')
    } catch (error) {
      webError = errorMessage(error)
      webEnabled = previous
    } finally {
      applyingWeb = false
    }
  }

  function applyWebFields() {
    if (!localUI) return
    void applyWeb(webEnabled, false)
  }

  function beginSetup() {
    if (currentMode === '') {
      setupOpen = true
      return
    }
    reinitOpen = true
  }

  async function doReinit() {
    try {
      await api.reinitialize()
      await app.refreshMeta()
      reinitOpen = false
      setupOpen = true
    } catch (error) {
      toast.error(errorMessage(error))
    }
  }

  async function onSetupComplete() {
    await app.refreshMeta()
    toast.success('初始化完成')
    if (pendingEnable) {
      pendingEnable = false
      webEnabled = true
      await applyWeb(true, true)
    }
  }

  function showLicense(name: string) {
    const found = licenses.find((item) => item.name === name)
    if (!found) return
    licenseTitle = found.name
    licenseText = found.text
    licenseOpen = true
  }

  async function openGitHub() {
    const url = 'https://github.com/CMR0649/MSM'
    if (app.meta?.shell === 'desktop') {
      try {
        await api.openExternal(url)
      } catch (error) {
        toast.error(errorMessage(error))
      }
    } else {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  }
</script>

<div class="settings-page">
  <header class="top">
    <div class="left">
      <IconButton name="arrowLeft" label="返回主页" onclick={() => navigate('/')} />
      <Brand />
    </div>
    <IconButton
      name={theme.resolved === 'dark' ? 'sun' : 'moon'}
      label={theme.resolved === 'dark' ? '切换到浅色' : '切换到深色'}
      onclick={() => theme.setMode(theme.resolved === 'dark' ? 'light' : 'dark')}
    />
  </header>

  <main>
    <h1>设置</h1>

    <section class="card section">
      <div class="section-head"><h2>外观</h2></div>
      <div class="row">
        <span class="row-label">主题</span>
        <div class="segmented">
          {#each themeOptions as option (option.id)}
            <button class:active={theme.mode === option.id} onclick={() => theme.setMode(option.id)}>
              {option.label}
            </button>
          {/each}
        </div>
      </div>
      <div class="row">
        <span class="row-label">强调色</span>
        <div class="swatches">
          {#each accents as accent (accent.id)}
            <button
              class="swatch"
              class:active={theme.accent === accent.id}
              style:background={accent.color}
              aria-label={accent.label}
              title={accent.label}
              onclick={() => theme.setAccent(accent.id)}
            >
              {#if theme.accent === accent.id}<Icon name="check" size={14} />{/if}
            </button>
          {/each}
        </div>
      </div>
    </section>

    <section class="card section">
      <div class="section-head"><h2>下载源</h2></div>
      <div class="row">
        <span class="row-label">Minecraft / 核心</span>
        <div class="segmented">
          <button
            class:active={downloadSource === 'official'}
            disabled={updatingSource}
            onclick={() => setDownloadSource('official')}
          >
            官方源
          </button>
          <button
            class:active={downloadSource === 'bmcl'}
            disabled={updatingSource}
            onclick={() => setDownloadSource('bmcl')}
          >
            BMCLAPI
          </button>
        </div>
      </div>
      {#if downloadSource === 'bmcl'}
        <div class="source-note">
          Minecraft、Fabric、Forge、NeoForge 使用 BMCLAPI 镜像；Paper、Purpur、Spigot 与 Quilt 仍使用官方源。
          <a href="https://bmclapidoc.bangbang93.com/" target="_blank" rel="noreferrer">BMCLAPI 文档</a>
        </div>
      {/if}
    </section>

    <section class="card section">
      <div class="section-head">
        <h2>代理</h2>
        <span class="head-note">以下设置重启后生效</span>
      </div>
      <Toggle
        label="为下载任务启用代理"
        bind:checked={proxyEnabled}
        onchange={saveProxy}
      />
      <div class="row">
        <span class="row-label">代理类型</span>
        <div class="segmented">
          <button class:active={proxyType === 'http'} onclick={() => { proxyType = 'http'; saveProxy() }}>HTTP</button>
          <button class:active={proxyType === 'socks5'} onclick={() => { proxyType = 'socks5'; saveProxy() }}>SOCKS5</button>
        </div>
      </div>
      <div class="form-row">
        <TextField label="服务器" bind:value={proxyHost} onchange={saveProxy} />
        <TextField label="端口" bind:value={proxyPort} inputmode="numeric" onchange={saveProxy} />
      </div>
      {#if proxyError}<div class="error">{proxyError}</div>{/if}
    </section>

    {#if localUI}
    <section class="card section">
      <div class="section-head"><h2>远程访问</h2></div>
      <Toggle label="启用 Web UI" bind:checked={webEnabled} disabled={applyingWeb} onchange={onWebToggle} />
      <div class="form-row">
        <TextField label="监听地址" bind:value={listen} disabled={applyingWeb} onchange={applyWebFields} />
        <TextField label="端口" bind:value={port} inputmode="numeric" disabled={applyingWeb} onchange={applyWebFields} />
      </div>
      {#if localUI && (webEnabled || currentMode !== '')}
        <div class="row auth-row">
          <span class="row-label">访问验证</span>
          <span class="mode-value">{modeLabel[currentMode] ?? currentMode}</span>
          <Button variant="secondary" size="sm" onclick={beginSetup}>
            {currentMode === '' ? '初始化' : '重新初始化'}
          </Button>
        </div>
      {/if}
      {#if nonLoopback && currentMode !== 'password' && currentMode !== 'totp'}
        <div class="warning">
          <Icon name="warning" size={16} />
          当前监听非回环地址且未启用验证，局域网内任何人都能控制服务器。
        </div>
      {/if}
      {#if webError}<div class="error">{webError}</div>{/if}
    </section>
    {/if}

    <JavaManager />

    <section class="card section">
      <div class="section-head"><h2>关于</h2></div>
      <div class="about-list">
        {#if app.meta?.version && app.meta.version !== 'dev'}
          <div class="about-row">
            <span>版本</span><span class="mono">{app.meta.version}</span>
          </div>
        {/if}
        <button class="about-row link" onclick={openGitHub}>GitHub</button>
        <button class="about-row link" onclick={() => showLicense('MSM')}>本软件是自由软件，不作任何担保。</button>
      </div>
    </section>

    <section class="card section">
      <div class="section-head"><h2>许可</h2></div>
      <div class="license-list">
        {#each licenses as item (item.name)}
          <button class="license-row" onclick={() => showLicense(item.name)}>{item.name}</button>
        {/each}
      </div>
    </section>
  </main>
</div>

<Dialog
  bind:open={reinitOpen}
  title="重新初始化"
>
  <p class="dialog-text">现有密码或 2FA 将失效，Web UI 会话会退出。</p>
  {#snippet footer()}
    <Button variant="subtle" onclick={() => (reinitOpen = false)}>取消</Button>
    <Button variant="danger" onclick={doReinit}>重新初始化</Button>
  {/snippet}
</Dialog>

<Dialog bind:open={licenseOpen} title={licenseTitle} width={720}>
  <pre class="license-text">{licenseText}</pre>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (licenseOpen = false)}>关闭</Button>
  {/snippet}
</Dialog>

<SetupDialog bind:open={setupOpen} oncomplete={onSetupComplete} />

<style>
  .settings-page {
    height: 100%;
    overflow: auto;
    background: var(--bg);
  }
  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 24px;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
  }
  .left {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  main {
    max-width: 840px;
    margin: 0 auto;
    padding: 28px 24px 64px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  h1 {
    margin: 0 0 6px;
    font-size: 24px;
    font-weight: 500;
  }
  .section {
    padding: 18px 20px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .section-head h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 500;
  }
  .head-note {
    color: var(--text-3);
    font-size: 11.5px;
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }
  .row-label {
    font-size: 13px;
    color: var(--text-2);
  }
  .mode-value {
    font-size: 13px;
    color: var(--text);
  }
  .auth-row {
    justify-content: flex-start;
    padding-top: 2px;
  }
  .auth-row :global(.btn) {
    margin-left: auto;
  }
  .segmented {
    display: inline-flex;
    padding: 2px;
    background: var(--surface-3);
    border-radius: var(--radius);
  }
  .segmented button {
    height: 28px;
    padding: 0 12px;
    font-size: 12.5px;
    color: var(--text-2);
    border-radius: 3px;
  }
  .segmented button.active {
    background: var(--surface);
    color: var(--text);
    box-shadow: var(--shadow-1);
  }
  .swatches {
    display: flex;
    gap: 8px;
  }
  .swatch {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    color: #fff;
    border-radius: 50%;
    border: 2px solid transparent;
    outline-offset: 2px;
  }
  .swatch.active {
    border-color: var(--surface);
    box-shadow: 0 0 0 2px var(--border-strong);
  }
  .form-row {
    display: grid;
    grid-template-columns: 1fr 130px;
    gap: 12px;
  }
  .source-note {
    font-size: 12px;
    line-height: 1.6;
    color: var(--text-3);
  }
  .source-note a {
    color: var(--accent);
  }
  .warning {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 9px 11px;
    font-size: 12px;
    color: color-mix(in srgb, var(--warning) 72%, var(--text));
    background: color-mix(in srgb, var(--warning) 10%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--warning) 35%, var(--border));
    border-radius: var(--radius);
  }
  .error {
    font-size: 12.5px;
    color: var(--danger);
    padding: 8px 10px;
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
  }
  .about-list,
  .license-list {
    display: flex;
    flex-direction: column;
  }
  .about-row,
  .license-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    padding: 10px 0;
    font-size: 13px;
    text-align: left;
    border-bottom: 1px solid var(--border);
  }
  .about-row:last-child,
  .license-row:last-child {
    border-bottom: none;
  }
  .about-row span:first-child {
    color: var(--text-2);
  }
  .about-row.link,
  .license-row {
    color: var(--accent);
  }
  .about-row.link:hover,
  .license-row:hover {
    text-decoration: underline;
  }
  .license-row {
    justify-content: flex-start;
    color: var(--text);
  }
  .license-text {
    max-height: 56vh;
    margin: 0;
    overflow: auto;
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.6;
    white-space: pre;
    word-break: normal;
    tab-size: 4;
    color: var(--text-2);
  }
  .dialog-text {
    margin: 0;
    font-size: 13px;
    line-height: 1.7;
    color: var(--text-2);
  }
  @media (max-width: 760px) {
    main {
      padding: 18px 14px 48px;
    }
    .form-row {
      grid-template-columns: 1fr;
    }
  }
</style>
