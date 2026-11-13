<script lang="ts">
  import { navigate } from '$lib/router/router.svelte'
</script>

<button class="brand" aria-label="返回主页" onclick={() => navigate('/')}>
  <svg viewBox="0 0 64 64" aria-hidden="true">
    <rect width="64" height="64" rx="12" fill="var(--accent)" />
    <path d="M16 44V22l8 8 8-12 8 12 8-8v22h-8V33l-8 10-8-10v11z" fill="var(--accent-fg)" />
  </svg>
  <span>MSM</span>
</button>

<style>
  .brand {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    font-size: 16px;
    font-weight: 500;
    letter-spacing: 0.02em;
    color: var(--text);
  }
  svg {
    width: 26px;
    height: 26px;
  }
</style>
