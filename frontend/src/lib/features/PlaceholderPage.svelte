<script lang="ts">
  import type { IconName } from '$lib/icons'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Button from '$lib/components/Button.svelte'
  import { toast } from '$lib/stores/toast.svelte'

  let {
    title,
    description,
    icon,
    planned = [],
  }: {
    title: string
    description: string
    icon: IconName
    planned?: string[]
  } = $props()

  function later() {
    toast.show(`${title}将在管理功能阶段接入`)
  }
</script>

<div class="placeholder">
  <PageHeader {title} {description} />
  <div class="card">
    <EmptyState {icon} title={`${title}界面已就位`} description="布局与交互已经准备好，数据接入会在后续的管理功能阶段完成。">
      <Button variant="secondary" onclick={later}>
        <Icon name="info" size={15} />
        查看计划
      </Button>
    </EmptyState>
    {#if planned.length}
      <div class="planned">
        {#each planned as item (item)}
          <div class="planned-item">
            <span class="dot"></span>
            {item}
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .placeholder {
    padding: 24px 28px 40px;
    max-width: 1000px;
    margin: 0 auto;
  }
  .planned {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 8px 20px;
    padding: 16px 20px 20px;
    border-top: 1px solid var(--border);
    background: var(--surface-2);
    border-radius: 0 0 var(--radius-lg) var(--radius-lg);
  }
  .planned-item {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12.5px;
    color: var(--text-2);
  }
  .dot {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--accent);
    flex: none;
  }
  @media (max-width: 760px) {
    .placeholder {
      padding: 16px 14px 32px;
    }
  }
</style>
