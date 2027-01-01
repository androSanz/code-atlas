import type { GraphData } from './types';
import type { Dependency, Group } from '../api';
// Only draw edges whose endpoints are present on the loaded pages.
export function projectGroups(groups: Group[], dependencies: Dependency[]): GraphData {
  const ids = new Set(groups.map(g => g.id));
  return {
    nodes: groups.map(g => ({ id: g.id, label: g.name })),
    edges: dependencies.filter(d => ids.has(d.source) && ids.has(d.target))
      .map(d => ({ id: d.id, source: d.source, target: d.target }))
  };
}
