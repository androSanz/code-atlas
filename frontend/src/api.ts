export type NodeFact = { id: string; kind: string; name: string; qualifiedName: string; path?: string; range?: { startLine: number; endLine: number; startColumn: number; endColumn: number; startByte: number; endByte: number } };
export type EdgeFact = { id: string; source: string; target?: string; kind: string; resolution: string; confidence: string; reference?: string; evidence: Evidence[] };
export type Evidence = { path: string; range: NonNullable<NodeFact['range']>; detector: string; ruleVersion: string; basis: string; reason: string };
export type Exploration = { focus: string; nodes: { node: NodeFact; depth: number; side: 'focus' | 'incoming' | 'outgoing' }[]; edges: EdgeFact[]; truncated: boolean };
export type Group = { id: string; parent?: string; parents?: string[]; name: string; path: string; origin: string; directMembers: number; children: number };
export type Dependency = { id: string; source: string; target: string; external?: boolean; counts: Record<string, number> };
export type Overview = { parent: string; groups: Group[]; dependencies: Dependency[]; cycles: string[][]; complete: boolean; truncated: boolean; nextGroupOffset: number; nextDependencyOffset: number; unresolved: string[]; diagnostics: string[] };
export type Membership = { groupId: string; nodeId: string; path: string; rule: string };
export type Snapshot = { id: string; rootPath: string; createdAt: string; complete: boolean };
export type Investigation = { results: { node: NodeFact; reason: string; depth: number; confidence: string; path: string[]; groups: string[] }[]; unresolved: string[]; truncated: boolean; complete: boolean; warning: string };
export type Flow = { operations?: { edgeId: string; kind: string; reason: string }[]; branches?: { path: string; context: { kind: string; range: { startLine: number } }; edgeIds: string[] }[]; entry: string; nodes: NodeFact[]; edges: EdgeFact[]; unresolved: EdgeFact[]; truncated: boolean; warning: string };
export type Scan = { id: string; state: string; phase: string; finished?: string; snapshotId?: string; error?: string };
const token = () => document.querySelector<HTMLMetaElement>('meta[name="codeatlas-token"]')?.content ?? '';
export async function request<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api/v1/' + path, body === undefined ? {} : {
    method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CodeAtlas-Token': token() }, body: JSON.stringify(body)
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data as T;
}
export function operation<T>(snapshot: string, name: string, params: Record<string, string | number | boolean> = {}): Promise<T> {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) if (value !== '') query.set(key, String(value));
  return request('snapshots/' + encodeURIComponent(snapshot) + '/' + name + '?' + query);
}
