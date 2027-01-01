import test from 'node:test';
import assert from 'node:assert/strict';
import { validateRoot, validateGroup } from '../src/validation.ts';

test('project paths must be absolute on supported platforms', () => {
  for (const path of ['/home/project', ' C:\\project ', '\\\\server\\share']) assert.equal(validateRoot(path), '');
  for (const path of ['', '  ', 'src/project', 'C:project']) assert.ok(validateRoot(path));
});
test('group fields reject whitespace and accept meaningful text', () => {
  assert.deepEqual(validateGroup(' API ', 'Boundary'), { name: '', reason: '' });
  assert.ok(validateGroup(' ', '').name);
  assert.ok(validateGroup('API', ' ').reason);
});
