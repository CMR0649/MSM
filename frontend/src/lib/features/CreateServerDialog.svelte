<script lang="ts">
  import { onMount } from 'svelte'
  import Dialog from '$lib/components/Dialog.svelte'
  import JavaDownloadDialog from '$lib/features/JavaDownloadDialog.svelte'
  import Button from '$lib/components/Button.svelte'
  import Icon from '$lib/components/Icon.svelte'
  import TextField from '$lib/components/TextField.svelte'
  import Select from '$lib/components/Select.svelte'
  import Toggle from '$lib/components/Toggle.svelte'
  import { api } from '$lib/api/client'
  import { errorMessage } from '$lib/format'
  import { toast } from '$lib/stores/toast.svelte'
  import { app } from '$lib/stores/app.svelte'
  import type { JavaRecommendation, Server, WsEvent } from '$lib/api/types'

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
  let version = $state('')
  let coreVersion = $state('')
  let mcVersions = $state<string[]>([])
  let loaderVersions = $state<string[]>([])
  let versionsLoading = $state(false)
  let loadersLoading = $state(false)
  let versionsError = $state('')
  let name = $state('')
  let port = $state('25569')
  let memory = $state('4096')
  let acceptEula = $state(false)
  let submitting = $state(false)
  let error = $state('')
  let javaRec = $state<JavaRecommendation | null>(null)
  let javaLoading = $state(false)
  let javaError = $state('')
  let javaDownloadOpen = $state(false)
  let javaDownloadMajor = $state(0)
  let installId = $state('')
  let installLines = $state<string[]>([])
  let installDone = $state(false)
  let installError = $state('')
  let installLog = $state<HTMLPreElement | null>(null)
  let installController: AbortController | null = null
  let installCanceled = false
  let javaToken = 0
  let mcToken = 0
  let loaderToken = 0

  const coreLabel = $derived(cores.find((item) => item.id === core)?.label ?? core)
  const needsLoader = $derived(!['Vanilla', 'Snapshot', 'Spigot'].includes(core))
  const javaRuntime = $derived(javaRec?.runtime ?? null)

  onMount(() =>
    app.onEvent((event: WsEvent) => {
      if (event.type !== 'install') return
      const data = event.data as { installId?: string; line?: string }
      if (!data || data.installId !== installId || !data.line) return
      installLines = [...installLines, data.line].slice(-500)
    }),
  )

  $effect(() => {
    void installLines
    if (!installLog) return
    requestAnimationFrame(() => {
      if (installLog) installLog.scrollTop = installLog.scrollHeight
    })
  })

  $effect(() => {
    if (!open) return
    step = 1
    core = 'Paper'
    version = ''
    coreVersion = ''
    name = ''
    port = '25569'
    memory = '4096'
    acceptEula = false
    error = ''
    javaRec = null
    javaError = ''
    installLines = []
    installDone = false
    installError = ''
    installCanceled = false
    installController = null
  })

  // Minecraft versions always come from the manifest of the selected source.
  $effect(() => {
    if (!open) return
    const kind = core === 'Snapshot' ? 'snapshot' : 'release'
    const token = ++mcToken
    versionsLoading = true
    versionsError = ''
    version = ''
    coreVersion = ''
    loaderVersions = []
    api.minecraftVersions(kind)
      .then((res) => {
        if (token === mcToken) mcVersions = res.versions
      })
      .catch((err) => {
        if (token === mcToken) versionsError = errorMessage(err)
      })
      .finally(() => {
        if (token === mcToken) versionsLoading = false
      })
  })

  // Loader/build versions are fetched only after a Minecraft version is picked.
  $effect(() => {
    if (!open) return
    const mc = version
    const selected = core
    const token = ++loaderToken
    coreVersion = ''
    loaderVersions = []
    if (!mc || !needsLoader) {
      loadersLoading = false
      return
    }
    loadersLoading = true
    versionsError = ''
    api.coreVersions(selected, mc)
      .then((res) => {
        if (token === loaderToken) loaderVersions = res.versions
      })
      .catch((err) => {
        if (token === loaderToken) versionsError = errorMessage(err)
      })
      .finally(() => {
        if (token === loaderToken) loadersLoading = false
      })
  })

  $effect(() => {
    if (!open || !version) {
      javaRec = null
      javaLoading = false
      return
    }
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

  function beforeClose() {
    if (step === 4 && submitting) {
      cancelInstall()
    }
    return true
  }

  function cancelInstall() {
    if (!submitting) return
    installCanceled = true
    installController?.abort()
    installController = null
    submitting = false
    const id = installId
    if (id) void api.cancelInstall(id).catch(() => {})
    toast.success('安装已取消')
  }

  function chooseCore(id: string) {
    core = id
    error = ''
  }

  function next() {
    error = ''
    if (step === 1) {
      step = 2
      return
    }
    if (step === 2) {
      if (!version) {
        error = '请选择 Minecraft 版本'
        return
      }
      if (needsLoader && !coreVersion) {
        error = '请选择核心版本'
        return
      }
      step = 3
      return
    }
    if (!javaRuntime) {
      error = '请先下载或启用所需 Java'
      return
    }
    void submit()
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
    if (!version) {
      error = '请选择 Minecraft 版本'
      return
    }
    if (needsLoader && !coreVersion) {
      error = '请选择核心版本'
      return
    }
    if (!acceptEula) {
      error = '请先接受 Minecraft EULA'
      return
    }
    const portNumber = Number(port)
    if (!Number.isInteger(portNumber) || portNumber < 1 || portNumber > 65535) {
      error = '端口需要在 1–65535 之间'
      return
    }
    installLines = []
    installDone = false
    installError = ''
    installId = typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : `${Date.now()}-${Math.random()}`
    step = 4
    submitting = true
    installCanceled = false
    const controller = new AbortController()
    installController = controller
    try {
      const server = await api.createServer({
        name: name.trim(),
        core,
        coreVersion,
        version,
        port: portNumber,
        memoryMB: Number(memory),
        javaPath: javaRuntime?.path,
        acceptEula,
        installId,
      }, controller.signal)
      if (installCanceled) return
      oncreated?.(server)
      installDone = true
    } catch (err) {
      if (installCanceled || controller.signal.aborted) return
      installError = errorMessage(err)
      toast.error(installError)
    } finally {
      if (installController === controller) {
        installController = null
        submitting = false
      }
    }
  }
</script>

<Dialog
  bind:open
  title="新建服务器"
  width={720}
  closeOnBackdrop={step !== 4}
  onbeforeclose={beforeClose}
>
  <div class="steps">
    <span class="step" class:active={step >= 1} class:done={step > 1}>核心</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 2} class:done={step > 2}>版本</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 3} class:done={step > 3}>确认</span>
    <span class="line"></span>
    <span class="step" class:active={step >= 4}>安装</span>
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
      <Select
        label="Minecraft 版本"
        bind:value={version}
        disabled={versionsLoading}
        options={[
          { value: '', label: versionsLoading ? '加载中…' : '请选择' },
          ...mcVersions.map((v) => ({ value: v, label: v })),
        ]}
      />
      {#if needsLoader}
        <Select
          label={core === 'Forge' || core === 'NeoForge' ? '加载器版本' : '核心版本'}
          bind:value={coreVersion}
          disabled={!version || loadersLoading}
          options={[
            { value: '', label: loadersLoading ? '加载中…' : '请选择' },
            ...loaderVersions.map((v) => ({
              value: v,
              label: core === 'Paper' || core === 'Purpur' ? `Build ${v}` : v,
            })),
          ]}
        />
      {/if}
      <Select label="内存上限" bind:value={memory} options={memoryOptions} />
      <TextField label="端口" bind:value={port} inputmode="numeric" />
      {#if versionsError}<div class="error"><Icon name="error" size={15} />{versionsError}</div>{/if}
    </div>
  {:else if step === 3}
    <div class="form-grid">
      <TextField label="服务器名称" bind:value={name} required />
      <Toggle label="我接受 Minecraft EULA" bind:checked={acceptEula} />
      <div class="summary">
        <div><span class="muted">核心</span><span>{coreLabel}</span></div>
        <div><span class="muted">Minecraft</span><span>{version}</span></div>
        {#if needsLoader}
          <div><span class="muted">{core === 'Paper' || core === 'Purpur' ? '构建号' : '加载器'}</span><span>{coreVersion}</span></div>
        {/if}
        <div>
          <span class="muted">Java</span>
          <span>{javaRuntime ? `${javaRuntime.kind} ${javaRuntime.version}` : `Java ${javaRec?.requiredMajor ?? ''} 未就绪`}</span>
        </div>
        <div><span class="muted">内存</span><span>{Number(memory)} MB</span></div>
        <div><span class="muted">端口</span><span class="mono">{port}</span></div>
        <div><span class="muted">目录</span><span class="mono">servers/&lt;自动生成&gt;</span></div>
      </div>
    </div>
  {:else}
    <div class="install-view">
      <div class="install-title">
        {#if installDone}
          安装完成
        {:else if installError}
          安装失败
        {:else}
          正在安装服务器…
        {/if}
      </div>
      <pre bind:this={installLog} class="install-log">{installLines.join('\n') || '等待安装输出…'}</pre>
      {#if installError}<div class="error"><Icon name="error" size={15} />{installError}</div>{/if}
    </div>
  {/if}

  {#if step >= 2 && step < 4}
    <div class="java-row">
      <span class="java-label">Java</span>
      {#if !version}
        <span class="muted">选择 Minecraft 版本后匹配</span>
      {:else if javaLoading}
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
      {#if step < 4}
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
          {step === 3 ? '开始安装' : '下一步'}
        </Button>
      {:else if submitting}
        <Button variant="secondary" onclick={() => { cancelInstall(); open = false }}>取消安装</Button>
        <div class="spacer"></div>
        <Button variant="primary" loading disabled>安装中</Button>
      {:else}
        <div class="spacer"></div>
        <Button
          variant="primary"
          disabled={!installDone && !installError}
          onclick={() => (open = false)}
        >
          {installDone ? '完成' : '关闭'}
        </Button>
      {/if}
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
  .install-view {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .install-title {
    font-size: 14px;
    font-weight: 500;
  }
  .install-log {
    margin: 0;
    height: 360px;
    overflow: auto;
    padding: 12px;
    background: #141414;
    color: #d6d6d6;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.55;
    white-space: pre-wrap;
    word-break: break-word;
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
