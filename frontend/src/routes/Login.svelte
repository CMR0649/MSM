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
  <AuthShell title="Web UI 尚未初始化">
    <div class="notice">
      <Icon name="shield" size={18} />
      <div>
        <p class="mono url">{localURL}</p>
      </div>
    </div>
    <Button variant="secondary" full onclick={() => navigate('/setup')}>查看初始化说明</Button>
  </AuthShell>
{:else}
  <AuthShell title="登录 MSM">
    <form onsubmit={submit}>
      {#if mode === 'totp'}
        <TextField
          label="验证码"
          bind:value={code}
          inputmode="numeric"
          maxlength={6}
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
        />
      {/if}

      {#if error}
        <div class="error"><Icon name="error" size={15} />{error}</div>
      {/if}

      <Button type="submit" variant="primary" full loading={busy}>
        登录
      </Button>
    </form>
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
