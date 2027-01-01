<script lang="ts">
  import type { NodeFact } from '../api';
  import { describeNode, nodeLocation } from '../symbolPresentation';
  let { node, selected = false, select }: { node: NodeFact; selected?: boolean; select: (id: string) => void } = $props();
  let info = $derived(describeNode(node));
</script>

<article class={['symbol-card', selected && 'symbol-card-selected']}>
  <p class="symbol-kind">{info[0]}</p>
  <button type="button" class="symbol-title" aria-current={selected ? 'true' : undefined}
    onclick={() => select(node.id)}>{node.name}</button>
  <p>{info[1]}</p>
  <p class="symbol-location">{nodeLocation(node)}</p>
  {#if selected}<span class="symbol-current">Nodo seleccionado</span>{/if}
</article>
