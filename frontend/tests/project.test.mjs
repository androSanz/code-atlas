import test from 'node:test';
import assert from 'node:assert/strict';
import { projectGroups } from '../src/graph/project.ts';
test('only loaded endpoints are rendered, original IDs preserved', () => {
  const groups = [{ id: 'a', name: 'A' }, { id: 'b', name: 'B' }];
  const dependencies = [
    { id: 'ab', source: 'a', target: 'b' },
    { id: 'external', source: 'a', target: 'outside', external: true }
  ];
  assert.deepEqual(projectGroups(groups, dependencies), {
    nodes: [{ id: 'a', label: 'A' }, { id: 'b', label: 'B' }],
    edges: [{ id: 'ab', source: 'a', target: 'b' }]
  });
  assert.equal(dependencies.length, 2);
});

test('nested groups have distinct hierarchy links and retain dependency IDs', () => {
  const graph = projectGroups([
    { id: 'a', name: 'a', path: 'a' },
    { id: 'b', name: 'b', path: 'a/b', parent: 'a' },
    { id: 'c', name: 'c', path: 'c', parents: ['a', 'b'] }
  ], [{ id: 'bc', source: 'b', target: 'c' }]);
  assert.equal(graph.nodes[1].label, 'a/b');
  assert.ok(graph.edges.some(e => e.id === 'bc' && e.source === 'b' && e.target === 'c'));
  assert.equal(graph.edges.filter(e => e.kind === 'hierarchy').length, 3);
  assert.equal(new Set(graph.edges.map(e => e.id)).size, graph.edges.length);
});

import { layerPositions } from '../src/graph/layers.ts';
test('hierarchy determines rows independently of dependency cycles', () => {
  const positions = layerPositions({
    nodes: [{ id: 'a' }, { id: 'b' }, { id: 'c' }],
    edges: [
      { source: 'a', target: 'b', kind: 'hierarchy' },
      { source: 'b', target: 'c', kind: 'hierarchy' },
      { source: 'c', target: 'a' }
    ]
  });
  assert.ok(positions.a.y < positions.b.y && positions.b.y < positions.c.y);
});
