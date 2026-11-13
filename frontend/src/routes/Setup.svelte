<script lang="ts">
  import QRCode from 'qrcode'
  import AuthShell from '$lib/features/AuthShell.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import { app } from '$lib/stores/app.svelte'
  import { api } from '$lib/api/client'
  import { navigate } from '$lib/router/router.svelte'
  import { copyText, errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'

  type Mode = 'password' | 'totp' | 'none'

  let chosen = $state<Mode>('password')
  let password = $state('')
  let confirm = $state('')
  let code = $state('')
  let secret = $state('')
  let otpauth = $state('')
  let qr = $state('')
  let confirmed = $state(false)
  let busy = $state(false)
  let error = $state('')

  const setupAllowed = $derived(app.meta?.auth.setupAllowed ?? false)
  const localURL = $derived(`http://127.0.0.1:${location.port || '25580'}`)

  async function choose(mode: Mode) {
    chosen = mode
    error = ''
    if (mode === 'totp' && !secret) await beginTOTP()
  }

  async function beginTOTP() {
    try {
      const res = await api.setupTOTP()
      secret = res.secret
      otpauth = res.url
      qr = await QRCode.toDataURL(res.url, { width: 160, margin: 1 })
    } catch (err) {
      error = errorMessage(err)
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    error = ''
    if (chosen === 'password') {
      if (password.length < 8) {
        error = '密码至少需要 8 个字符'
        return
      }
      if (password !== confirm) {
        error = '两次输入的密码不一致'
        return
      }
    }
    if (chosen === 'totp' && code.trim().length !== 6) {
      error = '请输入 6 位验证码'
      return
    }
    if (chosen === 'none' && !confirmed) {
      error = '请先确认风险'
      return
    }
    busy = true
    try {
      await api.setup({
        mode: chosen,
        password: chosen === 'password' ? password : undefined,
        code: chosen === 'totp' ? code.trim() : undefined,
      })
      await app.refreshMeta()
      await app.loadServers()
      app.startWS()
      toast.success('初始化完成')
      navigate('/')
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }

  async function copySecret() {
    const ok = await copyText(secret)
    if (ok) toast.success('密钥已复制')
  }
</script>

{#if !setupAllowed}
  <AuthShell title="需要在主机上初始化" subtitle="初始化接口只接受来自本机的请求。">
    <div class="notice">
      <Icon name="shield" size={18} />
      <div>
        <p>请在运行 MSM 的机器上打开下面的地址完成初始化：</p>
        <p class="mono url">{localURL}</p>
      </div>
    </div>
    <Button variant="secondary" full onclick={() => navigate('/login')}>返回登录</Button>
  </AuthShell>
{:else}
  <AuthShell title="初始化 Web 访问" subtitle="选择一种验证方式。之后可以在 Web UI 的设置中修改。">
    <form onsubmit={submit}>
      <div class="modes" role="radiogroup" aria-label="验证方式">
        <button
          type="button"
          class="mode"
          class:selected={chosen === 'password'}
          role="radio"
          aria-checked={chosen === 'password'}
          onclick={() => choose('password')}
        >
          <Icon name="key" size={18} />
          <span class="mode-name">密码</span>
          <span class="mode-desc">使用管理密码登录</span>
        </button>
        <button
          type="button"
          class="mode"
          class:selected={chosen === 'totp'}
          role="radio"
          aria-checked={chosen === 'totp'}
          onclick={() => choose('totp')}
        >
          <Icon name="shield" size={18} />
          <span class="mode-name">2FA</span>
          <span class="mode-desc">身份验证器 TOTP</span>
        </button>
        <button
          type="button"
          class="mode"
          class:selected={chosen === 'none'}
          role="radio"
          aria-checked={chosen === 'none'}
          onclick={() => choose('none')}
        >
          <Icon name="globe" size={18} />
          <span class="mode-name">关闭</span>
          <span class="mode-desc">不验证，风险较高</span>
        </button>
      </div>

      {#if chosen === 'password'}
        <TextField label="密码" type="password" bind:value={password} autocomplete="new-password" hint="至少 8 个字符" />
        <TextField label="确认密码" type="password" bind:value={confirm} autocomplete="new-password" />
      {:else if chosen === 'totp'}
        {#if qr}
          <div class="totp">
            <img src={qr} alt="TOTP 二维码" width="190" height="190" />
            <div class="totp-info">
              <span class="muted">扫描二维码，或手动添加密钥：</span>
              <button type="button" class="secret mono" onclick={copySecret} title="复制密钥">{secret} <Icon name="copy" size={13} /></button>
              <TextField label="6 位验证码" bind:value={code} inputmode="numeric" maxlength={6} autocomplete="one-time-code" />
            </div>
          </div>
        {:else}
          <p class="muted">正在生成密钥…</p>
        {/if}
      {:else}
        <div class="warning">
          <Icon name="warning" size={18} />
          <p>关闭验证后，任何能访问此端口的人都可以控制服务器。请仅在可信网络中这样做。</p>
        </div>
        <label class="check">
          <input type="checkbox" bind:checked={confirmed} />
          <span>我了解风险，并确认关闭验证</span>
        </label>
      {/if}

      {#if error}
        <div class="error"><Icon name="error" size={15} />{error}</div>
      {/if}

      <Button type="submit" variant="primary" full loading={busy}>完成初始化</Button>
    </form>
  </AuthShell>
{/if}

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .modes {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .mode {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 3px;
    padding: 10px;
    text-align: left;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    transition:
      border-color var(--motion-fast) var(--ease-enter),
      background-color var(--motion-fast) var(--ease-enter);
  }
  .mode:hover {
    border-color: var(--border-strong);
    background: var(--surface-2);
  }
  .mode.selected {
    border-color: var(--accent);
    background: var(--accent-subtle);
  }
  .mode :global(.icon) {
    color: var(--text-2);
  }
  .mode.selected :global(.icon) {
    color: var(--accent);
  }
  .mode-name {
    font-size: 13px;
    font-weight: 500;
  }
  .mode-desc {
    font-size: 10.5px;
    line-height: 1.35;
    color: var(--text-3);
  }
  .totp {
    display: flex;
    gap: 14px;
    align-items: flex-start;
    flex-wrap: wrap;
  }
  .totp img {
    border-radius: var(--radius);
    border: 1px solid var(--border);
    background: #fff;
  }
  .totp-info {
    flex: 1;
    min-width: 180px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .totp-info .muted {
    font-size: 11.5px;
    line-height: 1.5;
  }
  .secret {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 8px;
    font-size: 11px;
    text-align: left;
    word-break: break-all;
    color: var(--text);
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .secret:hover {
    border-color: var(--border-strong);
  }
  .warning,
  .error,
  .notice {
    display: flex;
    gap: 9px;
    padding: 10px 12px;
    font-size: 12.5px;
    line-height: 1.6;
    border-radius: var(--radius);
  }
  .warning {
    color: color-mix(in srgb, var(--warning) 70%, var(--text));
    background: color-mix(in srgb, var(--warning) 10%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--warning) 35%, var(--border));
  }
  .warning p {
    margin: 0;
  }
  .error {
    align-items: center;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
  }
  .notice {
    color: var(--text-2);
    background: var(--surface-2);
    border: 1px solid var(--border);
    margin-bottom: 16px;
  }
  .notice p {
    margin: 0;
  }
  .url {
    margin-top: 4px !important;
    color: var(--text);
  }
  .check {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12.5px;
    color: var(--text-2);
  }
  .check input {
    accent-color: var(--accent);
  }
</style>
