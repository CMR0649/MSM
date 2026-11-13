<script lang="ts">
  import AuthShell from '$lib/features/AuthShell.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import { app } from '$lib/stores/app.svelte'
  import { api } from '$lib/api/client'
  import { navigate } from '$lib/router/router.svelte'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'

  let password = $state('')
  let code = $state('')
  let error = $state('')
  let busy = $state(false)

  const mode = $derived(app.meta?.auth.mode ?? '')
  const needsSetup = $derived(app.meta?.auth.needsSetup ?? false)
  const setupAllowed = $derived(app.meta?.auth.setupAllowed ?? false)
  const localURL = $derived(`http://127.0.0.1:${location.port || '25580'}`)

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    error = ''
    busy = true
    try {
      await api.login(mode === 'totp' ? { code } : { password })
      await app.refreshMeta()
      await app.loadServers()
      app.startWS()
      toast.success('登录成功')
      navigate('/')
    } catch (err) {
      error = errorMessage(err)
    } finally {
      busy = false
    }
  }
</script>

{#if needsSetup}
  <AuthShell title="Web UI 尚未初始化" subtitle="为防止被局域网中的其他人抢先设置，初始化只能从本机完成。">
    <div class="notice">
      <Icon name="shield" size={18} />
      <div>
        <p>请在运行 MSM 的机器上打开下面的地址，完成验证方式设置：</p>
        <p class="mono url">{localURL}</p>
      </div>
    </div>
    <Button variant="secondary" full onclick={() => navigate('/setup')}>查看初始化说明</Button>
  </AuthShell>
{:else}
  <AuthShell
    title="登录 MSM"
    subtitle={mode === 'totp' ? '输入身份验证器中的 6 位验证码。' : '输入管理密码以继续。'}
  >
    <form onsubmit={submit}>
      {#if mode === 'totp'}
        <TextField
          label="验证码"
          bind:value={code}
          inputmode="numeric"
          maxlength={6}
          placeholder="000000"
          autocomplete="one-time-code"
          icon="shield"
        />
      {:else}
        <TextField
          label="密码"
          type="password"
          bind:value={password}
          autocomplete="current-password"
          icon="lock"
          placeholder="输入密码"
        />
      {/if}

      {#if error}
        <div class="error"><Icon name="error" size={15} />{error}</div>
      {/if}

      <Button type="submit" variant="primary" full loading={busy}>
        登录
      </Button>
    </form>

    <p class="help">
      忘记密码或验证器？在运行 MSM 的机器上执行
      <code>msm auth reset</code>。
    </p>
  </AuthShell>
{/if}

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: 14px;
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
  .help {
    margin: 16px 0 0;
    font-size: 11.5px;
    line-height: 1.6;
    color: var(--text-3);
  }
  code {
    font-family: var(--font-mono);
    font-size: 11px;
    padding: 1px 4px;
    white-space: nowrap;
    background: var(--surface-3);
    border-radius: 3px;
  }
  .notice {
    display: flex;
    gap: 12px;
    padding: 12px;
    margin-bottom: 16px;
    font-size: 12.5px;
    line-height: 1.65;
    color: var(--text-2);
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .notice p {
    margin: 0;
  }
  .url {
    margin-top: 4px !important;
    font-size: 12px;
    color: var(--text);
  }
</style>
