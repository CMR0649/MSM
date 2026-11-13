<script lang="ts">
  import Drawer from '$lib/components/Drawer.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Select from '$lib/components/Select.svelte'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import type { Server } from '$lib/api/types'

  let {
    open = $bindable(false),
    oncreated,
  }: { open?: boolean; oncreated?: (server: Server) => void } = $props()

  const cores = [
    { id: 'Vanilla', label: 'Vanilla', desc: '官方原版' },
    { id: 'Snapshot', label: 'Snapshot', desc: '开发快照' },
    { id: 'Paper', label: 'Paper', desc: '高性能优化' },
    { id: 'Purpur', label: 'Purpur', desc: 'Paper 扩展' },
    { id: 'Fabric', label: 'Fabric', desc: '轻量模组' },
    { id: 'Forge', label: 'Forge', desc: '经典模组' },
    { id: 'NeoForge', label: 'NeoForge', desc: '新一代模组' },
    { id: 'Quilt', label: 'Quilt', desc: 'Fabric 分支' },
    { id: 'Spigot', label: 'Spigot', desc: '插件服务端' },
  ]
  const versions = ['1.21.4', '1.21.1', '1.20.6', '1.20.4', '1.19.4', '1.18.2', '1.16.5', '1.12.2']
  const memoryOptions = [
    { value: '2048', label: '2 GB' },
    { value: '4096', label: '4 GB' },
    { value: '6144', label: '6 GB' },
    { value: '8192', label: '8 GB' },
    { value: '12288', label: '12 GB' },
    { value: '16384', label: '16 GB' },
  ]

  let step = $state(1)
  let core = $state('Paper')
  let version = $state('1.21.4')
  let name = $state('')
  let port = $state('25569')
  let memory = $state('4096')
  let submitting = $state(false)
  let error = $state('')

  const coreLabel = $derived(cores.find((item) => item.id === core)?.label ?? core)

  $effect(() => {
    if (!open) return
    step = 1
    core = 'Paper'
    version = '1.21.4'
    name = ''
    port = '25569'
    memory = '4096'
    error = ''
  })

  function next() {
    error = ''
    if (step === 3) {
      void submit()
      return
    }
    step += 1
  }

  function back() {
    error = ''
    if (step > 1) step -= 1
  }

  async function submit() {
    if (!name.trim()) {
      error = '请填写服务器名称'
      return
    }
    const portNumber = Number(port)
    if (!Number.isInteger(portNumber) || portNumber < 1 || portNumber > 65535) {
      error = '端口需要在 1–65535 之间'
      return
    }
    submitting = true
    try {
      const server = await api.createServer({
        name: name.trim(),
        core,
        version,
        port: portNumber,
        memoryMB: Number(memory),
      })
      oncreated?.(server)
      open = false
    } catch (err) {
      error = errorMessage(err)
      toast.error(error)
    } finally {
      submitting = false
    }
  }
</script>

<Drawer
  bind:open
  title="新建服务器"
  description="界面阶段使用模拟创建，下载与安装将在管理功能阶段接入。"
  width={520}
>
  <div class="steps">
    <span class="step" class:active={step >= 1} class:done={step > 1}>1 核心</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 2} class:done={step > 2}>2 版本</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 3}>3 确认</span>
  </div>

  {#if step === 1}
    <div class="core-grid">
      {#each cores as item (item.id)}
        <button
          class="core"
          class:selected={core === item.id}
          onclick={() => (core = item.id)}
          type="button"
        >
          <span class="core-name">{item.label}</span>
          <span class="core-desc">{item.desc}</span>
        </button>
      {/each}
    </div>
  {:else if step === 2}
    <div class="form-grid">
      <Select label="Minecraft 版本" bind:value={version} options={versions.map((v) => ({ value: v, label: v }))} />
      <Select label="内存上限" bind:value={memory} options={memoryOptions} />
      <TextField label="端口" bind:value={port} inputmode="numeric" hint="默认 25565，避免与其他服务器冲突" />
      <div class="selected">
        <span class="muted">已选核心</span>
        <strong>{coreLabel}</strong>
      </div>
    </div>
  {:else}
    <div class="form-grid">
      <TextField label="服务器名称" bind:value={name} placeholder="例如：生存服" required />
      <div class="summary">
        <div><span class="muted">核心</span><span>{coreLabel} {version}</span></div>
        <div><span class="muted">内存</span><span>{Number(memory)} MB</span></div>
        <div><span class="muted">端口</span><span class="mono">{port}</span></div>
        <div><span class="muted">目录</span><span class="mono">servers/&lt;自动生成&gt;</span></div>
      </div>
      <p class="eula">
        创建即表示同意 <a href="https://aka.ms/MinecraftEULA" target="_blank" rel="noreferrer">Minecraft 最终用户许可协议</a>。
      </p>
    </div>
  {/if}

  {#if error}
    <div class="error"><Icon name="error" size={15} />{error}</div>
  {/if}

  {#snippet footer()}
    <div class="footer">
      <Button variant="subtle" onclick={() => (open = false)}>取消</Button>
      <div class="spacer"></div>
      {#if step > 1}
        <Button variant="secondary" onclick={back}>上一步</Button>
      {/if}
      <Button variant="primary" loading={submitting} onclick={next}>
        {step === 3 ? '创建服务器' : '下一步'}
      </Button>
    </div>
  {/snippet}
</Drawer>

<style>
  .steps {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 18px;
    font-size: 12px;
    color: var(--text-3);
  }
  .step.active {
    color: var(--accent);
    font-weight: 500;
  }
  .step.done {
    color: var(--text-2);
  }
  .line {
    width: 24px;
    height: 1px;
    background: var(--border-strong);
  }
  .core-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .core {
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding: 12px;
    text-align: left;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    transition:
      border-color var(--motion-fast) var(--ease-enter),
      background-color var(--motion-fast) var(--ease-enter);
  }
  .core:hover {
    border-color: var(--border-strong);
    background: var(--surface-2);
  }
  .core.selected {
    border-color: var(--accent);
    background: var(--accent-subtle);
  }
  .core-name {
    font-size: 13.5px;
    font-weight: 500;
  }
  .core-desc {
    font-size: 11px;
    color: var(--text-3);
  }
  .form-grid {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .selected {
    display: flex;
    justify-content: space-between;
    padding: 10px 12px;
    font-size: 13px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .summary {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px;
    font-size: 13px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .summary > div {
    display: flex;
    justify-content: space-between;
    gap: 16px;
  }
  .eula {
    margin: 0;
    font-size: 12px;
    color: var(--text-3);
  }
  .error {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 14px;
    padding: 9px 11px;
    font-size: 13px;
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--danger) 30%, var(--border));
    border-radius: var(--radius);
  }
  .footer {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
  }
  .spacer {
    flex: 1;
  }
  @media (max-width: 560px) {
    .core-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
