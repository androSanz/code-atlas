import { operation, type Investigation, type Flow, type NodeFact } from '../api';

export class InvestigationState {
  text = $state('');
  depth = $state(2);
  direction = $state('in');
  probable = $state(false);
  results = $state<Investigation>();

  reset() { this.results = undefined; }

  async search(snapshot: string, intent: 'locate' | 'investigate' | 'impact', focus = '') {
    this.results = await operation<Investigation>(snapshot, 'investigation', {
      intent, focus, text: intent === 'locate' ? this.text : '',
      direction: this.direction, depth: this.depth, limit: 100, probable: this.probable
    });
  }
}

export class FlowState {
  entries = $state<{ node: NodeFact; reason: string }[]>([]);
  truncated = $state(false);
  flow = $state<Flow>();

  reset() { this.entries = []; this.truncated = false; this.flow = undefined; }

  async loadEntries(snapshot: string) {
    const page = await operation<{ entries: { node: NodeFact; reason: string }[]; truncated: boolean }>(snapshot, 'flow', { entries: true, limit: 100 });
    this.entries = page.entries;
    this.truncated = page.truncated;
    this.flow = undefined;
  }

  async load(snapshot: string, entry: string, depth: number) {
    this.flow = await operation<Flow>(snapshot, 'flow', { entry, depth: Math.min(depth, 20), limit: 100 });
  }
}
