<script lang="ts">
  let expanded = $state(false);
  const groups = ['Interfaz', 'API', 'Dominio'];
</script>
<button onclick={() => expanded = !expanded} aria-expanded={expanded}>Grupos</button>
{#if expanded}<ul>{#each groups as g}<li>{g}</li>{/each}</ul>{/if}
