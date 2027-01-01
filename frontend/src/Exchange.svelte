<script lang="ts">
  import Button from './ui/Button.svelte';
  import Notice from './ui/Notice.svelte';
  import { request, type Snapshot } from './api';
  let { snapshots, snapshot }: { snapshots: Snapshot[]; snapshot: string } = $props();
  type Counts = { added: number; removed: number; changed: number };
  type Changes = { added: unknown[] | null; removed: unknown[] | null; changed: unknown[] | null };
  type Page = { nodeCounts: Counts; edgeCounts: Counts; nodes: Changes; edges: Changes; warnings: string[] | null; nextOffset: number };
  let before = $state(''), after = $state(''), allow = $state(false);
  let format = $state('json'), page = $state<Page>(), offset = $state(0);
  let busy = $state(false), error = $state(''), detail = $state<unknown>(null);

  async function compare(start = 0) {
    if (!before || !after) return;
    busy = true; error = ''; detail = null; page = undefined;
    try {
      const params = new URLSearchParams({ before, after, allowDifferentRoots: String(allow), offset: String(start), limit: '50' });
      page = await request<Page>('diff?' + params);
      offset = start;
    } catch (e) { error = e instanceof Error ? e.message : String(e); }
    finally { busy = false; }
  }
</script>

<h2>Comparar y exportar</h2>
<form class="controls" onsubmit={e => { e.preventDefault(); void compare(); }}>
  <label>Captura anterior
    <select required bind:value={before} disabled={busy} onchange={() => { page = undefined; }}>
      <option value="">Seleccionar</option>
      {#each snapshots as s}<option value={s.id}>{s.rootPath} · {s.createdAt}</option>{/each}
    </select>
  </label>
  <label>Captura posterior
    <select required bind:value={after} disabled={busy} onchange={() => { page = undefined; }}>
      <option value="">Seleccionar</option>
      {#each snapshots as s}<option value={s.id}>{s.rootPath} · {s.createdAt}</option>{/each}
    </select>
  </label>
  <label><input type="checkbox" bind:checked={allow} disabled={busy} onchange={() => { page = undefined; }}> Permitir raíces distintas</label>
  <Button type="submit" variant="primary" disabled={busy || !before || !after}>Comparar</Button>
</form>
<Notice tone="error" message={error}/>
<Notice message={busy ? 'Comparando capturas…' : ''}/>
{#if page}
  <p>Nodos · {page.nodeCounts.added} altas · {page.nodeCounts.removed} bajas · {page.nodeCounts.changed} cambios</p>
  <p>Relaciones · {page.edgeCounts.added} altas · {page.edgeCounts.removed} bajas · {page.edgeCounts.changed} cambios</p>
  {#each page.warnings ?? [] as warning}<p class="note">{warning}</p>{/each}
  {#each [{ name: 'Nodos', changes: page.nodes }, { name: 'Relaciones', changes: page.edges }] as section}
    <h3>{section.name}</h3>
    <ul class="items">
      {#each ['added', 'removed', 'changed'] as kind}
        {#each section.changes[kind as keyof Changes] ?? [] as item}
          <li><Button onclick={() => { detail = item; }}>{{ added: 'Alta', removed: 'Baja', changed: 'Cambio' }[kind]} · {String((item as { id?: string }).id ?? '')}</Button></li>
        {/each}
      {/each}
    </ul>
  {/each}
  {#if offset > 0}<Button disabled={busy} onclick={() => compare(Math.max(0, offset - 50))}>Anterior</Button>{/if}
  {#if page.nextOffset >= 0}<Button disabled={busy} onclick={() => compare(page!.nextOffset)}>Siguiente</Button>{/if}
  {#if detail}<h3>Detalle del cambio</h3><pre>{JSON.stringify(detail, null, 2)}</pre>{/if}
{/if}
<h3>Exportar captura seleccionada</h3>
<div class="controls">
  <label>Formato <select bind:value={format}><option value="json">JSON</option><option value="graphml">GraphML</option><option value="dot">DOT</option><option value="mermaid">Mermaid</option></select></label>
  {#if snapshot}<a href={'/api/v1/snapshots/' + encodeURIComponent(snapshot) + '/export?format=' + format} download>Descargar</a>{/if}
</div>
