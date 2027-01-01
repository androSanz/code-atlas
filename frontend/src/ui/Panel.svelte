<script lang="ts">
  import type { Snippet } from 'svelte';
  let { children, as = 'section', label, busy = false }: {
    children: Snippet; as?: 'section' | 'aside'; label?: string; busy?: boolean;
  } = $props();
</script>

<svelte:element this={as} class="panel" aria-label={label} aria-busy={busy}>
  {@render children()}
</svelte:element>
