<script lang="ts">
  import { onMount } from 'svelte';
  import ArchitectureView from './views/ArchitectureView.svelte';
  import InvestigationView from './views/InvestigationView.svelte';
  import FlowsView from './views/FlowsView.svelte';
  import SymbolExplorer from './views/SymbolExplorer.svelte';
  import EvidenceView from './ui/EvidenceView.svelte';
  import EmptyState from './ui/EmptyState.svelte';
  import Annotations from './Annotations.svelte';
  import Exchange from './Exchange.svelte';
  import Button from './ui/Button.svelte';
  import Panel from './ui/Panel.svelte';
  import Notice from './ui/Notice.svelte';
  import ViewNav from './ui/ViewNav.svelte';
  import { request, operation, type Snapshot, type Group, type Dependency, type NodeFact, type EdgeFact, type Membership, type Scan } from './api';
  import type { Selection } from './graph/types';
  import { ArchitectureState } from './state/architecture.svelte';
  import { InvestigationState, FlowState } from './state/investigation.svelte';
  import TextField from './ui/TextField.svelte';
  import { validateRoot } from './validation';
  let snapshots = $state<Snapshot[]>([]), snapshot = $state(''), busy = $state(false), error = $state(''), status = $state(''), rootPath = $state('');
  let tab = $state<'architecture' | 'symbols' | 'investigation' | 'flows' | 'annotations' | 'exchange'>('architecture');
  const views = [
    { id: 'architecture', label: 'Arquitectura' },
    { id: 'symbols', label: 'Mapa de símbolos' },
    { id: 'investigation', label: 'Investigación e impacto' },
    { id: 'flows', label: 'Flujos candidatos' },
    { id: 'exchange', label: 'Comparar y exportar' },
    { id: 'annotations', label: 'Revisiones' }
  ] as const;
  const architecture = new ArchitectureState();
  let overview = $derived(architecture.overview), trail = $derived(architecture.trail);
  let groups = $derived(architecture.groups), deps = $derived(architecture.dependencies), graph = $derived(architecture.graph);
  let members = $state<Membership[]>([]), memberNext = $state(-1), edgeIds = $state<string[]>([]), edgeNext = $state(-1);
  let selectedGroup = $state<Group>(), selectedDep = $state<Dependency>();
  let detail = $state<unknown>(null), detailTitle = $state('Detalle'), focus = $state<NodeFact>();
  let rootError = $state('');
  let symbolFocus = $state(''), selectedEdge = $state<EdgeFact>();
  const investigation = new InvestigationState(), flows = new FlowState();
  let results = $derived(investigation.results), entries = $derived(flows.entries);
  let entryTruncated = $derived(flows.truncated), flow = $derived(flows.flow);
  let scan = $state<Scan>();
  const fail = (e: unknown) => { error = e instanceof Error ? e.message : String(e); };
  async function run(action: () => Promise<void>) {
    if (busy) return;
    busy = true; error = ''; status = '';
    try { await action(); } catch (e) { fail(e); } finally { busy = false; }
  }
  const op = <T,>(name: string, params: Record<string, string | number | boolean> = {}) => operation<T>(snapshot, name, params);
  function resetDetail() {
    selectedGroup = undefined; selectedDep = undefined; members = []; edgeIds = [];
    memberNext = edgeNext = -1; detail = null; focus = undefined; selectedEdge = undefined; detailTitle = 'Detalle';
  }
  async function loadOverview(parent = '', append = false) {
    await architecture.load(snapshot, parent, append);
    if (!append) resetDetail();
  }
  async function refresh(preferred = '') {
    const data = await request<{ snapshots: Snapshot[]; issues: unknown[] }>('snapshots');
    snapshots = data.snapshots ?? [];
    snapshot = snapshots.find(s => s.id === (preferred || snapshot))?.id ?? snapshots[0]?.id ?? '';
    symbolFocus = ''; architecture.reset(); investigation.reset(); flows.reset();
    resetDetail();
    if (snapshot) await loadOverview();
    if (data.issues?.length) status = data.issues.length + ' capturas no se pudieron leer.';
  }
  async function changeSnapshot() {
    symbolFocus = ''; architecture.reset(); investigation.reset(); flows.reset(); resetDetail();
    if (snapshot) await loadOverview();
  }
  async function enter(g: Group) {
    await architecture.enter(snapshot, g); resetDetail();
  }
  async function back(index: number) {
    await architecture.back(snapshot, index); resetDetail();
  }
  async function inspectGroup(g: Group, append = false) {
    const page = await op<{ memberships: Membership[]; nextOffset: number }>('architecture', { depth: 8, group: g.id, limit: 100, offset: append ? memberNext : 0 });
    selectedEdge = undefined; selectedGroup = g; selectedDep = undefined; focus = undefined; detail = null;
    detailTitle = 'Grupo · ' + g.path;
    members = append ? [...members, ...page.memberships] : page.memberships; memberNext = page.nextOffset;
  }
  async function inspectDep(d: Dependency, append = false) {
    const page = await op<{ edgeIds: string[]; nextOffset: number }>('architecture', {
      depth: 8, levels: architecture.depth, parent: overview?.parent ?? '', dependency: d.id, limit: 100, offset: append ? edgeNext : 0
    });
    selectedEdge = undefined; selectedDep = d; selectedGroup = undefined; focus = undefined; detail = d;
    detailTitle = 'Dependencia agregada'; edgeIds = append ? [...edgeIds, ...page.edgeIds] : page.edgeIds; edgeNext = page.nextOffset;
  }
  async function inspectNode(id: string) {
    const n = await op<NodeFact>('node', { id });
    selectedEdge = undefined; focus = n; selectedGroup = undefined; selectedDep = undefined; detailTitle = n.kind + ' · ' + n.name; detail = n;
  }
  async function inspectEdge(id: string) {
    const e = await op<EdgeFact>('edge', { id });
    selectedEdge = e; focus = undefined; selectedGroup = undefined; selectedDep = undefined; detailTitle = e.kind + ' · relación'; detail = e;
  }
  function selectGraph(s: Selection) {
    void run(async () => {
      if (s.kind === 'node') { const g = groups.find(x => x.id === s.id); if (g) { await enter(g); await inspectGroup(g); } }
      else {
        const link = graph.edges.find(e => e.id === s.id && e.kind === 'hierarchy');
        if (link) { const g = groups.find(x => x.id === link.target); if (g) await inspectGroup(g); return; }
        const d = deps.find(x => x.id === s.id); if (d) await inspectDep(d);
      }
    });
  }
  async function investigate(intent: 'locate' | 'investigate' | 'impact', id = '') {
    await investigation.search(snapshot, intent, id);
    tab = 'investigation'; flows.flow = undefined;
  }
  async function loadEntries() {
    await flows.loadEntries(snapshot); tab = 'flows';
  }
  async function loadFlow(id: string) {
    await flows.load(snapshot, id, investigation.depth); tab = 'flows';
  }
  async function reviewsApplied() { architecture.reset(); await loadOverview(); }
  async function startScan() {
    rootError = validateRoot(rootPath);
    if (rootError) return;
    scan = await request<Scan>('scans', { root: rootPath.trim() });
    while (!scan.finished) {
      status = 'Análisis · ' + scan.phase;
      await new Promise(resolve => setTimeout(resolve, 700));
      scan = await request<Scan>('scans/' + encodeURIComponent(scan.id));
    }
    status = 'Análisis · ' + scan.state;
    if (scan.error) throw new Error(scan.error);
    await refresh(scan.snapshotId ?? '');
  }
  async function cancelScan() {
    if (scan && !scan.finished) {
      await request<Scan>('scans/' + encodeURIComponent(scan.id) + '/cancel', {});
      status = 'Cancelación solicitada.';
    }
  }
  function switchTab(next: typeof tab) {
    tab = next;
    if (next === 'symbols' && focus) symbolFocus = focus.id;
    if (next === 'flows' && snapshot && !entries.length) void run(loadEntries);
  }
  onMount(() => { void run(() => refresh()); });
