import type { GraphData } from '../graph/types';
export const fixture: GraphData = {
  nodes: [
    { id: 'ui', label: 'Interfaz' }, { id: 'api', label: 'API' },
    { id: 'domain', label: 'Dominio' }, { id: 'store', label: 'Persistencia' },
    { id: 'tests', label: 'Pruebas' }, { id: 'tools', label: 'Herramientas' }
  ],
  edges: [
    { id: 'e1', source: 'ui', target: 'api' }, { id: 'e2', source: 'api', target: 'domain' },
    { id: 'e3', source: 'api', target: 'store' }, { id: 'e4', source: 'store', target: 'domain' },
    { id: 'e5', source: 'tests', target: 'domain' }, { id: 'e6', source: 'tools', target: 'api' }
  ]
};
// Deterministic synthetic scale for the comparison page.
const size = Math.min(500, Math.max(6, Number(new URLSearchParams(location.search).get('size')) || 6));
for (let i = 6; i < size; i++) {
  fixture.nodes.push({ id: 'n' + i, label: 'Grupo ' + i });
  fixture.edges.push({ id: 'edge' + i, source: 'n' + i, target: i % 2 ? 'api' : 'domain' });
}
