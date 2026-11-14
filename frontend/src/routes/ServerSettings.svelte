<script lang="ts">
  import { onMount } from 'svelte'
  import type { Server } from '$lib/api/types'
  import { api } from '$lib/api/client'
  import { toast } from '$lib/stores/toast.svelte'
  import { errorMessage } from '$lib/format'
  import PageHeader from '$lib/components/PageHeader.svelte'
  import Button from '$lib/components/Button.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Select from '$lib/components/Select.svelte'
  import Toggle from '$lib/components/Toggle.svelte'
  import Spinner from '$lib/components/Spinner.svelte'

  let { server }: { server: Server } = $props()
  let properties = $state<Record<string, string>>({})
  let memory = $state('4096')
  let loading = $state(true)
  let saving = $state(false)
  let error = $state('')

  const difficulties = [
    { value: '0', label: '和平' },
    { value: '1', label: '简单' },
    { value: '2', label: '普通' },
    { value: '3', label: '困难' },
  ]
  const gameModes = [
    { value: '0', label: '生存' },
    { value: '1', label: '创造' },
    { value: '2', label: '冒险' },
    { value: '3', label: '旁观' },
  ]
  const namedDifficulties = [
    { value: 'peaceful', label: '和平' },
    { value: 'easy', label: '简单' },
    { value: 'normal', label: '普通' },
    { value: 'hard', label: '困难' },
  ]
  const namedGameModes = [
    { value: 'survival', label: '生存' },
    { value: 'creative', label: '创造' },
    { value: 'adventure', label: '冒险' },
    { value: 'spectator', label: '旁观' },
  ]
  const difficultyOptions = $derived(
    /^\d+$/.test(properties.difficulty ?? '') ? difficulties : namedDifficulties,
  )
  const gameModeOptions = $derived(
    /^\d+$/.test(properties.gamemode ?? '') ? gameModes : namedGameModes,
  )

  const boolKeys = [
    ['online-mode', '正版验证'],
    ['pvp', '允许 PVP'],
    ['allow-flight', '允许飞行'],
    ['enable-command-block', '启用命令方块'],
    ['white-list', '启用白名单'],
    ['spawn-monsters', '生成怪物'],
    ['spawn-animals', '生成动物'],
    ['generate-structures', '生成结构'],
  ] as const

  const defaults: Record<string, string> = {
    motd: '',
    'server-port': '25565',
    'max-players': '20',
    difficulty: '2',
    gamemode: '0',
    'view-distance': '10',
    'simulation-distance': '10',
    'spawn-protection': '16',
    'online-mode': 'true',
    pvp: 'true',
    'allow-flight': 'false',
    'enable-command-block': 'false',
    'white-list': 'false',
    'spawn-monsters': 'true',
    'spawn-animals': 'true',
    'generate-structures': 'true',
  }

  onMount(load)

  async function load() {
    loading = true
    error = ''
    try {
      const data = await api.serverSettings(server.id)
      properties = { ...defaults, ...data.properties }
      memory = String(data.memoryMB)
    } catch (err) {
      error = errorMessage(err)
    } finally {
      loading = false
    }
  }

  function checked(key: string, fallback = true) {
    const value = properties[key]
    if (value === undefined || value === '') return fallback
    return value === 'true'
  }

  function setBool(key: string, value: boolean) {
    properties[key] = value ? 'true' : 'false'
  }

  async function save() {
    error = ''
    const memoryMB = Number(memory)
    if (!Number.isInteger(memoryMB) || memoryMB < 512 || memoryMB > 65536) {
      error = '内存需要在 512–65536 MB 之间'
      return
    }
    saving = true
    try {
      const updated = await api.updateServerSettings(server.id, {
        properties: { ...properties },
        memoryMB,
      })
      Object.assign(server, updated)
      toast.success(server.status === 'running' ? '已保存，重启服务器后生效' : '已保存')
    } catch (err) {
      error = errorMessage(err)
    } finally {
      saving = false
    }
  }
</script>

<div class="settings-page">
  <div class="page-header">
  <PageHeader title="服务器设置">
    <Button variant="secondary" size="sm" onclick={load} disabled={loading}>重新读取</Button>
    <Button variant="primary" size="sm" loading={saving} onclick={save}>保存</Button>
  </PageHeader>
  </div>

  {#if loading}
    <div class="loading"><Spinner size={18} /> 正在读取 server.properties…</div>
  {:else}
    <div class="content">
      <section class="card section">
        <div class="section-head"><h2>常规</h2></div>
        <div class="grid">
          <TextField label="MOTD" bind:value={properties['motd']} />
          <TextField label="端口" bind:value={properties['server-port']} inputmode="numeric" />
          <TextField label="最大玩家数" bind:value={properties['max-players']} inputmode="numeric" />
          <TextField label="内存上限（MB）" bind:value={memory} inputmode="numeric" />
          <Select label="难度" bind:value={properties['difficulty']} options={difficultyOptions} />
          <Select label="默认游戏模式" bind:value={properties['gamemode']} options={gameModeOptions} />
          <TextField label="视距" bind:value={properties['view-distance']} inputmode="numeric" />
          <TextField label="模拟距离" bind:value={properties['simulation-distance']} inputmode="numeric" />
          <TextField label="出生点保护" bind:value={properties['spawn-protection']} inputmode="numeric" />
        </div>
        {#if server.status === 'running'}
          <div class="note">服务器正在运行，端口、视距等设置需要重启后生效。</div>
        {/if}
      </section>

      <section class="card section">
        <div class="section-head"><h2>规则</h2></div>
        <div class="toggles">
          {#each boolKeys as [key, label] (key)}
            <Toggle
              label={label}
              checked={checked(key)}
              onchange={(value) => setBool(key, value)}
            />
          {/each}
        </div>
      </section>

      {#if error}<div class="error">{error}</div>{/if}
    </div>
  {/if}
</div>

<style>
  .settings-page {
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
  .section {
    padding: 18px 20px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  .section-head h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 500;
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }
  .toggles {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }
  .loading {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 28px;
    color: var(--text-3);
    font-size: 13px;
  }
  .note {
    font-size: 12px;
    color: var(--warning);
  }
  .error {
    color: var(--danger);
    font-size: 12px;
  }
  @media (max-width: 700px) {
    .grid,
    .toggles {
      grid-template-columns: 1fr;
    }
  }
</style>
