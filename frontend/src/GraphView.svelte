<script lang="ts">
  import { onMount } from 'svelte';
  import { mountGraph } from './graph/mount';
  import type { Engine, GraphData, Select } from './graph/types';
  let { data, engine = 'cytoscape', select, fail, ready }: { data: GraphData; engine?: Engine; select: Select; fail: (e: unknown) => void; ready?: () => void } = $props();
  let host: HTMLDivElement;
  let mounted = $state.raw<ReturnType<typeof mountGraph>>();
  onMount(() => {
    mounted = mountGraph(engine, host, s => select(s), e => fail(e), () => ready?.());
    mounted.update(data);
    return () => { mounted?.destroy(); mounted = undefined; };
  });
  $effect(() => { mounted?.update(data); });
  export function fit() { mounted?.fit(); }
</script>
<div class="graph-canvas" bind:this={host} aria-label="Visualización del grafo. Los elementos también están disponibles en la lista." role="img"></div>
