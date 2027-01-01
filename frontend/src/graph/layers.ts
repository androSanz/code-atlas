import type { GraphData } from './types';

// Place hierarchy levels in separate rows. Dependency cycles do not affect rank.
export function layerPositions(data: GraphData): Record<string, { x: number; y: number }> {
  const children = new Map<string, string[]>();
  const hasParent = new Set<string>();
  for (const edge of data.edges) {
    if (edge.kind !== 'hierarchy') continue;
    children.set(edge.source, [...(children.get(edge.source) ?? []), edge.target]);
    hasParent.add(edge.target);
  }
  const ranks = new Map<string, number>();
  const queue = data.nodes.filter(node => !hasParent.has(node.id)).map(node => node.id);
  for (const id of queue) ranks.set(id, 0);
  for (let i = 0; i < queue.length; i++) {
    const id = queue[i];
    for (const child of children.get(id) ?? []) {
      if (ranks.has(child)) continue;
      ranks.set(child, (ranks.get(id) ?? 0) + 1);
      queue.push(child);
    }
  }
  const layers = new Map<number, string[]>();
  for (const node of data.nodes) {
    const rank = ranks.get(node.id) ?? 0;
    layers.set(rank, [...(layers.get(rank) ?? []), node.id]);
  }
  const positions: Record<string, { x: number; y: number }> = {};
  let row = 0;
  for (const rank of [...layers.keys()].sort((a, b) => a - b)) {
    const nodes = layers.get(rank)!;
    const columns = Math.min(6, nodes.length);
    nodes.forEach((id, i) => {
      positions[id] = { x: (i % columns) * 180, y: (row + Math.floor(i / columns)) * 100 };
    });
    row += Math.ceil(nodes.length / columns);
  }
  return positions;
}
