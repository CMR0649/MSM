<script lang="ts">
  import type { Snippet } from 'svelte'
  import Brand from './Brand.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import { theme } from '$lib/stores/theme.svelte'

  let { title, children }: { title: string; children?: Snippet } = $props()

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
      </div>
      {#if children}{@render children()}{/if}
    </section>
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
