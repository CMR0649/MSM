<script lang="ts">
  import QRCode from 'qrcode'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Brand from '$lib/features/Brand.svelte'
  import Button from '$lib/components/Button.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Toggle from '$lib/components/Toggle.svelte'
  import Dialog from '$lib/components/Dialog.svelte'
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

  let webEnabled = $state(app.meta?.web.enabled ?? false)
  let listen = $state(app.meta?.web.listen ?? '127.0.0.1')
  let port = $state(String(app.meta?.web.port ?? 25580))
  let savingWeb = $state(false)
  let webError = $state('')

  let authOpen = $state(false)
  let targetMode = $state<'password' | 'totp' | 'none'>('password')
  let currentPassword = $state('')
  let currentCode = $state('')
  let newPassword = $state('')
  let confirmPassword = $state('')
  let totpCode = $state('')
  let totpSecret = $state('')
  let totpQR = $state('')
  let authError = $state('')
  let authBusy = $state(false)

  const licenses = [
    { name: 'MSM', text: gplText },
    { name: 'Noto Sans CJK SC', text: notoText },
    { name: 'Maple Mono', text: mapleText },
    { name: 'IconPark', text: iconparkText },
  ]
  let licenseOpen = $state(false)
  let licenseTitle = $state('')
  let licenseText = $state('')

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

  const auth = $derived(app.meta?.auth)
  const shell = $derived(app.meta?.shell ?? 'web')
  const currentMode = $derived(auth?.mode ?? '')
  const nonLoopback = $derived(
    listen !== '127.0.0.1' && listen !== 'localhost' && listen !== '::1',
  )

  async function saveWeb() {
    webError = ''
    const portNumber = Number(port)
    if (!Number.isInteger(portNumber) || portNumber < 1 || portNumber > 65535) {
      webError = '端口需要在 1–65535 之间'
      return
    }
    if (!listen.trim()) {
      webError = '请填写监听地址'
      return
    }
    savingWeb = true
    try {
      await api.updateWeb({ enabled: webEnabled, listen: listen.trim(), port: portNumber })
      if (app.meta) {
        app.meta.web = { enabled: webEnabled, listen: listen.trim(), port: portNumber }
      }
      toast.success('已保存，重启 MSM 后生效')
    } catch (error) {
      webError = errorMessage(error)
    } finally {
      savingWeb = false
    }
  }

  function openAuth(mode: 'password' | 'totp' | 'none') {
    targetMode = mode
    currentPassword = ''
    currentCode = ''
    newPassword = ''
    confirmPassword = ''
    totpCode = ''
    totpSecret = ''
    totpQR = ''
    authError = ''
    authOpen = true
    if (mode === 'totp') void beginTOTP()
  }

  async function beginTOTP() {
    try {
      const res = await api.beginTOTP()
      totpSecret = res.secret
      totpQR = await QRCode.toDataURL(res.url, { width: 160, margin: 1 })
    } catch (error) {
      authError = errorMessage(error)
    }
  }

  async function saveAuth() {
    authError = ''
    if (targetMode === 'password') {
      if (newPassword.length < 8) {
        authError = '密码至少需要 8 个字符'
        return
      }
      if (newPassword !== confirmPassword) {
        authError = '两次输入的密码不一致'
        return
      }
    }
    if (targetMode === 'totp' && totpCode.trim().length !== 6) {
      authError = '请输入 6 位验证码'
      return
    }
    authBusy = true
    try {
      await api.configure({
        mode: targetMode,
        currentPassword: currentMode === 'password' ? currentPassword : undefined,
        currentCode: currentMode === 'totp' ? currentCode : undefined,
        password: targetMode === 'password' ? newPassword : undefined,
        totpCode: targetMode === 'totp' ? totpCode.trim() : undefined,
      })
      await app.refreshMeta()
      authOpen = false
      toast.success(
        targetMode === 'none' ? '已关闭验证' : targetMode === 'password' ? '密码已设置' : '2FA 已启用',
      )
    } catch (error) {
      authError = errorMessage(error)
    } finally {
      authBusy = false
    }
  }

  const modeLabel: Record<string, string> = {
    none: '关闭验证',
    password: '密码',
    totp: '2FA · TOTP',
    '': '未初始化',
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
      <div class="section-head">
        <h2>外观</h2>
      </div>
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
      <div class="section-head">
        <h2>远程访问</h2>
      </div>
      <Toggle label="启用 Web UI" bind:checked={webEnabled} />
      <div class="form-row">
        <TextField label="监听地址" bind:value={listen} />
        <TextField label="端口" bind:value={port} inputmode="numeric" />
      </div>
      {#if nonLoopback && currentMode !== 'password' && currentMode !== 'totp'}
        <div class="warning">
          <Icon name="warning" size={16} />
          当前监听非回环地址且未启用验证，局域网内任何人都能控制服务器。
        </div>
      {/if}
      {#if webError}<div class="error">{webError}</div>{/if}
      <div class="actions">
        <Button variant="primary" loading={savingWeb} onclick={saveWeb}>保存</Button>
      </div>
    </section>

    {#if shell === 'web'}
      <section class="card section">
        <div class="section-head">
          <h2>访问验证</h2>
        </div>
        <div class="row">
          <span class="row-label">当前方式</span>
          <span class="badge">{modeLabel[currentMode] ?? currentMode}</span>
        </div>
        <div class="auth-actions">
          {#if currentMode === 'password'}
            <Button variant="secondary" onclick={() => openAuth('password')}>
              <Icon name="key" size={15} />修改密码
            </Button>
          {:else if currentMode === 'totp'}
            <Button variant="secondary" onclick={() => openAuth('totp')}>
              <Icon name="shield" size={15} />重新绑定 2FA
            </Button>
          {:else}
            <Button variant="secondary" onclick={() => openAuth('password')}>
              <Icon name="key" size={15} />启用密码
            </Button>
            <Button variant="secondary" onclick={() => openAuth('totp')}>
              <Icon name="shield" size={15} />启用 2FA
            </Button>
          {/if}
          {#if currentMode !== 'none'}
            <Button variant="subtle" onclick={() => openAuth('none')}>关闭验证</Button>
          {/if}
          <Button
            variant="subtle"
            onclick={async () => {
              try {
                await api.clearSessions()
                await app.refreshMeta()
                toast.success('已退出其他会话')
              } catch (error) {
                toast.error(errorMessage(error))
              }
            }}
          >
            退出所有会话
          </Button>
        </div>
      </section>
    {/if}

    <section class="card section">
      <div class="section-head">
        <h2>关于</h2>
      </div>
      <div class="about-list">
        <div class="about-row">
          <span>版本</span><span class="mono">{app.meta?.version ?? ''}</span>
        </div>
        <button class="about-row link" onclick={openGitHub}>GitHub</button>
        <button class="about-row link" onclick={() => showLicense('MSM')}>本软件是自由软件，不作任何担保。</button>
      </div>
    </section>

    <section class="card section">
      <div class="section-head">
        <h2>许可</h2>
      </div>
      <div class="license-list">
        {#each licenses as item (item.name)}
          <button class="license-row" onclick={() => showLicense(item.name)}>{item.name}</button>
        {/each}
      </div>
    </section>
  </main>
</div>

<Dialog
  bind:open={authOpen}
  title={targetMode === 'none'
    ? '关闭访问验证？'
    : targetMode === 'password'
      ? currentMode === 'password'
        ? '修改密码'
        : '启用密码'
      : currentMode === 'totp'
        ? '重新绑定 2FA'
        : '启用 2FA'}
  description={targetMode === 'none' ? '关闭后，任何能访问 Web UI 的人都可以控制服务器。' : undefined}
>
  <div class="dialog-form">
    {#if currentMode === 'password'}
      <TextField label="当前密码" type="password" bind:value={currentPassword} autocomplete="current-password" />
    {:else if currentMode === 'totp'}
      <TextField label="当前验证码" bind:value={currentCode} inputmode="numeric" maxlength={6} autocomplete="one-time-code" />
    {/if}

    {#if targetMode === 'password'}
      <TextField label="新密码" type="password" bind:value={newPassword} autocomplete="new-password" />
      <TextField label="确认新密码" type="password" bind:value={confirmPassword} autocomplete="new-password" />
    {:else if targetMode === 'totp'}
      {#if totpQR}
        <div class="totp-box">
          <img src={totpQR} alt="TOTP 二维码" width="180" height="180" />
          <div class="totp-info">
            <code class="secret">{totpSecret}</code>
            <TextField label="6 位验证码" bind:value={totpCode} inputmode="numeric" maxlength={6} autocomplete="one-time-code" />
          </div>
        </div>
      {:else}
        <p class="muted">正在生成密钥…</p>
      {/if}
    {:else}
      <p class="muted dialog-note">关闭验证前，请确认当前网络环境可信。</p>
    {/if}

    {#if authError}<div class="error">{authError}</div>{/if}
  </div>

  {#snippet footer()}
    <Button variant="subtle" onclick={() => (authOpen = false)}>取消</Button>
    <Button variant={targetMode === 'none' ? 'danger' : 'primary'} loading={authBusy} onclick={saveAuth}>
      {targetMode === 'none' ? '关闭验证' : '保存'}
    </Button>
  {/snippet}
</Dialog>

<Dialog bind:open={licenseOpen} title={licenseTitle} width={720}>
  <pre class="license-text">{licenseText}</pre>
  {#snippet footer()}
    <Button variant="secondary" onclick={() => (licenseOpen = false)}>关闭</Button>
  {/snippet}
</Dialog>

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
  .section-head h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 500;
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
  .actions {
    display: flex;
    justify-content: flex-end;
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
  .badge {
    padding: 3px 9px;
    font-size: 12px;
    color: var(--accent);
    background: var(--accent-subtle);
    border-radius: 999px;
  }
  .auth-actions {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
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
    white-space: pre-wrap;
    word-break: break-word;
    color: var(--text-2);
  }
  .dialog-form {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .dialog-note {
    margin: 0;
    font-size: 13px;
  }
  .totp-box {
    display: flex;
    gap: 14px;
    flex-wrap: wrap;
  }
  .totp-box img {
    background: #fff;
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .totp-info {
    flex: 1;
    min-width: 170px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .secret {
    font-size: 11px;
    word-break: break-all;
    padding: 6px 8px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 3px;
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
