<script lang="ts">
  import { onMount } from 'svelte'
  import type { Server, WorldInfo } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { errorMessage, copyText } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import Toggle from '$lib/components/Toggle.svelte'
  import EmptyState from '$lib/components/EmptyState.svelte'
  import Spinner from '$lib/components/Spinner.svelte'

  let { server }: { server: Server } = $props()
  let world = $state<WorldInfo | null>(null)
  let loading = $state(true)
  let error = $state('')
  let saving = $state('')

  const rules = [
    { key: 'doDaylightCycle', label: '昼夜循环' },
    { key: 'doWeatherCycle', label: '天气变化' },
    { key: 'doMobSpawning', label: '生物生成' },
    { key: 'doMobLoot', label: '生物掉落物' },
    { key: 'doTileDrops', label: '方块掉落物' },
    { key: 'keepInventory', label: '死亡保留物品' },
    { key: 'mobGriefing', label: '生物破坏方块' },
    { key: 'naturalRegeneration', label: '自然生命恢复' },
    { key: 'doFireTick', label: '火焰蔓延' },
    { key: 'doImmediateRespawn', label: '立即重生' },
    { key: 'commandBlockOutput', label: '命令方块输出' },
    { key: 'sendCommandFeedback', label: '命令反馈' },
    { key: 'showDeathMessages', label: '死亡消息' },
    { key: 'announceAdvancements', label: '进度公告' },
    { key: 'disableElytraMovementCheck', label: '关闭鞘翅移动检测' },
    { key: 'spectatorsGenerateChunks', label: '旁观者生成区块' },
  ]

  onMount(load)

  async function load() {
    loading = true
    error = ''
    try {
      world = await api.world(server.id)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  function ruleValue(key: string) {
    return world?.rules[key] === 'true'
  }

  async function toggle(key: string, value: boolean) {
    if (!world || world.running || saving) return
    saving = key
    error = ''
    try {
      world = await api.updateWorldRules(server.id, { [key]: value })
    } catch (err) {
      error = errorMessage(err)
    } finally {
      saving = ''
    }
  }

  async function copySeed() {
    if (!world?.seed) return
    if (await copyText(world.seed)) toast.success('种子已复制')
    else toast.error('复制失败')
  }
</script>

<div class="world-page">
  <div class="page-header">
  <PageHeader title="世界">
    <Button variant="secondary" size="sm" onclick={load} disabled={loading}>刷新</Button>
  </PageHeader>
  </div>

  {#if loading}
    <div class="loading"><Spinner size={18} /> 正在读取世界数据…</div>
  {:else if error}
    <div class="error">{error}</div>
  {:else if !world?.generated}
    <div class="empty card">
      <EmptyState icon="worlds" title="世界尚未生成">
        启动一次服务器后，这里会显示种子和游戏规则。
      </EmptyState>
    </div>
  {:else}
    <div class="content">
      <section class="card seed-card">
        <div>
          <span class="caption">世界种子</span>
          <div class="seed mono">{world.seed || '未知'}</div>
        </div>
        <Button variant="secondary" size="sm" disabled={!world.seed} onclick={copySeed}>
          <Icon name="copy" size={14} /> 复制
        </Button>
      </section>

      {#if world.running}
        <div class="note">
          服务器正在运行，世界规则暂时只读；停止服务器后可以修改。
        </div>
      {/if}

      <section class="card rules">
        <div class="section-head"><h2>游戏规则</h2></div>
        <div class="rule-grid">
          {#each rules as rule (rule.key)}
            <div class="rule" class:disabled={world.running}>
              <Toggle
                label={rule.label}
                checked={ruleValue(rule.key)}
                disabled={world.running || saving === rule.key}
                onchange={(value) => toggle(rule.key, value)}
              />
            </div>
          {/each}
        </div>
      </section>
    </div>
  {/if}
</div>

<style>
  .world-page {
    height: 100%;
    overflow: auto;
  }
  .page-header {
    padding: 20px 28px 0;
  }
  .content {
    max-width: 960px;
    margin: 0 auto;
    padding: 20px 28px 48px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .seed-card {
    padding: 18px 20px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }
  .caption {
    font-size: 12px;
    color: var(--text-3);
  }
  .seed {
    margin-top: 5px;
    font-size: 18px;
    color: var(--text);
    word-break: break-all;
  }
  .rules {
    padding: 18px 20px;
  }
  .section-head h2 {
    margin: 0 0 14px;
    font-size: 15px;
    font-weight: 500;
  }
  .rule-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }
  .rule.disabled {
    opacity: 0.55;
  }
  .note,
  .loading,
  .error {
    font-size: 12px;
    color: var(--warning);
  }
  .note {
    padding: 0 2px;
  }
  .loading {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 28px;
    color: var(--text-3);
  }
  .error {
    padding: 28px;
    color: var(--danger);
  }
  .empty {
    margin: 20px 28px;
    padding: 18px;
  }
  @media (max-width: 700px) {
    .rule-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
