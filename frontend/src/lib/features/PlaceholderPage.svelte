<script lang="ts">
  import type { IconName } from '$lib/icons'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'

  let { title, icon }: { title: string; icon: IconName } = $props()
</script>

<div class="placeholder">
  <PageHeader {title} />
  <div class="card">
    <EmptyState {icon} title="暂无内容" />
  </div>
</div>

<style>
  .placeholder {
    padding: 24px 28px 40px;
    max-width: 1000px;
    margin: 0 auto;
  }
  @media (max-width: 760px) {
    .placeholder {
      padding: 16px 14px 32px;
    }
  }
</style>
