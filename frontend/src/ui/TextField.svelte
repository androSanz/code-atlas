<script lang="ts">
  let { id, label, value = $bindable(''), help = '', error = '', required = false,
    disabled = false, placeholder = '' }: {
    id: string; label: string; value?: string; help?: string; error?: string;
    required?: boolean; disabled?: boolean; placeholder?: string;
  } = $props();
</script>

<div class="text-field">
  <label for={id}>{label}</label>
  <input {id} bind:value {required} {disabled} {placeholder}
    aria-invalid={error ? 'true' : undefined}
    aria-describedby={[help ? id + '-help' : '', error ? id + '-error' : ''].filter(Boolean).join(' ') || undefined}>
  {#if help}<small id={id + '-help'}>{help}</small>{/if}
  {#if error}<small class="field-error" id={id + '-error'} role="alert">{error}</small>{/if}
</div>
