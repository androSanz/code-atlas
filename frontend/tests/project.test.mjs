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
