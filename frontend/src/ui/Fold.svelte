<script lang="ts">
  import { untrack, type Snippet } from 'svelte';
  let { title, children, initiallyOpen = false }: { title: string; children: Snippet; initiallyOpen?: boolean } = $props();
  let open = $state(untrack(() => initiallyOpen));
</script>

<details class="fold" bind:open>
  <summary>{title}</summary>
  {#if open}{@render children()}{/if}
</details>