</script>

<a class="skip-link" href="#contenido">Saltar al contenido</a>
<header>
  <div><p class="eyebrow">CODEATLAS · LOCAL</p><h1>Explorador de arquitectura</h1></div>
  <nav aria-label="Información"><a href="/modern/licenses.txt">Licencias</a></nav>
</header>
<main id="contenido" tabindex="-1">
  <section class="toolbar" aria-label="Capturas">
    <label>Captura
      <select value={snapshot} disabled={busy} onchange={e => { snapshot = e.currentTarget.value; void run(changeSnapshot); }}>
        {#if !snapshots.length}<option value="">Sin capturas</option>{/if}
        {#each snapshots as s}<option value={s.id}>{s.rootPath} · {new Date(s.createdAt).toLocaleString()}{s.complete ? '' : ' · parcial'}</option>{/each}
      </select>
    </label>
    <Button disabled={busy} onclick={() => run(async () => { await refresh(); status = 'Capturas actualizadas.'; })}>Actualizar</Button>
    <form onsubmit={e => { e.preventDefault(); void run(startScan); }}>
      <TextField id="project-root" label="Ruta absoluta del proyecto" bind:value={rootPath} error={rootError} placeholder="/ruta/proyecto" disabled={busy} required/>
      <Button type="submit" variant="primary" disabled={busy}>Analizar</Button>
    </form>
    {#if busy && scan && !scan.finished}<Button onclick={() => cancelScan().catch(fail)}>Cancelar análisis</Button>{/if}
  </section>
  <Notice tone="error" message={error}/>
  <Notice message={busy ? 'Cargando… ' + status : status}/>
  {#if snapshot}
    <ViewNav items={[...views]} active={tab} select={switchTab} disabled={busy}/>
    <div class="workspace">
      <Panel {busy}>
        {#if tab === 'architecture'}
          <ArchitectureView {overview} {trail} {groups} {deps} {graph} depth={architecture.depth} {busy} {fail}
            changeDepth={n => { architecture.depth = n; architecture.reset(); void run(() => loadOverview()); }}
            back={index => { void run(() => back(index)); }}
            enter={g => { void run(() => enter(g)); }}
            inspectGroup={g => { void run(() => inspectGroup(g)); }}
            inspectDep={d => { void run(() => inspectDep(d)); }}
            more={() => { void run(() => loadOverview(trail.at(-1)?.id ?? '', true)); }}
            select={selectGraph}/>
        {:else if tab === 'symbols'}
          {#key snapshot}<SymbolExplorer {snapshot} initialFocus={symbolFocus} search={() => switchTab('investigation')}/>{/key}
        {:else if tab === 'investigation'}
          <InvestigationView bind:text={investigation.text} bind:depth={investigation.depth} bind:direction={investigation.direction} bind:probable={investigation.probable} {busy} {focus} {results}
            locate={() => { void run(() => investigate('locate')); }}
            investigate={(intent, id) => { void run(() => investigate(intent, id)); }}
            inspectNode={id => { void run(() => inspectNode(id)); }}
            inspectEdge={id => { void run(() => inspectEdge(id)); }}/>
        {:else if tab === 'exchange'}
          <Exchange {snapshots} {snapshot}/>
        {:else if tab === 'annotations'}
          {#key snapshot}<Annotations {snapshot} {focus} applied={reviewsApplied}/>{/key}
        {:else}
          <FlowsView {busy} {entries} {entryTruncated} {flow}
            loadEntries={() => { void run(loadEntries); }}
            loadFlow={id => { void run(() => loadFlow(id)); }}
            inspectNode={id => { void run(() => inspectNode(id)); }}
            inspectEdge={id => { void run(() => inspectEdge(id)); }}/>
        {/if}
      </Panel>
      <Panel as="aside" label="Detalle y evidencia">
        <h2 aria-live="polite" aria-atomic="true">{detailTitle}</h2>
        {#if selectedGroup}
          <Button disabled={busy} onclick={() => run(() => investigate('impact', selectedGroup!.id))}>Impacto del grupo</Button>
          <ul class="items">{#each members as m}<li><Button disabled={busy} onclick={() => run(() => inspectNode(m.nodeId))}>{m.path || m.nodeId}</Button></li>{/each}</ul>
          {#if memberNext >= 0}<Button disabled={busy} onclick={() => run(() => inspectGroup(selectedGroup!, true))}>Más miembros</Button>{/if}
        {:else if selectedDep}
          <ul class="items">{#each edgeIds as id}<li><Button disabled={busy} onclick={() => run(() => inspectEdge(id))}>Ver evidencia de relación</Button></li>{/each}</ul>
          {#if edgeNext >= 0}<Button disabled={busy} onclick={() => run(() => inspectDep(selectedDep!, true))}>Más relaciones</Button>{/if}
        {:else if detail}
          {#if selectedEdge}<EvidenceView edge={selectedEdge}/>{:else}<pre>{JSON.stringify(detail, null, 2)}</pre>{/if}
          {#if focus}
            <Button disabled={busy} onclick={() => switchTab('symbols')}>Explorar símbolo</Button>
            <Button disabled={busy} onclick={() => run(() => investigate('investigate', focus!.id))}>Investigar símbolo</Button>
            <Button disabled={busy} onclick={() => run(() => investigate('impact', focus!.id))}>Impacto</Button>
            <Button disabled={busy} onclick={() => run(() => loadFlow(focus!.id))}>Flujo candidato</Button>
          {/if}
        {:else}<p>Selecciona un grupo, una dependencia o un símbolo para consultar su procedencia.</p>{/if}
      </Panel>
    </div>
  {:else}<EmptyState title="Sin captura seleccionada" description="Analiza un proyecto o selecciona una captura existente para comenzar."/>{/if}
</main>
