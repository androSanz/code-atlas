<script lang="ts">
  import Button from '../ui/Button.svelte';
  import EmptyState from '../ui/EmptyState.svelte';
  import type { Investigation, NodeFact } from '../api';
  let { text = $bindable(), depth = $bindable(), direction = $bindable(), probable = $bindable(),
    busy, focus, results, locate, investigate, inspectNode, inspectEdge }: {
    text: string; depth: number; direction: string; probable: boolean; busy: boolean;
    focus?: NodeFact; results?: Investigation; locate: () => void;
    investigate: (intent: 'investigate' | 'impact', id: string) => void;
    inspectNode: (id: string) => void; inspectEdge: (id: string) => void;
  } = $props();
</script>

<h2>Investigación e impacto</h2>
<p class="note">Las rutas expresan dependencias estáticas potenciales. Las referencias dinámicas pueden faltar.</p>
<form onsubmit={e => { e.preventDefault(); locate(); }}>
  <label>Nombre o ruta <input bind:value={text} required></label>
  <Button type="submit" variant="primary" disabled={busy}>Localizar</Button>
</form>
<div class="controls">
  <label>Profundidad <input type="number" min="0" max="20" bind:value={depth}></label>
  <label>Dirección <select bind:value={direction}><option value="in">Entrante</option><option value="out">Saliente</option><option value="both">Ambas</option></select></label>
  <label><input type="checkbox" bind:checked={probable}> Incluir probables</label>
</div>
{#if focus}
  <p>Foco: {focus.name}</p>
  <Button disabled={busy} onclick={() => investigate('investigate', focus!.id)}>Investigar</Button>
  <Button disabled={busy} onclick={() => investigate('impact', focus!.id)}>Calcular impacto</Button>
{/if}
{#if results}
  <p class="note">{results.warning}{results.truncated ? ' · resultados truncados' : ''}{!results.complete ? ' · captura parcial' : ''}</p>
  <ul class="items">
    {#each results.results as r}
      <li><Button disabled={busy} onclick={() => inspectNode(r.node.id)}>{r.node.name} · {r.node.path ?? ''}</Button>
        <small>{r.reason} · {r.confidence} · profundidad {r.depth}</small>
        {#each r.path ?? [] as id}<Button disabled={busy} onclick={() => inspectEdge(id)}>Ver relación</Button>{/each}</li>
    {/each}
  </ul>
{/if}
{#if results && !results.results.length}
  <EmptyState title="Sin resultados" description="Prueba otro nombre o revisa los límites de la consulta."/>
{/if}
