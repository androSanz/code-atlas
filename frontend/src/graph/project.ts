import type { GraphData, GraphEdge } from './types';
import type { Dependency, Group } from '../api';

// Dependencies retain their original IDs. Hierarchy links are display-only
// and are never sent to the API as evidence.
export function projectGroups(groups: Group[], dependencies: Dependency[]): GraphData {
  const ids = new Set(groups.map(g => g.id));
  const hierarchy: GraphEdge[] = [];
  for (const group of groups) {
    for (const parent of new Set(group.parents?.length ? group.parents : group.parent ? [group.parent] : [])) {
      if (ids.has(parent) && parent !== group.id) {
        hierarchy.push({ id: 'hierarchy:' + encodeURIComponent(parent) + ':' + encodeURIComponent(group.id),
          source: parent, target: group.id, kind: 'hierarchy' });
      }
    }
  }
  return {
    nodes: groups.map(g => ({ id: g.id, label: g.path && g.path !== '.' ? g.path : g.name })),
    edges: [...dependencies.filter(d => ids.has(d.source) && ids.has(d.target))
      .map(d => ({ id: d.id, source: d.source, target: d.target })), ...hierarchy]
  };
}
