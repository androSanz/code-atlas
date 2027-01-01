<script lang="ts">
  import Button from './ui/Button.svelte';
  import Notice from './ui/Notice.svelte';
  import TextField from './ui/TextField.svelte';
  import { validateGroup } from './validation';
  import { onMount } from 'svelte';
  import { operation, request, type NodeFact } from './api';
  type Group = { id: string; name: string; parents: string[]; nodeIds: string[]; origin: string; review: string; reason: string };
  type Sidecar = { schemaVersion: string; rootId: string; graphFingerprint: string; revision: number; groups: Group[] };
  let { snapshot, focus, applied }: { snapshot: string; focus: NodeFact | undefined; applied: () => Promise<void> } = $props();
  let draft = $state<Sidecar>(), revision = $state(0), message = $state(''), error = $state(''), busy = $state(false);
  let name = $state(''), reason = $state(''), selected = $state('');
  let fieldErrors = $state({ name: '', reason: '' });
  function normalize(value: Sidecar): Sidecar {
    return { ...value, groups: (value.groups ?? []).map(g => ({ ...g, parents: g.parents ?? [], nodeIds: g.nodeIds ?? [] })) };
  }
  async function load() {
    draft = await operation<Sidecar>(snapshot, 'annotations');
    draft = normalize(draft); revision = draft.revision;
  }
  async function guarded(action: () => Promise<void>) {
    busy = true; error = ''; message = '';
    try { await action(); } catch (e) { error = String(e); } finally { busy = false; }
  }
  onMount(() => { void guarded(load); });
  function add() {
    fieldErrors = validateGroup(name, reason);
    if (!draft || fieldErrors.name || fieldErrors.reason) return;
    const id = crypto.randomUUID();
    draft = { ...draft, groups: [...draft.groups, { id, name: name.trim(), parents: [], nodeIds: [], origin: 'manual', review: 'proposed', reason: reason.trim() }] };
    selected = id; name = ''; reason = ''; message = 'Grupo añadido al borrador.';
  }
  function update(id: string, change: Partial<Group>) {
    if (draft) draft = { ...draft, groups: draft.groups.map(g => g.id === id ? { ...g, ...change } : g) };
  }
  function addFocus() {
    const group = draft?.groups.find(g => g.id === selected);
    if (group && focus) {
      if (group.nodeIds.includes(focus.id)) { message = 'El símbolo ya pertenece al grupo.'; return; }
      update(group.id, { nodeIds: [...group.nodeIds, focus.id] }); message = 'Símbolo añadido al borrador.';
    }
  }
  async function importFile(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0]; if (!file) return;
    if (file.size > 8 * 1024 * 1024) { error = 'Documento demasiado grande.'; return; }
    await guarded(async () => {
      const parsed = JSON.parse(await file.text()) as Sidecar;
      if (!parsed || !Array.isArray(parsed.groups) || parsed.schemaVersion !== 'annotations-v1') throw new Error('Formato inválido');
      draft = normalize(parsed); message = 'Documento cargado en el borrador. Se validará al aplicar.';
    });
    input.value = '';
  }
  async function reconcile() {
    if (!draft) return;
    const result = await request<{ sidecar: Sidecar; missingNodes: string[]; reviewRequired: boolean }>(
      'snapshots/' + encodeURIComponent(snapshot) + '/annotations/reconcile', draft
    );
    draft = normalize(result.sidecar);
    message = 'Propuesta reconciliada. Referencias omitidas: ' + result.missingNodes.length +
      (result.missingNodes.length ? ' · ' + result.missingNodes.join(', ') : '') + '. Revisa antes de aplicar.';
  }
  async function apply() {
    if (!draft) return;
    const next = { ...draft, revision: revision + 1 };
    draft = await request<Sidecar>('snapshots/' + encodeURIComponent(snapshot) + '/annotations', next);
    draft = normalize(draft); revision = draft.revision; message = 'Revisión aplicada a esta sesión. Exporta el documento para conservarla.';
    await applied();
  }
  async function reset() {
    await request('snapshots/' + encodeURIComponent(snapshot) + '/annotations/reset', {});
    await load(); message = 'Revisiones de sesión eliminadas.';
    await applied();
  }
</script>
<h2>Revisiones humanas</h2>
<p class="note">Solo los grupos aceptados aparecen en la proyección. Los cambios se conservan durante la sesión. Exporta el documento para guardarlos.</p>
<Notice tone="error" message={error}/>
<Notice tone="success" message={message}/>
{#if draft}
  <div class="controls">
    <label>Importar JSON <input type="file" accept=".json,application/json" disabled={busy} onchange={importFile}></label>
    <a href={'/api/v1/snapshots/' + encodeURIComponent(snapshot) + '/annotations?export=json'}>Exportar revisión aplicada</a>
    <Button disabled={busy} onclick={() => guarded(reset)}>Restablecer sesión</Button>
    <Button disabled={busy} onclick={() => guarded(reconcile)}>Proponer reconciliación</Button>
  </div>
  <form onsubmit={e => { e.preventDefault(); add(); }}>
    <TextField id="group-name" label="Nombre del grupo" bind:value={name} error={fieldErrors.name} required/>
    <TextField id="group-reason" label="Motivo" bind:value={reason} error={fieldErrors.reason} required/>
    <Button type="submit" variant="primary" disabled={busy}>Crear grupo</Button>
  </form>
  {#each draft.groups as group (group.id)}
    <fieldset>
      <legend>{group.name}</legend>
      <label>Nombre <input value={group.name} oninput={e => update(group.id, { name: e.currentTarget.value })}></label>
      <label>Motivo <input value={group.reason} oninput={e => update(group.id, { reason: e.currentTarget.value })}></label>
      <label>Revisión <select value={group.review} onchange={e => update(group.id, { review: e.currentTarget.value })}>
        <option value="proposed">Propuesto</option><option value="accepted">Aceptado</option><option value="rejected">Rechazado</option>
      </select></label>
      <label>Grupos padre
        <select multiple onchange={e => update(group.id, { parents: Array.from(e.currentTarget.selectedOptions, o => o.value) })}>
          {#each draft.groups.filter(g => g.id !== group.id) as parent}
            <option value={parent.id} selected={group.parents.includes(parent.id)}>{parent.name}</option>
          {/each}
        </select>
      </label>
      <p>{group.nodeIds.length} miembros</p>
      <ul>{#each group.nodeIds as id}<li><code>{id}</code> <Button onclick={() => update(group.id, { nodeIds: group.nodeIds.filter(n => n !== id) })}>Quitar</Button></li>{/each}</ul>
      <Button onclick={() => { if (focus) { selected = group.id; addFocus(); } }} disabled={!focus}>Añadir símbolo seleccionado</Button>
      <Button variant="danger" onclick={() => { if (draft) { draft = { ...draft, groups: draft.groups.filter(g => g.id !== group.id).map(g => ({ ...g, parents: g.parents.filter(p => p !== group.id) })) }; message = 'Grupo eliminado del borrador.'; } }}>Eliminar grupo</Button>
    </fieldset>
  {/each}
  <Button disabled={busy} onclick={() => guarded(apply)}>Validar y aplicar borrador</Button>
{/if}
