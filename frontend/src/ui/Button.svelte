<script lang="ts">
  import type { HTMLButtonAttributes } from 'svelte/elements';
  let { children, variant = 'secondary', type = 'button', class: className = '', ...attributes }:
    HTMLButtonAttributes & { variant?: 'primary' | 'secondary' | 'danger' } = $props();
</script>

<button {...attributes} {type} class={['button', 'button-' + variant, className]}>
  {@render children?.()}
</button>
