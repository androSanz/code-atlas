<script lang="ts">
  import { onMount } from 'svelte';
  import GraphView from './GraphView.svelte';
  import Annotations from './Annotations.svelte';
  import Exchange from './Exchange.svelte';
  import { request, operation, type Snapshot, type Overview, type Group, type Dependency, type NodeFact, type EdgeFact, type Membership, type Investigation, type Flow, type Scan } from './api';
  import type { GraphData, Selection } from './graph/types';
  import { projectGroups } from './graph/project';
  let snapshots = $state<Snapshot[]>([]), snapshot = $state(''), busy = $state(false), error = $state(''), status = $state(''), rootPath = $state('');
  let tab = $state<'architecture' | 'investigation' | 'flows' | 'annotations' | 'exchange'>('architecture');
  let overview = $state<Overview>(), trail = $state<Group[]>([]), groups = $state<Group[]>([]), deps = $state<Dependency[]>([]);
  let members = $state<Membership[]>([]), memberNext = $state(-1), edgeIds = $state<string[]>([]), edgeNext = $state(-1);
  let selectedGroup = $state<Group>(), selectedDep = $state<Dependency>();
  let detail = $state<unknown>(null), detailTitle = $state('Detalle'), focus = $state<NodeFact>();
  let architectureDepth = $state(2);
  let text = $state(''), depth = $state(2), direction = $state('in'), probable = $state(false);
  let results = $state<Investigation>(), entries = $state<{ node: NodeFact; reason: string }[]>([]), entryTruncated = $state(false), flow = $state<Flow>();
  let graph = $state<GraphData>({ nodes: [], edges: [] });
  let graphView = $state<{ fit: () => void }>();
  let scan = $state<Scan>();
  const fail = (e: unknown) => { error = e instanceof Error ? e.message : String(e); };
  async function run(action: () => Promise<void>) {
    if (busy) return;
    busy = true; error = '';
    try { await action(); } catch (e) { fail(e); } finally { busy = false; }
  }
  const op = <T,>(name: string, params: Record<string, string | number | boolean> = {}) => operation<T>(snapshot, name, params);
  function resetDetail() {
    selectedGroup = undefined; selectedDep = undefined; members = []; edgeIds = [];
    memberNext = edgeNext = -1; detail = null; focus = undefined; detailTitle = 'Detalle';
  }
  function makeGraph() { graph = projectGroups(groups, deps); }
  async function loadOverview(parent = '', append = false) {
    const page = await op<Overview>('architecture', {
      depth: architectureDepth, parent, limit: 100,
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
    trail = []; overview = undefined; groups = []; deps = []; results = undefined; flow = undefined; entries = [];
    resetDetail(); makeGraph();
    if (snapshot) await loadOverview();
    if (data.issues?.length) status = data.issues.length + ' capturas no se pudieron leer.';
  }
  async function changeSnapshot() {
    trail = []; results = undefined; flow = undefined; entries = []; resetDetail();
    if (snapshot) await loadOverview();
  }
  async function enter(g: Group) {
    if (g.id === overview?.parent) return;
    await loadOverview(g.id); trail = [...trail, g];
  }
  async function back(index: number) {
    const next = trail.slice(0, index);
    await loadOverview(next.at(-1)?.id ?? ''); trail = next;
  }
  async function inspectGroup(g: Group, append = false) {
    const page = await op<{ memberships: Membership[]; nextOffset: number }>('architecture', { depth: architectureDepth, group: g.id, limit: 100, offset: append ? memberNext : 0 });
    selectedGroup = g; selectedDep = undefined; focus = undefined; detail = null;
    detailTitle = 'Grupo · ' + g.path;
    members = append ? [...members, ...page.memberships] : page.memberships; memberNext = page.nextOffset;
  }
  async function inspectDep(d: Dependency, append = false) {
    const page = await op<{ edgeIds: string[]; nextOffset: number }>('architecture', {
      depth: architectureDepth, parent: overview?.parent ?? '', dependency: d.id, limit: 100, offset: append ? edgeNext : 0
    });
    selectedDep = d; selectedGroup = undefined; focus = undefined; detail = d;
    detailTitle = 'Dependencia agregada'; edgeIds = append ? [...edgeIds, ...page.edgeIds] : page.edgeIds; edgeNext = page.nextOffset;
  }
  async function inspectNode(id: string) {
    const n = await op<NodeFact>('node', { id });
    focus = n; selectedGroup = undefined; selectedDep = undefined; detailTitle = n.kind + ' · ' + n.name; detail = n;
  }
  async function inspectEdge(id: string) {
    const e = await op<EdgeFact>('edge', { id });
    focus = undefined; selectedGroup = undefined; selectedDep = undefined; detailTitle = e.kind + ' · relación'; detail = e;
  }
  function selectGraph(s: Selection) {
    void run(async () => {
      if (s.kind === 'node') { const g = groups.find(x => x.id === s.id); if (g) await inspectGroup(g); }
      else { const d = deps.find(x => x.id === s.id); if (d) await inspectDep(d); }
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
    if (scan && !scan.finished) await request<Scan>('scans/' + encodeURIComponent(scan.id) + '/cancel', {});
  }
  function switchTab(next: typeof tab) {
    tab = next;
    if (next === 'flows' && snapshot && !entries.length) void run(loadEntries);
  }
  onMount(() => { void run(() => refresh()); });
</script>

<header>
  <div><p class="eyebrow">CODEATLAS · LOCAL</p><h1>Explorador de arquitectura</h1></div>
  <nav><a href="/modern/licenses.txt">Licencias</a></nav>
</header>
<main>
  <section class="toolbar" aria-label="Capturas">
    <label>Captura
      <select value={snapshot} disabled={busy} onchange={e => { snapshot = e.currentTarget.value; void run(changeSnapshot); }}>
        {#if !snapshots.length}<option value="">Sin capturas</option>{/if}
        {#each snapshots as s}<option value={s.id}>{s.rootPath} · {new Date(s.createdAt).toLocaleString()}{s.complete ? '' : ' · parcial'}</option>{/each}
      </select>
    </label>
    <button disabled={busy} onclick={() => run(() => refresh())}>Actualizar</button>
    <form onsubmit={e => { e.preventDefault(); void run(startScan); }}>
      <label>Ruta absoluta del proyecto <input bind:value={rootPath} required placeholder="/ruta/proyecto" disabled={busy}></label>
      <button disabled={busy}>Analizar</button>
    </form>
    {#if busy && scan && !scan.finished}<button onclick={() => cancelScan().catch(fail)}>Cancelar análisis</button>{/if}
  </section>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <p class="status" role="status" aria-live="polite">{busy ? 'Cargando… ' : ''}{status}</p>
  {#if snapshot}
    <nav class="tabs" aria-label="Vistas">
      <button class={tab === 'architecture' ? 'active' : ''} aria-current={tab === 'architecture' ? 'page' : undefined} disabled={busy} onclick={() => switchTab('architecture')}>Arquitectura</button>
      <button class={tab === 'investigation' ? 'active' : ''} aria-current={tab === 'investigation' ? 'page' : undefined} disabled={busy} onclick={() => switchTab('investigation')}>Investigación e impacto</button>
      <button class={tab === 'flows' ? 'active' : ''} aria-current={tab === 'flows' ? 'page' : undefined} disabled={busy} onclick={() => switchTab('flows')}>Flujos candidatos</button>
      <button class={tab === 'exchange' ? 'active' : ''} aria-current={tab === 'exchange' ? 'page' : undefined} disabled={busy} onclick={() => switchTab('exchange')}>Comparar y exportar</button>
      <button class={tab === 'annotations' ? 'active' : ''} aria-current={tab === 'annotations' ? 'page' : undefined} disabled={busy} onclick={() => switchTab('annotations')}>Revisiones</button>
    </nav>
    <div class="workspace">
      <section class="panel">
        {#if tab === 'architecture'}
          <h2>Arquitectura</h2>
          <label>Profundidad estructural
            <select value={architectureDepth} disabled={busy} onchange={e => {
              architectureDepth = Number(e.currentTarget.value); trail = []; void run(() => loadOverview());
            }}>
              {#each [1,2,3,4,5,6,7,8] as n}<option value={n}>{n}</option>{/each}
            </select>
          </label>
          <nav class="crumbs" aria-label="Ruta de grupos">
            <button disabled={busy} onclick={() => run(() => back(0))}>Raíz</button>
            {#each trail as g, i}<span>/</span><button disabled={busy} onclick={() => run(() => back(i + 1))}>{g.name}</button>{/each}
          </nav>
          {#if overview}
            <p class="note">{overview.complete ? 'Proyección estructural' : 'Captura parcial'} · {overview.cycles.length} ciclos · {overview.unresolved.length} referencias sin resolver{overview.truncated ? ' · proyección truncada' : ''}</p>
            <div class="graph-area">
              {#if graph.nodes.length}
                <GraphView bind:this={graphView} data={graph} select={selectGraph} {fail}/>
                <button onclick={() => graphView?.fit()}>Ajustar grafo</button>
              {:else}<p>No hay grupos en esta vista.</p>{/if}
            </div>
            <h3>Grupos</h3>
            <ul class="items">
              {#each groups as g}
                <li><button disabled={busy} onclick={() => run(() => inspectGroup(g))}>{g.path || g.name} · {g.directMembers} miembros</button>
                  {#if g.children && g.id !== overview.parent}<button disabled={busy} onclick={() => run(() => enter(g))}>Entrar</button>{/if}</li>
              {/each}
            </ul>
            <h3>Dependencias agregadas</h3>
            <ul class="items">
              {#each deps as d}
                <li><button disabled={busy} onclick={() => run(() => inspectDep(d))}>{groups.find(g => g.id === d.source)?.name ?? d.source} → {groups.find(g => g.id === d.target)?.name ?? d.target} · {Object.values(d.counts).reduce((a,b) => a+b, 0)}</button></li>
              {/each}
            </ul>
            {#if overview.nextGroupOffset >= 0 || overview.nextDependencyOffset >= 0}
              <button disabled={busy} onclick={() => run(() => loadOverview(trail.at(-1)?.id ?? '', true))}>Cargar más grupos y dependencias</button>
            {/if}
          {/if}
        {:else if tab === 'investigation'}
          <h2>Investigación e impacto</h2>
          <p class="note">Las rutas expresan dependencias estáticas potenciales. Las referencias dinámicas pueden faltar.</p>
          <form onsubmit={e => { e.preventDefault(); void run(() => investigate('locate')); }}>
            <label>Nombre o ruta <input bind:value={text} required></label>
            <button disabled={busy}>Localizar</button>
          </form>
          <div class="controls">
            <label>Profundidad <input type="number" min="0" max="20" bind:value={depth}></label>
            <label>Dirección <select bind:value={direction}><option value="in">Entrante</option><option value="out">Saliente</option><option value="both">Ambas</option></select></label>
            <label><input type="checkbox" bind:checked={probable}> Incluir probables</label>
          </div>
          {#if focus}
            <p>Foco: {focus.name}</p>
            <button disabled={busy} onclick={() => run(() => investigate('investigate', focus!.id))}>Investigar</button>
            <button disabled={busy} onclick={() => run(() => investigate('impact', focus!.id))}>Calcular impacto</button>
          {/if}
          {#if results}
            <p class="note">{results.warning}{results.truncated ? ' · resultados truncados' : ''}{!results.complete ? ' · captura parcial' : ''}</p>
            <ul class="items">
              {#each results.results as r}
                <li><button disabled={busy} onclick={() => run(() => inspectNode(r.node.id))}>{r.node.name} · {r.node.path ?? ''}</button>
                  <small>{r.reason} · {r.confidence} · profundidad {r.depth}</small>
                  {#each r.path ?? [] as id}<button disabled={busy} onclick={() => run(() => inspectEdge(id))}>Ver relación</button>{/each}</li>
              {/each}
            </ul>
          {/if}
        {:else if tab === 'exchange'}
          <Exchange {snapshots} {snapshot}/>
        {:else if tab === 'annotations'}
          {#key snapshot}<Annotations {snapshot} {focus} applied={reviewsApplied}/>{/key}
        {:else}
          <h2>Flujos candidatos</h2>
          <p class="note">Las llamadas son relaciones estáticas posibles. Su orden no representa ejecución.</p>
          <button disabled={busy} onclick={() => run(loadEntries)}>Buscar entradas</button>
          {#if entryTruncated}<p>Lista de entradas truncada.</p>{/if}
          <ul class="items">
            {#each entries as e}<li><button disabled={busy} onclick={() => run(() => loadFlow(e.node.id))}>{e.node.name} · {e.node.path ?? ''}</button><small>{e.reason}</small></li>{/each}
          </ul>
          {#if flow}
            <h3>Candidato seleccionado</h3><p>{flow.warning}{flow.truncated ? ' · truncado' : ''}</p>
            {#if flow.branches?.length}
              <h3>Contextos y ramas léxicas</h3>
              <ul>{#each flow.branches as branch}<li>{branch.context.kind} · {branch.path}:{branch.context.range.startLine}
                {#each branch.edgeIds as id}<button disabled={busy} onclick={() => run(() => inspectEdge(id))}>Ver relación</button>{/each}
              </li>{/each}</ul>
            {/if}
            {#if flow.operations?.length}
              <h3>Operaciones candidatas</h3>
              <ul>{#each flow.operations as operation}<li>{operation.kind} · {operation.reason}
                <button disabled={busy} onclick={() => run(() => inspectEdge(operation.edgeId))}>Ver evidencia</button></li>{/each}</ul>
            {/if}
            <ul class="items">
              {#each flow.nodes as n}<li><button disabled={busy} onclick={() => run(() => inspectNode(n.id))}>{n.name} · {n.path ?? ''}</button></li>{/each}
              {#each [...flow.edges, ...flow.unresolved] as e}<li><button disabled={busy} onclick={() => run(() => inspectEdge(e.id))}>{e.kind} · {e.resolution} · {e.confidence}</button></li>{/each}
            </ul>
          {/if}
        {/if}
      </section>
      <aside class="panel" aria-label="Detalle y evidencia">
        <h2>{detailTitle}</h2>
        {#if selectedGroup}
          <button disabled={busy} onclick={() => run(() => investigate('impact', selectedGroup!.id))}>Impacto del grupo</button>
          <ul class="items">{#each members as m}<li><button disabled={busy} onclick={() => run(() => inspectNode(m.nodeId))}>{m.path || m.nodeId}</button></li>{/each}</ul>
          {#if memberNext >= 0}<button disabled={busy} onclick={() => run(() => inspectGroup(selectedGroup!, true))}>Más miembros</button>{/if}
        {:else if selectedDep}
          <ul class="items">{#each edgeIds as id}<li><button disabled={busy} onclick={() => run(() => inspectEdge(id))}>Ver evidencia de relación</button></li>{/each}</ul>
          {#if edgeNext >= 0}<button disabled={busy} onclick={() => run(() => inspectDep(selectedDep!, true))}>Más relaciones</button>{/if}
        {:else if detail}
          <pre>{JSON.stringify(detail, null, 2)}</pre>
          {#if focus}
            <button disabled={busy} onclick={() => run(() => investigate('investigate', focus!.id))}>Investigar símbolo</button>
            <button disabled={busy} onclick={() => run(() => investigate('impact', focus!.id))}>Impacto</button>
            <button disabled={busy} onclick={() => run(() => loadFlow(focus!.id))}>Flujo candidato</button>
          {/if}
        {:else}<p>Selecciona un grupo, una dependencia o un símbolo para consultar su procedencia.</p>{/if}
      </aside>
    </div>
  {:else}<p>Analiza un proyecto o selecciona una captura existente para comenzar.</p>{/if}
</main>
