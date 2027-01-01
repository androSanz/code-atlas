<script lang="ts">
  import type { EdgeFact } from '../api';
  import { relationLabels, resolutionLabels } from '../symbolPresentation';
  let { edge }: { edge: EdgeFact } = $props();
</script>

<div class="evidence-view">
  <p><strong>{relationLabels[edge.kind] ?? edge.kind}</strong> · {resolutionLabels[edge.resolution] ?? edge.resolution}
    · Certeza {resolutionLabels[edge.confidence] ?? edge.confidence}</p>
  {#if edge.reference}<p>Referencia · <code>{edge.reference}</code></p>{/if}
  {#each edge.evidence ?? [] as item}
    <section class="evidence-item">
      <strong>{item.path}:{item.range.startLine}:{item.range.startColumn}</strong>
      <p>{item.reason}</p>
      <small>Detector · {item.detector} · Regla {item.ruleVersion} · {item.basis === 'inference' ? 'Inferencia' : 'Sintaxis'}</small>
    </section>
  {/each}
  <details><summary>Datos completos</summary><pre>{JSON.stringify(edge, null, 2)}</pre></details>
</div>
