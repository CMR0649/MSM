<script lang="ts">
  import QRCode from 'qrcode'
  import Dialog from '$lib/components/Dialog.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import { api } from '$lib/api/client'
  import { app } from '$lib/stores/app.svelte'
  import { errorMessage } from '$lib/format'

  type Mode = 'password' | 'totp' | 'none'

  let {
    open = $bindable(false),
    oncomplete,
    oncancel,
  }: { open?: boolean; oncomplete?: () => void; oncancel?: () => void } = $props()

  let mode = $state<Mode>('password')
  let password = $state('')
  let confirm = $state('')
  let code = $state('')
  let secret = $state('')
  let qr = $state('')
  let confirmed = $state(false)
  let busy = $state(false)
  let error = $state('')
  let completed = false
  let wasOpen = false

  $effect(() => {
    if (open) {
      wasOpen = true
      return
    }
    if (wasOpen) {
      wasOpen = false
      if (!completed) oncancel?.()
      completed = false
    }
  })

  $effect(() => {
    if (!open) return
    mode = 'password'
    password = ''
    confirm = ''
    code = ''
    secret = ''
    qr = ''
    confirmed = false
    error = ''
  })

  async function choose(next: Mode) {
    mode = next
    error = ''
    if (next === 'totp' && !secret) await beginTOTP()
  }

  async function beginTOTP() {
    try {
      const res = await api.setupTOTP()
      secret = res.secret
      qr = await QRCode.toDataURL(res.url, { width: 160, margin: 1 })
    } catch (err) {
      error = errorMessage(err)
    }
  }

  const aegisURL = 'https://github.com/beemdevelopment/Aegis/releases'

  async function openAegis() {
    if (app.meta?.shell === 'desktop') {
      try {
        await api.openExternal(aegisURL)
      } catch (err) {
        error = errorMessage(err)
      }
    } else {
      window.open(aegisURL, '_blank', 'noopener,noreferrer')
    }
  }

  async function doSubmit() {
    error = ''
    if (mode === 'password') {
      if (password === '') {
        error = '密码不能为空'
        return
      }
      if (password !== confirm) {
        error = '两次输入的密码不一致'
        return
      }
    }
    if (mode === 'totp' && code.trim().length !== 6) {
      error = '请输入 6 位验证码'
      return
    }
    if (mode === 'none' && !confirmed) {
      error = '请先确认风险'
      return
    }
    busy = true
    try {
      await api.setup({
        mode,
        password: mode === 'password' ? password : undefined,
        code: mode === 'totp' ? code.trim() : undefined,
      })
      completed = true
      open = false
      oncomplete?.()
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog bind:open title="初始化 Web 访问" width={480}>
  <form
    class="form"
    onsubmit={(event) => {
      event.preventDefault()
      void doSubmit()
    }}
  >
    <div class="modes" role="radiogroup" aria-label="验证方式">
      <button
        type="button"
        class="mode"
        class:selected={mode === 'password'}
        role="radio"
        aria-checked={mode === 'password'}
        onclick={() => choose('password')}
      >
        <Icon name="key" size={18} />
        <span>密码</span>
      </button>
      <button
        type="button"
        class="mode"
        class:selected={mode === 'totp'}
        role="radio"
        aria-checked={mode === 'totp'}
        onclick={() => choose('totp')}
      >
        <Icon name="shield" size={18} />
        <span>2FA</span>
      </button>
      <button
        type="button"
        class="mode"
        class:selected={mode === 'none'}
        role="radio"
        aria-checked={mode === 'none'}
        onclick={() => choose('none')}
      >
        <Icon name="harm" size={18} />
        <span>关闭</span>
      </button>
    </div>

    {#if mode === 'password'}
      <TextField label="密码" type="password" bind:value={password} autocomplete="new-password" />
      <TextField label="确认密码" type="password" bind:value={confirm} autocomplete="new-password" />
    {:else if mode === 'totp'}
      {#if qr}
        <div class="totp">
          <img src={qr} alt="TOTP 二维码" width="160" height="160" />
          <div class="totp-info">
            <code class="secret">{secret}</code>
            <TextField label="6 位验证码" bind:value={code} inputmode="numeric" maxlength={6} autocomplete="one-time-code" />
          </div>
        </div>
        <button type="button" class="authenticator" onclick={openAegis}>
          没有身份验证器应用？点击此处获取
        </button>
      {:else}
        <p class="muted">正在生成密钥…</p>
      {/if}
    {:else}
      <div class="warning">
        <Icon name="warning" size={18} />
        <p>关闭验证后，任何能访问 Web UI 的人都可以控制服务器。</p>
      </div>
      <label class="check">
        <input type="checkbox" bind:checked={confirmed} />
        <span>我了解风险</span>
      </label>
    {/if}

    {#if error}
      <div class="error"><Icon name="error" size={15} />{error}</div>
    {/if}
  </form>

  {#snippet footer()}
    <Button variant="subtle" onclick={() => (open = false)}>取消</Button>
    <Button variant="primary" loading={busy} onclick={doSubmit}>完成初始化</Button>
  {/snippet}
</Dialog>

<style>
  .form {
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
    align-items: center;
    justify-content: center;
    gap: 7px;
    height: 44px;
    color: var(--text-2);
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
    color: var(--accent);
    border-color: var(--accent);
    background: var(--accent-subtle);
  }
  .totp {
    display: flex;
    gap: 14px;
    flex-wrap: wrap;
  }
  .totp img {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: #fff;
  }
  .totp-info {
    flex: 1;
    min-width: 160px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .authenticator {
    align-self: flex-start;
    font-size: 11.5px;
    color: var(--accent);
    text-align: left;
  }
  .authenticator:hover {
    text-decoration: underline;
  }
  .secret {
    font-size: 11px;
    word-break: break-all;
    padding: 6px 8px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 3px;
  }
  .warning {
    display: flex;
    gap: 9px;
    padding: 10px 12px;
    font-size: 12.5px;
    line-height: 1.6;
    color: color-mix(in srgb, var(--warning) 70%, var(--text));
    background: color-mix(in srgb, var(--warning) 10%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--warning) 35%, var(--border));
    border-radius: var(--radius);
  }
  .warning p {
    margin: 0;
  }
  .error {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    font-size: 12.5px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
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
