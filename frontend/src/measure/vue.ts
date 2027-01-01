import { createApp, defineComponent, h, ref } from 'vue';
const Panel = defineComponent({ setup() {
  const expanded = ref(false);
  return () => h('div', [
    h('button', { onClick: () => expanded.value = !expanded.value, 'aria-expanded': expanded.value }, 'Grupos'),
    expanded.value ? h('ul', ['Interfaz','API','Dominio'].map(g => h('li', g))) : null
  ]);
} });
createApp(Panel).mount('#app');
