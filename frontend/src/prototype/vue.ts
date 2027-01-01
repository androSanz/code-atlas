import { defineComponent, h, onMounted, onBeforeUnmount, ref } from 'vue';
import { mountGraph } from '../graph/mount';
import type { Engine, Select } from '../graph/types';
import { fixture } from './fixture';
export const VuePrototype = defineComponent({
  props: { engine: { type: String, required: true }, select: { type: Function, required: true }, fail: { type: Function, required: true }, ready: { type: Function, required: true } },
  setup(props) {
    const host = ref<HTMLElement>();
    let mounted: ReturnType<typeof mountGraph> | undefined;
    onMounted(() => {
      mounted = mountGraph(props.engine as Engine, host.value!, props.select as Select, props.fail as (e: unknown) => void, props.ready as () => void);
      mounted.update(fixture);
    });
    onBeforeUnmount(() => mounted?.destroy());
    return () => h('div', { ref: host, class: 'graph-canvas', role: 'img', 'aria-label': 'Grafo de comparación' });
  }
});
