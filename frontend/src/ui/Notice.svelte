<script lang="ts">
  let { message = '', tone = 'info' }: { message?: string; tone?: 'info' | 'success' | 'error' } = $props();
</script>

<p class={['notice', 'notice-' + tone, !message && 'notice-empty']}
  role={tone === 'error' ? 'alert' : 'status'} aria-atomic="true">{message}</p>
