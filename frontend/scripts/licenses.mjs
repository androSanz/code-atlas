// Inventory the locked dependencies and preserve available runtime license notices.
import { readFile, readdir, writeFile } from 'node:fs/promises';
import { resolve, join } from 'node:path';
const root = resolve(import.meta.dirname, '..');
const lock = JSON.parse(await readFile(join(root, 'package-lock.json'), 'utf8'));
const rows = [], notices = [], missing = [];
for (const [path, pkg] of Object.entries(lock.packages).sort(([a],[b]) => a.localeCompare(b, 'en'))) {
  if (!path) continue;
  const name = path.split('node_modules/').at(-1);
  const license = typeof pkg.license === 'string' ? pkg.license : 'UNKNOWN';
  rows.push(`| ${name} | ${pkg.version} | ${license.replaceAll('|', '\\|')} | ${pkg.dev ? 'desarrollo' : 'runtime o compartida'} |`);
  if (pkg.dev) continue;
  let files = [];
  try { files = (await readdir(join(root, path))).filter(f => /^(license|licence|copying|notice)(?:[.-][a-z0-9]+)?$/i.test(f)).sort(); } catch {}
  if (!files.length) { missing.push(`${name}@${pkg.version} (${license})`); continue; }
  for (const file of files) {
    try { notices.push(`===== ${name}@${pkg.version} · ${file} =====\n` + await readFile(join(root,path,file),'utf8')); } catch {}
  }
}
const intro = '# Inventario de dependencias frontend\n\nGenerado desde package-lock.json. La columna runtime o compartida incluye dependencias transitivas potenciales. Los paquetes opcionales de otras plataformas se enumeran desde el lockfile.\n\n| Paquete | Versión | Licencia declarada | Uso |\n| --- | --- | --- | --- |\n';
await writeFile(join(root,'THIRD_PARTY.md'), intro + rows.join('\n') + '\n\nPaquetes de runtime sin archivo de licencia incluido en la instalación npm:\n\n' + missing.map(x => '- '+x).join('\n') + '\n');
await writeFile(join(root,'../internal/webassets/files/frontend-licenses.txt'), 'CodeAtlas · Avisos de dependencias frontend\n\n' + notices.join('\n\n') + '\n\nMetadatos de licencia declarada sin archivo incluido:\n' + missing.join('\n') + '\n');
