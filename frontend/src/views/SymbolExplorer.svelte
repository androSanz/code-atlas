<script lang="ts">
  import { untrack } from 'svelte';
  import { operation, type EdgeFact, type Exploration } from '../api';
  import SymbolCard from '../ui/SymbolCard.svelte';
  import EvidenceView from '../ui/EvidenceView.svelte';
  import Button from '../ui/Button.svelte';
  import Notice from '../ui/Notice.svelte';
  import EmptyState from '../ui/EmptyState.svelte';
  import Fold from '../ui/Fold.svelte';
  import { relationLabels, resolutionLabels } from '../symbolPresentation';
  let { snapshot, initialFocus, search }: { snapshot: string; initialFocus: string; search: () => void } = $props();
  let focus = $state(''), depth = $state(2), data = $state<Exploration>(), history = $state<string[]>([]);
  let busy = $state(false), error = $state(''), evidence = $state<EdgeFact>();
  let requestId = 0;
  async function load(id: string, remember = true) {
    if (!id) return;
    const current = ++requestId;
    busy = true; error = ''; evidence = undefined;
    if (id !== focus) data = undefined;
    try {
      const result = await operation<Exploration>(snapshot, 'explore', { node: id, depth });
      if (current !== requestId) return;
      if (remember && focus && focus !== id) history = [...history, focus];
      focus = id; data = result;
    } catch (e) { if (current === requestId) error = e instanceof Error ? e.message : String(e); }
    finally { if (current === requestId) busy = false; }
  }
  $effect(() => { const id = initialFocus; if (id) untrack(() => { void load(id, false); }); });
  function previous() {
    const id = history.at(-1);
    if (!id) return;
    history = history.slice(0, -1); void load(id, false);
  }
  let names = $derived(new Map((data?.nodes ?? []).map(n => [n.node.id, n.node.name])));
  let related = $derived.by(() => {
    const groups = new Map<string, EdgeFact[]>();
    for (const edge of data?.edges ?? []) {
      const direction = edge.source === focus ? 'Salientes' : edge.target === focus ? 'Entrantes' : 'Entre nodos';
      const key = direction + ' · ' + (relationLabels[edge.kind] ?? edge.kind);
      const items = groups.get(key) ?? [];
      items.push(edge); groups.set(key, items);
    }
    return [...groups.entries()];
  });
</script>

<h2>Mapa de símbolos</h2>
<p class="note">Explora relaciones estáticas desde un símbolo. Selecciona una tarjeta para centrar el mapa en ella.</p>
<div class="controls">
  <label>Profundidad desde el nodo
    <select value={depth} disabled={busy} onchange={e => { depth = Number(e.currentTarget.value); if (focus) void load(focus, false); }}>
      {#each [1,2,3,4,5,6,7,8] as n}<option value={n}>{n}</option>{/each}
    </select>
  </label>
  <Button disabled={busy || !history.length} onclick={previous}>Nodo anterior</Button>
  <Button onclick={search}>Buscar símbolo</Button>
</div>
<Notice tone="error" message={error}/>
<Notice message={busy ? 'Cargando relaciones…' : data?.truncated ? 'Mapa truncado por el límite de nodos o relaciones. Reduce la profundidad para acotarlo.' : ''}/>
{#if data}
  <div class="symbol-map" aria-label="Símbolos por distancia y dirección" aria-busy={busy}>
    {#each [...new Set(data.nodes.map(n => n.depth))].sort((a,b) => a-b) as level}
      <section class="symbol-level">
        <h3>{level === 0 ? 'Nodo central' : 'Distancia ' + level}</h3>
        <div class="symbol-cards">
          {#each data.nodes.filter(n => n.depth === level) as item (item.node.id)}
            <div class="symbol-item">
              {#if level > 0}<small>{item.side === 'incoming' ? 'Rama entrante' : 'Rama saliente'}</small>{/if}
              <SymbolCard node={item.node} selected={item.node.id === focus} select={id => { void load(id); }}/>
            </div>
          {/each}
        </div>
      </section>
    {/each}
  </div>
  <h3>Relaciones y evidencia</h3>
  {#each related as [label, edges]}
    <Fold title={label + ' · ' + edges.length}>
      <ul class="items">
        {#each edges as edge (edge.id)}
          <li><Button onclick={() => { evidence = edge; }}>{names.get(edge.source) ?? edge.source} → {edge.target ? names.get(edge.target) ?? edge.target : edge.reference || 'Sin destino'} · {resolutionLabels[edge.resolution] ?? edge.resolution}</Button></li>
        {/each}
      </ul>
    </Fold>
  {/each}
  {#if evidence}<section aria-label="Evidencia seleccionada"><h3>Evidencia seleccionada</h3><EvidenceView edge={evidence}/></section>{/if}
{:else if !busy}
  <EmptyState title="Selecciona un símbolo" description="Busca un símbolo y abre su mapa para explorar sus relaciones."/>
{/if}
