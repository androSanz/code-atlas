export type GraphNode = { id: string; label: string };
export type GraphEdge = { id: string; source: string; target: string; label?: string; kind?: 'hierarchy' | 'dependency' };
export type GraphData = { nodes: GraphNode[]; edges: GraphEdge[] };
export type Selection = { kind: 'node' | 'edge'; id: string };
export type Engine = 'cytoscape' | 'g6';
export interface GraphAdapter {
  update(data: GraphData): Promise<void>;
  fit(): void;
  destroy(): void;
}
export type Select = (selection: Selection) => void;
export const emptyGraph: GraphData = { nodes: [], edges: [] };
export async function createGraph(engine: Engine, host: HTMLElement, select: Select): Promise<GraphAdapter> {
  if (engine === 'cytoscape') return (await import('./cytoscape')).create(host, select);
  return (await import('./g6')).create(host, select);
}
