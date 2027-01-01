<script lang="ts">
  import GraphView from '../GraphView.svelte';
  import { fixture } from './fixture';
  import type { Engine, Selection } from '../graph/types';
  let { engine, select, fail, ready }: { engine: Engine; select: (s: Selection) => void; fail: (e: unknown) => void; ready: () => void } = $props();
</script>
<GraphView data={fixture} {engine} {select} {fail} {ready} />
