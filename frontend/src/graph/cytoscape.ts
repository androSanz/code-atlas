import cytoscape from 'cytoscape';
import { layerPositions } from './layers';
import type { GraphAdapter, Select } from './types';
export function create(host: HTMLElement, select: Select): GraphAdapter {
  const graph = cytoscape({
    container: host, elements: [], layout: { name: 'preset' }, minZoom: 0.15, maxZoom: 3,
    style: [
      { selector: 'node', style: { 'background-color': '#3768a5', label: 'data(label)', color: '#142238', 'font-size': 11, 'text-valign': 'bottom', 'text-margin-y': 5, width: 24, height: 24 } },
      { selector: 'edge', style: { width: 2, 'line-color': '#778ba5', 'target-arrow-color': '#778ba5', 'target-arrow-shape': 'triangle', 'curve-style': 'bezier' } },
      { selector: 'edge[kind = "hierarchy"]', style: { width: 1, 'line-style': 'dashed', 'line-color': '#9aabc0', 'target-arrow-shape': 'none' } },
      { selector: ':selected', style: { 'border-width': 3, 'border-color': '#b45b00', 'line-color': '#b45b00', 'target-arrow-color': '#b45b00' } }
    ]
  });
  graph.on('tap', 'node', e => select({ kind: 'node', id: e.target.id() }));
  graph.on('tap', 'edge', e => select({ kind: 'edge', id: e.target.id() }));
  return {
    async update(data) {
      graph.elements().remove();
      graph.add([...data.nodes.map(n => ({ data: n })), ...data.edges.map(e => ({ data: e }))]);
      if (data.nodes.length) graph.layout({ name: 'preset', positions: layerPositions(data), animate: false, padding: 35 }).run();
    },
    fit() { if (graph.elements().length) graph.fit(undefined, 35); },
    destroy() { graph.destroy(); }
  };
}
