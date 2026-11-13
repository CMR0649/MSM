<script lang="ts">
  import { onMount } from 'svelte'
  import Brand from '$lib/features/Brand.svelte'
  import Spinner from '$lib/components/Spinner.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import ToastHost from '$lib/components/ToastHost.svelte'
  import Home from './routes/Home.svelte'
  import Settings from './routes/Settings.svelte'
  import Login from './routes/Login.svelte'
  import ServerShell from './routes/ServerShell.svelte'
  import { app } from '$lib/stores/app.svelte'
  import { theme } from '$lib/stores/theme.svelte'
  import { router, matchRoute, navigate } from '$lib/router/router.svelte'

  theme.init()

  let bootError = $state('')

  const route = $derived(matchRoute(router.path))

  onMount(() => {
    void boot()
    const onUnauthorized = async () => {
      app.stopWS()
      try {
        await app.refreshMeta()
      } catch {
        /* keep the current screen */
      }
    }
    window.addEventListener('msm:unauthorized', onUnauthorized)
    return () => window.removeEventListener('msm:unauthorized', onUnauthorized)
  })

  async function boot() {
    bootError = ''
    try {
      await app.init()
    } catch (error) {
      bootError = error instanceof Error ? error.message : '启动失败'
    }
  }

  $effect(() => {
    if (app.meta?.auth.authenticated) app.startWS()
    else app.stopWS()
  })

  $effect(() => {
    if (app.meta?.shell !== 'desktop') return
    const prevent = (event: MouseEvent) => event.preventDefault()
    document.addEventListener('contextmenu', prevent, true)
    return () => document.removeEventListener('contextmenu', prevent, true)
  })

  $effect(() => {
    const meta = app.meta
    if (!meta) return
    const path = router.path
    if (!meta.auth.authenticated) {
      if (path !== '/login') navigate('/login', true)
    } else if (path === '/login') {
      navigate('/', true)
    }
  })
</script>

{#if bootError}
  <div class="boot">
    <div class="boot-card">
      <Brand />
      <h1>无法连接 MSM 服务</h1>
      <p>{bootError}</p>
      <Button variant="primary" onclick={boot}>重试</Button>
    </div>
  </div>
{:else if !app.ready}
  <div class="boot">
    <div class="boot-inner">
      <Brand />
      <div class="loading"><Spinner size={18} /><span>正在加载…</span></div>
    </div>
  </div>
{:else}
  {#if route.name === 'home'}
    <Home />
  {:else if route.name === 'settings'}
    <Settings />
  {:else if route.name === 'login'}
    <Login />
  {:else if route.name === 'server'}
    {#key route.id}
      <ServerShell id={route.id} page={route.page} />
    {/key}
  {:else}
    <div class="notfound">
      <EmptyState icon="error" title="页面不存在">
        <Button variant="primary" onclick={() => navigate('/')}>
          <Icon name="home" size={15} />
          返回主页
        </Button>
      </EmptyState>
    </div>
  {/if}
{/if}

<ToastHost />

<style>
  .boot {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 24px;
    background: var(--bg);
  }
  .boot-inner {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 18px;
  }
  .loading {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--text-2);
  }
  .boot-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    max-width: 420px;
    padding: 24px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-2);
  }
  .boot-card h1 {
    margin: 12px 0 0;
    font-size: 18px;
    font-weight: 500;
  }
  .boot-card p {
    margin: 0;
    font-size: 13px;
    color: var(--text-2);
    line-height: 1.6;
  }
  .notfound {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
  }
</style>
