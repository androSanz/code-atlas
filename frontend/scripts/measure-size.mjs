import { readdir, readFile } from 'node:fs/promises';
import { gzipSync } from 'node:zlib';
for (const name of await readdir(new URL('../.measure/', import.meta.url))) {
  if (!name.endsWith('.js')) continue;
  const data = await readFile(new URL('../.measure/' + name, import.meta.url));
  console.log(name, 'bytes=' + data.length, 'gzip=' + gzipSync(data).length);
}
