<script lang="ts">
  import Dialog from '$lib/components/Dialog.svelte'
  import JavaDownloadDialog from '$lib/features/JavaDownloadDialog.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Select from '$lib/components/Select.svelte'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import type { JavaRecommendation, Server } from '$lib/api/types'

  let {
    open = $bindable(false),
    oncreated,
  }: { open?: boolean; oncreated?: (server: Server) => void } = $props()

  const cores = [
    { id: 'Vanilla', label: 'Vanilla' },
    { id: 'Snapshot', label: 'Snapshot' },
    { id: 'Paper', label: 'Paper' },
    { id: 'Purpur', label: 'Purpur' },
    { id: 'Fabric', label: 'Fabric' },
    { id: 'Forge', label: 'Forge' },
    { id: 'NeoForge', label: 'NeoForge' },
    { id: 'Quilt', label: 'Quilt' },
    { id: 'Spigot', label: 'Spigot' },
  ]
  const versions = [
    '26.1',
    '1.21.11',
    '1.21.4',
    '1.21.1',
    '1.20.6',
    '1.20.5',
    '1.20.4',
    '1.20.1',
    '1.19.4',
    '1.18.2',
    '1.17.1',
    '1.16.5',
    '1.12.2',
  ]
  const coreVersions: Record<string, { label: string; options: string[] }> = {
    Paper: { label: '构建号', options: ['Build 423', 'Build 422', 'Build 421'] },
    Purpur: { label: '构建号', options: ['Build 2194', 'Build 2193', 'Build 2192'] },
    Spigot: { label: '构建号', options: ['Build 4234', 'Build 4233', 'Build 4232'] },
    Fabric: { label: 'Loader 版本', options: ['0.16.9', '0.16.8', '0.16.5'] },
    Quilt: { label: 'Loader 版本', options: ['0.27.0', '0.26.4', '0.26.1'] },
    Forge: { label: 'Forge 版本', options: ['47.3.0', '47.2.1', '47.1.3'] },
    NeoForge: { label: 'NeoForge 版本', options: ['21.1.80', '21.1.77', '21.0.167'] },
  }
  const defaultVersions: Record<string, string> = {
    Vanilla: '1.21.4',
    Snapshot: '1.21.4',
    Paper: '1.21.4',
    Purpur: '1.21.4',
    Fabric: '1.21.4',
    Forge: '1.20.1',
    NeoForge: '1.21.1',
    Quilt: '1.21.4',
    Spigot: '1.21.4',
  }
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
  let coreVersion = $state('Build 423')
  let version = $state('1.21.4')
  let name = $state('')
  let port = $state('25569')
  let memory = $state('4096')
  let submitting = $state(false)
  let error = $state('')
  let javaRec = $state<JavaRecommendation | null>(null)
  let javaLoading = $state(false)
  let javaError = $state('')
  let javaDownloadOpen = $state(false)
  let javaDownloadMajor = $state(0)
  let javaToken = 0

  const coreLabel = $derived(cores.find((item) => item.id === core)?.label ?? core)
  const coreVersionOptions = $derived(coreVersions[core] ?? null)
  const javaRuntime = $derived(javaRec?.runtime ?? null)

  $effect(() => {
    if (!open) return
    step = 1
    core = 'Paper'
    coreVersion = 'Build 423'
    version = '1.21.4'
    name = ''
    port = '25569'
    memory = '4096'
    error = ''
    javaRec = null
    javaError = ''
  })

  $effect(() => {
    if (!open) return
    const mc = version
    const token = ++javaToken
    javaRec = null
    javaError = ''
    javaLoading = true
    api.recommendJava(mc)
      .then((rec) => {
        if (token === javaToken) javaRec = rec
      })
      .catch((err) => {
        if (token === javaToken) javaError = errorMessage(err)
      })
      .finally(() => {
        if (token === javaToken) javaLoading = false
      })
  })

  async function refreshJava() {
    const token = ++javaToken
    javaError = ''
    try {
      javaRec = await api.recommendJava(version)
    } catch (err) {
      javaError = errorMessage(err)
    } finally {
      if (token === javaToken) javaLoading = false
    }
  }

  function openJavaDownload() {
    javaDownloadMajor = javaRec?.requiredMajor ?? 0
    javaDownloadOpen = true
  }

  async function enableJava() {
    const rt = javaRec?.disabledRuntime
    if (!rt) return
    try {
      await api.disableJava(rt.id, false)
      await refreshJava()
    } catch (err) {
      error = errorMessage(err)
    }
  }

  function chooseCore(id: string) {
    core = id
    coreVersion = coreVersions[id]?.options[0] ?? ''
    version = defaultVersions[id] ?? '1.21.4'
    error = ''
  }

  function next() {
    error = ''
    if (step === 3) {
      if (!javaRuntime) {
        error = '请先下载或启用所需 Java'
        return
      }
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
        coreVersion,
        version,
        port: portNumber,
        memoryMB: Number(memory),
        javaPath: javaRuntime?.path,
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

<Dialog bind:open title="新建服务器" width={720}>
  <div class="steps">
    <span class="step" class:active={step >= 1} class:done={step > 1}>核心</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 2} class:done={step > 2}>版本</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 3}>确认</span>
  </div>

  {#if step === 1}
    <div class="core-grid">
      {#each cores as item (item.id)}
        <button
          class="core"
          class:selected={core === item.id}
          onclick={() => chooseCore(item.id)}
          type="button"
        >
          {item.label}
        </button>
      {/each}
    </div>
  {:else if step === 2}
    <div class="form-grid">
      <Select label="Minecraft 版本" bind:value={version} options={versions.map((v) => ({ value: v, label: v }))} />
      {#if coreVersionOptions}
        <Select
          label={coreVersionOptions.label}
          bind:value={coreVersion}
          options={coreVersionOptions.options.map((v) => ({ value: v, label: v }))}
        />
      {/if}
      <Select label="内存上限" bind:value={memory} options={memoryOptions} />
      <TextField label="端口" bind:value={port} inputmode="numeric" />
    </div>
  {:else}
    <div class="form-grid">
      <TextField label="服务器名称" bind:value={name} required />
      <div class="summary">
        <div><span class="muted">核心</span><span>{coreLabel}{coreVersion ? ` ${coreVersion}` : ''}</span></div>
        <div><span class="muted">Minecraft</span><span>{version}</span></div>
        <div>
          <span class="muted">Java</span>
          <span>{javaRuntime ? `${javaRuntime.kind} ${javaRuntime.version}` : `Java ${javaRec?.requiredMajor ?? ''} 未就绪`}</span>
        </div>
        <div><span class="muted">内存</span><span>{Number(memory)} MB</span></div>
        <div><span class="muted">端口</span><span class="mono">{port}</span></div>
        <div><span class="muted">目录</span><span class="mono">servers/&lt;自动生成&gt;</span></div>
      </div>
    </div>
  {/if}

  {#if step >= 2}
    <div class="java-row">
      <span class="java-label">Java</span>
      {#if javaLoading}
        <span class="muted">正在匹配…</span>
      {:else if javaError}
        <span class="java-error">{javaError}</span>
      {:else if javaRuntime}
        <span class="java-value">
          {javaRuntime.kind} {javaRuntime.version}
          <span class="muted">{javaRuntime.managed ? '托管' : '系统'}</span>
        </span>
        <span class="java-path mono" title={javaRuntime.path}>{javaRuntime.path}</span>
      {:else if javaRec?.disabledRuntime}
        <span class="java-missing">Java {javaRec.requiredMajor} 已禁用</span>
        <Button variant="secondary" size="sm" onclick={enableJava}>启用</Button>
      {:else}
        <span class="java-missing">需要 Java {javaRec?.requiredMajor ?? ''}</span>
        <Button variant="secondary" size="sm" onclick={openJavaDownload}>下载 Java</Button>
      {/if}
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
      <Button
        variant="primary"
        loading={submitting}
        disabled={step === 3 && !javaRuntime}
        onclick={next}
      >
        {step === 3 ? '创建服务器' : '下一步'}
      </Button>
    </div>
  {/snippet}
</Dialog>

<JavaDownloadDialog
  bind:open={javaDownloadOpen}
  initialMajor={javaDownloadMajor}
  oninstalled={refreshJava}
/>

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
    height: 52px;
    padding: 0 12px;
    text-align: left;
    font-size: 13.5px;
    font-weight: 500;
    color: var(--text);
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
  .form-grid {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .java-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    margin-top: 14px;
    padding: 10px 12px;
    font-size: 13px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .java-label {
    color: var(--text-2);
  }
  .java-value {
    color: var(--text);
  }
  .java-path {
    color: var(--text-3);
    font-size: 12px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 100%;
  }
  .java-missing {
    color: var(--warning);
  }
  .java-error {
    color: var(--danger);
  }
  .java-row :global(.btn) {
    margin-left: auto;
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
