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
  import { request, operation, type Snapshot, type Overview, type Group, type Dependency, type NodeFact, type EdgeFact, type Membership, type Investigation, type Flow, type Scan } from './api';
  import type { GraphData, Selection } from './graph/types';
  import { projectGroups } from './graph/project';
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
  let overview = $state<Overview>(), trail = $state<Group[]>([]), groups = $state<Group[]>([]), deps = $state<Dependency[]>([]);
  let members = $state<Membership[]>([]), memberNext = $state(-1), edgeIds = $state<string[]>([]), edgeNext = $state(-1);
  let selectedGroup = $state<Group>(), selectedDep = $state<Dependency>();
  let detail = $state<unknown>(null), detailTitle = $state('Detalle'), focus = $state<NodeFact>();
  let architectureDepth = $state(2), symbolFocus = $state(''), selectedEdge = $state<EdgeFact>();
  let text = $state(''), depth = $state(2), direction = $state('in'), probable = $state(false);
  let results = $state<Investigation>(), entries = $state<{ node: NodeFact; reason: string }[]>([]), entryTruncated = $state(false), flow = $state<Flow>();
  let graph = $state<GraphData>({ nodes: [], edges: [] });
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
  function makeGraph() { graph = projectGroups(groups, deps); }
  async function loadOverview(parent = '', append = false) {
    const page = await op<Overview>('architecture', {
      depth: 8, levels: architectureDepth, parent, limit: 100,
      offset: append ? (overview!.nextGroupOffset < 0 ? 2147483647 : overview!.nextGroupOffset) : 0,
      dependencyOffset: append ? (overview!.nextDependencyOffset < 0 ? 2147483647 : overview!.nextDependencyOffset) : 0
    });
    groups = append ? [...groups, ...page.groups] : page.groups;
    deps = append ? [...deps, ...page.dependencies] : page.dependencies;
    overview = page; makeGraph();
    if (!append) resetDetail();
  }
  async function refresh(preferred = '') {
    const data = await request<{ snapshots: Snapshot[]; issues: unknown[] }>('snapshots');
    snapshots = data.snapshots ?? [];
    snapshot = snapshots.find(s => s.id === (preferred || snapshot))?.id ?? snapshots[0]?.id ?? '';
    symbolFocus = ''; trail = []; overview = undefined; groups = []; deps = []; results = undefined; flow = undefined; entries = [];
    resetDetail(); makeGraph();
    if (snapshot) await loadOverview();
    if (data.issues?.length) status = data.issues.length + ' capturas no se pudieron leer.';
  }
  async function changeSnapshot() {
    symbolFocus = ''; trail = []; results = undefined; flow = undefined; entries = []; resetDetail();
    if (snapshot) await loadOverview();
  }
  async function enter(g: Group) {
    if (g.id === overview?.parent) return;
    // A depth-expanded view can expose grandchildren directly. Preserve the
    // intermediate breadcrumbs when entering one of them.
    const path: Group[] = [g];
    const seen = new Set([g.id]);
    let parent = g.parent;
    while (parent && parent !== overview?.parent && !seen.has(parent)) {
      const ancestor = groups.find(item => item.id === parent);
      if (!ancestor) break;
      path.unshift(ancestor); seen.add(ancestor.id); parent = ancestor.parent;
    }
    await loadOverview(g.id); trail = [...trail, ...path];
  }
  async function back(index: number) {
    const next = trail.slice(0, index);
    await loadOverview(next.at(-1)?.id ?? ''); trail = next;
  }
  async function inspectGroup(g: Group, append = false) {
    const page = await op<{ memberships: Membership[]; nextOffset: number }>('architecture', { depth: 8, group: g.id, limit: 100, offset: append ? memberNext : 0 });
    selectedEdge = undefined; selectedGroup = g; selectedDep = undefined; focus = undefined; detail = null;
    detailTitle = 'Grupo · ' + g.path;
    members = append ? [...members, ...page.memberships] : page.memberships; memberNext = page.nextOffset;
  }
  async function inspectDep(d: Dependency, append = false) {
    const page = await op<{ edgeIds: string[]; nextOffset: number }>('architecture', {
      depth: 8, levels: architectureDepth, parent: overview?.parent ?? '', dependency: d.id, limit: 100, offset: append ? edgeNext : 0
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
    results = await op<Investigation>('investigation', { intent, focus: id, text: intent === 'locate' ? text : '', direction, depth, limit: 100, probable });
    tab = 'investigation'; flow = undefined;
  }
  async function loadEntries() {
    const data = await op<{ entries: typeof entries; truncated: boolean }>('flow', { entries: true, limit: 100 });
    entries = data.entries; entryTruncated = data.truncated; flow = undefined; tab = 'flows';
  }
  async function loadFlow(id: string) {
    flow = await op<Flow>('flow', { entry: id, depth: Math.min(depth, 20), limit: 100 }); tab = 'flows';
  }
  async function reviewsApplied() { trail = []; await loadOverview(); }
  async function startScan() {
    scan = await request<Scan>('scans', { root: rootPath });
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
      <label>Ruta absoluta del proyecto <input bind:value={rootPath} required placeholder="/ruta/proyecto" disabled={busy}></label>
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
          <ArchitectureView {overview} {trail} {groups} {deps} {graph} depth={architectureDepth} {busy} {fail}
            changeDepth={n => { architectureDepth = n; trail = []; void run(() => loadOverview()); }}
            back={index => { void run(() => back(index)); }}
            enter={g => { void run(() => enter(g)); }}
            inspectGroup={g => { void run(() => inspectGroup(g)); }}
            inspectDep={d => { void run(() => inspectDep(d)); }}
            more={() => { void run(() => loadOverview(trail.at(-1)?.id ?? '', true)); }}
            select={selectGraph}/>
        {:else if tab === 'symbols'}
          {#key snapshot}<SymbolExplorer {snapshot} initialFocus={symbolFocus} search={() => switchTab('investigation')}/>{/key}
        {:else if tab === 'investigation'}
          <InvestigationView bind:text bind:depth bind:direction bind:probable {busy} {focus} {results}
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
