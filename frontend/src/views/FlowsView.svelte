<script lang="ts">
  import Button from '../ui/Button.svelte';
  import EmptyState from '../ui/EmptyState.svelte';
  import type { NodeFact, Flow } from '../api';
  let { busy, entries, entryTruncated, flow, loadEntries, loadFlow, inspectNode, inspectEdge }: {
    busy: boolean; entries: { node: NodeFact; reason: string }[]; entryTruncated: boolean; flow?: Flow;
    loadEntries: () => void; loadFlow: (id: string) => void;
    inspectNode: (id: string) => void; inspectEdge: (id: string) => void;
  } = $props();
</script>

<h2>Flujos candidatos</h2>
<p class="note">Las llamadas son relaciones estáticas posibles. Su orden no representa ejecución.</p>
<Button disabled={busy} onclick={() => loadEntries()}>Buscar entradas</Button>
{#if entryTruncated}<p>Lista de entradas truncada.</p>{/if}
<ul class="items">
  {#each entries as e}<li><Button disabled={busy} onclick={() => loadFlow(e.node.id)}>{e.node.name} · {e.node.path ?? ''}</Button><small>{e.reason}</small></li>{/each}
</ul>
{#if flow}
  <h3>Candidato seleccionado</h3><p>{flow.warning}{flow.truncated ? ' · truncado' : ''}</p>
  {#if flow.branches?.length}
    <h3>Contextos y ramas léxicas</h3>
    <ul>{#each flow.branches as branch}<li>{branch.context.kind} · {branch.path}:{branch.context.range.startLine}
      {#each branch.edgeIds as id}<Button disabled={busy} onclick={() => inspectEdge(id)}>Ver relación</Button>{/each}
    </li>{/each}</ul>
  {/if}
  {#if flow.operations?.length}
    <h3>Operaciones candidatas</h3>
    <ul>{#each flow.operations as operation}<li>{operation.kind} · {operation.reason}
      <Button disabled={busy} onclick={() => inspectEdge(operation.edgeId)}>Ver evidencia</Button></li>{/each}</ul>
  {/if}
  <ul class="items">
    {#each flow.nodes as n}<li><Button disabled={busy} onclick={() => inspectNode(n.id)}>{n.name} · {n.path ?? ''}</Button></li>{/each}
    {#each [...flow.edges, ...flow.unresolved] as e}<li><Button disabled={busy} onclick={() => inspectEdge(e.id)}>{e.kind} · {e.resolution} · {e.confidence}</Button></li>{/each}
  </ul>
{/if}
{#if !busy && !entries.length && !flow}
  <EmptyState title="Sin entradas cargadas" description="Busca entradas candidatas para explorar los flujos disponibles."/>
{/if}
