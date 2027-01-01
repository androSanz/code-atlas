<script lang="ts">
  let { title, description }: { title: string; description: string } = $props();
</script>

<div class="empty-state">
  <strong>{title}</strong>
  <p>{description}</p>
</div>
