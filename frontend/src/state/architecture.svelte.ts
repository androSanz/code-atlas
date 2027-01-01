import { operation, type Overview, type Group, type Dependency } from '../api';
import { projectGroups } from '../graph/project';

export class ArchitectureState {
  overview = $state<Overview>();
  trail = $state<Group[]>([]);
  groups = $state<Group[]>([]);
  dependencies = $state<Dependency[]>([]);
  depth = $state(2);
  graph = $derived(projectGroups(this.groups, this.dependencies));

  reset() {
    this.overview = undefined;
    this.trail = [];
    this.groups = [];
    this.dependencies = [];
  }

  async load(snapshot: string, parent = '', append = false) {
    const page = await operation<Overview>(snapshot, 'architecture', {
      depth: 8, levels: this.depth, parent, limit: 100,
      offset: append ? (this.overview!.nextGroupOffset < 0 ? 2147483647 : this.overview!.nextGroupOffset) : 0,
      dependencyOffset: append ? (this.overview!.nextDependencyOffset < 0 ? 2147483647 : this.overview!.nextDependencyOffset) : 0
    });
    this.groups = append ? [...this.groups, ...page.groups] : page.groups;
    this.dependencies = append ? [...this.dependencies, ...page.dependencies] : page.dependencies;
    this.overview = page;
  }

  async enter(snapshot: string, group: Group) {
    if (group.id === this.overview?.parent) return;
    const path = [group];
    const seen = new Set([group.id]);
    let parent = group.parent;
    while (parent && parent !== this.overview?.parent && !seen.has(parent)) {
      const ancestor = this.groups.find(item => item.id === parent);
      if (!ancestor) break;
      path.unshift(ancestor); seen.add(ancestor.id); parent = ancestor.parent;
    }
    await this.load(snapshot, group.id);
    this.trail = [...this.trail, ...path];
  }

  async back(snapshot: string, index: number) {
    const next = this.trail.slice(0, index);
    await this.load(snapshot, next.at(-1)?.id ?? '');
    this.trail = next;
  }
}
