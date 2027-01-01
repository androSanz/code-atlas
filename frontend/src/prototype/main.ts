import { mount, unmount } from 'svelte';
import { createApp, type App } from 'vue';
import Prototype from './Prototype.svelte';
import { VuePrototype } from './vue';
import { fixture } from './fixture';
import type { Engine, Selection } from '../graph/types';
import '../style.css';
const root = document.querySelector<HTMLElement>('#app')!;
root.innerHTML = '<main><h1>Comparación frontend</h1><p>Datos sintéticos comunes. Selecciona un motor y un framework.</p><label>Framework <select id="framework"><option>Svelte</option><option>Vue</option></select></label> <label>Grafo <select id="engine"><option value="cytoscape">Cytoscape</option><option value="g6">G6</option></select></label><p id="status" role="status"></p><div id="mount"></div><h2>Elementos</h2><div id="elements"></div></main>';
const host = root.querySelector<HTMLElement>('#mount')!;
const status = root.querySelector<HTMLElement>('#status')!;
const framework = root.querySelector<HTMLSelectElement>('#framework')!;
const engine = root.querySelector<HTMLSelectElement>('#engine')!;
const query = new URLSearchParams(location.search);
if (query.get('framework') === 'Vue') framework.value = 'Vue';
if (query.get('engine') === 'g6') engine.value = 'g6';
let svelteApp: ReturnType<typeof mount> | undefined, vueApp: App | undefined;
const select = (s: Selection) => { status.textContent = s.kind + ' · ' + s.id; };
const fail = (e: unknown) => { status.textContent = String(e); };
let generation = 0;
async function render() {
  const current = ++generation;
  if (svelteApp) { await unmount(svelteApp); svelteApp = undefined; }
  if (vueApp) { vueApp.unmount(); vueApp = undefined; }
  if (current !== generation) return;
  host.replaceChildren(); status.textContent = 'Cargando…';
  const start = performance.now();
  const props = { engine: engine.value as Engine, select, fail, ready: () => {
    if (current === generation) status.textContent = 'Render listo · ' + (performance.now() - start).toFixed(1) + ' ms';
  } };
  if (framework.value === 'Svelte') svelteApp = mount(Prototype, { target: host, props });
  else { vueApp = createApp(VuePrototype, props); vueApp.mount(host); }

}
framework.onchange = engine.onchange = () => { void render().catch(fail); };
const elements = root.querySelector('#elements')!;
for (const n of fixture.nodes) {
  const b = document.createElement('button'); b.textContent = n.label;
  b.onclick = () => select({ kind: 'node', id: n.id }); elements.append(b);
}
void render().catch(fail);
