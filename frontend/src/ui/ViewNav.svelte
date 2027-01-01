<script lang="ts" generics="T extends string">
  import Button from './Button.svelte';
  let { items, active, select, disabled = false }: {
    items: { id: T; label: string }[]; active: T; select: (id: T) => void; disabled?: boolean;
  } = $props();
</script>

<nav class="tabs" aria-label="Vistas">
  {#each items as item (item.id)}
    <Button type="button" class={active === item.id ? 'active' : ''} aria-current={active === item.id ? 'page' : undefined}
      {disabled} onclick={() => select(item.id)}>{item.label}</Button>
  {/each}
</nav>
