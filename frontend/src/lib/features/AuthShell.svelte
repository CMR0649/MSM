<script lang="ts">
  import type { Snippet } from 'svelte'
  import Brand from './Brand.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import { theme } from '$lib/stores/theme.svelte'
  import { app } from '$lib/stores/app.svelte'

  let {
    title,
    subtitle,
    children,
  }: { title: string; subtitle?: string; children: Snippet } = $props()

  function toggleTheme() {
    theme.setMode(theme.resolved === 'dark' ? 'light' : 'dark')
  }
</script>

<div class="auth-page">
  <header class="top">
    <Brand />
    <IconButton
      name={theme.resolved === 'dark' ? 'sun' : 'moon'}
      label={theme.resolved === 'dark' ? '切换到浅色' : '切换到深色'}
      onclick={toggleTheme}
    />
  </header>

  <main class="center">
    <section class="panel" aria-labelledby="auth-title">
      <div class="head">
        <h1 id="auth-title">{title}</h1>
        {#if subtitle}<p>{subtitle}</p>{/if}
      </div>
      {@render children()}
    </section>
    <p class="foot">MSM {app.meta?.version ?? ''} · Minecraft Server Manager</p>
  </main>
</div>

<style>
  .auth-page {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow: auto;
    background:
      radial-gradient(circle at 18% 0%, color-mix(in srgb, var(--accent) 7%, transparent), transparent 42%),
      var(--bg);
  }
  .top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 18px 24px;
  }
  .center {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 24px 16px 48px;
  }
  .panel {
    width: min(400px, 100%);
    padding: 26px 26px 24px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    box-shadow: var(--shadow-2);
    animation: panel-in var(--motion-normal) var(--ease-enter);
  }
  .head {
    margin-bottom: 20px;
  }
  h1 {
    margin: 0;
    font-size: 22px;
    font-weight: 500;
    letter-spacing: -0.01em;
  }
  .head p {
    margin: 6px 0 0;
    font-size: 13px;
    line-height: 1.6;
    color: var(--text-2);
  }
  .foot {
    margin: 18px 0 0;
    font-size: 11px;
    color: var(--text-3);
  }
  @keyframes panel-in {
    from {
      opacity: 0;
      transform: translateY(6px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
</style>
