<script lang="ts">
  import { onMount } from 'svelte'
  import Brand from './Brand.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import IconButton from '$lib/components/IconButton.svelte'
  import Button from '$lib/components/Button.svelte'
  import { theme } from '$lib/stores/theme.svelte'
  import { navigate } from '$lib/router/router.svelte'

  let {
    query = $bindable(''),
    onCreate,
  }: { query?: string; onCreate: () => void } = $props()

  let searchInput: HTMLInputElement | null = $state(null)

  function toggleTheme() {
    theme.setMode(theme.resolved === 'dark' ? 'light' : 'dark')
  }

  onMount(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        searchInput?.focus()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })
</script>

<header class="topbar">
  <Brand />

  <label class="search">
    <Icon name="search" size={16} />
    <input bind:this={searchInput} bind:value={query} placeholder="搜索服务器名称或地址" aria-label="搜索服务器" />
    <span class="hint">Ctrl K</span>
  </label>

  <div class="actions">
    <IconButton
      name={theme.resolved === 'dark' ? 'sun' : 'moon'}
      label={theme.resolved === 'dark' ? '切换到浅色' : '切换到深色'}
      onclick={toggleTheme}
    />
    <Button variant="primary" onclick={onCreate} title="新建服务器">
      <Icon name="plus" size={16} />
      <span class="create-label">新建服务器</span>
    </Button>
    <IconButton name="settings" label="设置" onclick={() => navigate('/settings')} />
  </div>
</header>

<style>
  .topbar {
    display: flex;
    align-items: center;
    gap: 20px;
    height: var(--topbar-height);
    padding: 0 24px;
    border-bottom: 1px solid var(--border);
    background: var(--surface);
  }
  .search {
    display: flex;
    align-items: center;
    gap: 8px;
    width: min(360px, 34vw);
    height: 32px;
    padding: 0 10px;
    margin-left: 12px;
    color: var(--text-3);
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    transition:
      border-color var(--motion-fast) var(--ease-enter),
      background-color var(--motion-fast) var(--ease-enter);
  }
  .search:focus-within {
    background: var(--surface);
    border-color: var(--accent);
  }
  .search input {
    flex: 1;
    min-width: 0;
    border: none;
    outline: none;
    background: transparent;
    font-size: 13px;
    color: var(--text);
  }
  .search input::placeholder {
    color: var(--text-3);
  }
  .hint {
    padding: 1px 5px;
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--text-3);
    border: 1px solid var(--border);
    border-radius: 3px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: auto;
  }
  @media (max-width: 860px) {
    .topbar {
      gap: 10px;
      padding: 0 14px;
    }
    .search {
      width: auto;
      flex: 1;
      margin-left: 4px;
    }
    .hint {
      display: none;
    }
  }
  @media (max-width: 620px) {
    .topbar :global(.brand span) {
      display: none;
    }
    .search {
      min-width: 0;
    }
    .create-label {
      display: none;
    }
    .actions :global(.btn) {
      padding: 0 9px;
    }
  }
</style>
