import { Graph } from '@antv/g6';
import type { GraphAdapter, Select } from './types';
export function create(host: HTMLElement, select: Select): GraphAdapter {
  const graph = new Graph({
    container: host, animation: false, autoFit: 'view', layout: { type: 'grid' },
    node: { style: { fill: '#3768a5', size: 24, labelText: (d: any) => String(d.data?.label ?? ''), labelPlacement: 'bottom' } },
    edge: { style: { stroke: '#778ba5', endArrow: true } },
    behaviors: ['drag-canvas', 'zoom-canvas', 'drag-element']
  });
  graph.on('node:click', (e: any) => select({ kind: 'node', id: String(e.target.id) }));
  graph.on('edge:click', (e: any) => select({ kind: 'edge', id: String(e.target.id) }));
  return {
    async update(data) {
      graph.setData({ nodes: data.nodes.map(n => ({ id: n.id, data: { label: n.label } })), edges: data.edges.map(e => ({ id: e.id, source: e.source, target: e.target })) });
      await graph.render();
    },
    fit() { void graph.fitView(); },
    destroy() { graph.destroy(); }
  };
}
