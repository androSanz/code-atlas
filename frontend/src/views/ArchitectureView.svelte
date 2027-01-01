<script lang="ts">
  import GraphView from '../GraphView.svelte';
  import Button from '../ui/Button.svelte';
  import EmptyState from '../ui/EmptyState.svelte';
  import type { Overview, Group, Dependency } from '../api';
  import type { GraphData, Selection } from '../graph/types';
  let { overview, trail, groups, deps, graph, depth, busy, changeDepth, back, enter,
    inspectGroup, inspectDep, more, select, fail }: {
    overview?: Overview; trail: Group[]; groups: Group[]; deps: Dependency[]; graph: GraphData;
    depth: number; busy: boolean; changeDepth: (depth: number) => void;
    back: (index: number) => void; enter: (group: Group) => void;
    inspectGroup: (group: Group) => void; inspectDep: (dep: Dependency) => void;
    more: () => void; select: (selection: Selection) => void; fail: (error: unknown) => void;
  } = $props();
  let graphView = $state<{ fit: () => void }>();
</script>

<h2>Arquitectura</h2>
<label>Niveles de profundidad
  <select value={depth} disabled={busy} onchange={e => changeDepth(Number(e.currentTarget.value))}>
    {#each [1,2,3,4,5,6,7,8] as n}<option value={n}>{n}</option>{/each}
  </select>
</label>
<nav class="crumbs" aria-label="Ruta de grupos">
  <Button disabled={busy} onclick={() => back(0)}>Raíz</Button>
  {#each trail as g, i}<span aria-hidden="true">/</span><Button disabled={busy} onclick={() => back(i + 1)}>{g.name}</Button>{/each}
</nav>
{#if overview}
  <p class="note">{overview.complete ? 'Proyección estructural' : 'Captura parcial'} · {overview.cycles.length} ciclos · {overview.unresolved.length} referencias sin resolver{overview.truncated ? ' · proyección truncada' : ''}</p>
  <p class="note">Las líneas discontinuas indican jerarquía. Las flechas continuas indican dependencias.</p>
  <div class="graph-area">
    {#if graph.nodes.length}
      <GraphView bind:this={graphView} data={graph} {select} {fail}/>
      <Button onclick={() => graphView?.fit()}>Ajustar grafo</Button>
    {:else}<EmptyState title="Sin grupos en esta vista" description="Vuelve a la raíz o ajusta la profundidad estructural."/>{/if}
  </div>
  <h3>Grupos</h3>
  <ul class="items">
    {#each groups as g (g.id)}
      <li><Button disabled={busy} onclick={() => inspectGroup(g)}>{g.path || g.name} · {g.directMembers} miembros</Button>
        {#if g.children && g.id !== overview.parent}<Button disabled={busy} onclick={() => enter(g)}>Entrar</Button>{/if}</li>
    {/each}
  </ul>
  <h3>Dependencias agregadas</h3>
  <ul class="items">
    {#each deps as d (d.id)}
      <li><Button disabled={busy} onclick={() => inspectDep(d)}>{groups.find(g => g.id === d.source)?.name ?? d.source} → {groups.find(g => g.id === d.target)?.name ?? d.target} · {Object.values(d.counts).reduce((a,b) => a+b, 0)}</Button></li>
    {/each}
  </ul>
  {#if overview.nextGroupOffset >= 0 || overview.nextDependencyOffset >= 0}
    <Button disabled={busy} onclick={more}>Cargar más grupos y dependencias</Button>
  {/if}
{/if}
