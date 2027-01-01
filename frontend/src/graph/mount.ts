import { createGraph, type Engine, type GraphAdapter, type GraphData, type Select } from './types';
// Serialize renders because some engines render asynchronously.
export function mountGraph(engine: Engine, host: HTMLElement, select: Select, fail: (e: unknown) => void, ready?: () => void) {
  let adapter: GraphAdapter | undefined, disposed = false, latest: GraphData | undefined;
  let chain = Promise.resolve();
  const flush = () => {
    chain = chain.then(async () => {
      if (!disposed && adapter && latest) {
        const data = latest; latest = undefined;
        await adapter.update(data);
        if (!disposed) ready?.();
      }
    }).catch(e => { if (!disposed) fail(e); });
  };
  void createGraph(engine, host, select).then(a => {
    if (disposed) { a.destroy(); return; }
    adapter = a; flush();
  }).catch(e => { if (!disposed) fail(e); });
  return {
    update(data: GraphData) { latest = data; flush(); },
    fit() { adapter?.fit(); },
    destroy() { disposed = true; void chain.finally(() => adapter?.destroy()); }
  };
}
