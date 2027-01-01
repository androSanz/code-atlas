// Local-only Firefox Marionette smoke test. Requires Firefox and a running CodeAtlas.
import net from 'node:net';
import { spawn } from 'node:child_process';
import { mkdtemp, writeFile, rm, readdir, readFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import assert from 'node:assert/strict';
const url = new URL(process.argv[2] ?? 'http://127.0.0.1:18765/');
assert.equal(url.hostname, '127.0.0.1');
assert.equal(url.protocol, 'http:');
const profile = await mkdtemp(join(tmpdir(), 'codeatlas-firefox-'));
await writeFile(join(profile, 'user.js'), [
  'user_pref("marionette.port", 2829);',
  'user_pref("datareporting.healthreport.uploadEnabled", false);',
  'user_pref("toolkit.telemetry.enabled", false);',
  'user_pref("app.normandy.enabled", false);',
  'user_pref("network.captive-portal-service.enabled", false);',
  'user_pref("network.connectivity-service.enabled", false);',
  'user_pref("browser.newtabpage.enabled", false);',
  'user_pref("browser.startup.homepage", "about:blank");'
].join('\n'));
const browser = spawn(process.env.FIREFOX ?? 'firefox', ['--headless', '--no-remote', '--profile', profile, '--marionette', 'about:blank'], {
  env: { ...process.env, MOZ_DISABLE_CONTENT_SANDBOX: '1' }, stdio: ['ignore', 'ignore', 'pipe']
});
let stderr = ''; browser.stderr.on('data', b => { stderr += b; });
let socket;
const delay = ms => new Promise(r => setTimeout(r, ms));
try {
  for (let i = 0; i < 100; i++) {
    try {
      socket = await new Promise((resolve, reject) => {
        const s = net.connect(2829, '127.0.0.1', () => resolve(s)); s.once('error', reject);
      }); break;
    } catch { if (browser.exitCode !== null) throw Error(stderr); await delay(100); }
  }
  assert.ok(socket, 'Marionette unavailable');
  let buffer = Buffer.alloc(0), seq = 0, handshake = false;
  const pending = new Map();
  socket.on('data', chunk => {
    buffer = Buffer.concat([buffer, chunk]);
    for (;;) {
      const colon = buffer.indexOf(58); if (colon < 0) break;
      const size = Number(buffer.subarray(0, colon).toString());
      if (!Number.isInteger(size) || buffer.length < colon + 1 + size) break;
      const msg = JSON.parse(buffer.subarray(colon + 1, colon + 1 + size).toString());
      buffer = buffer.subarray(colon + 1 + size);
      if (!handshake) { handshake = true; continue; }
      const [, id, error, value] = msg;
      const p = pending.get(id); if (p) { pending.delete(id); error ? p.reject(Error(JSON.stringify(error))) : p.resolve(value); }
    }
  });
  const command = (name, params = {}) => new Promise((resolve, reject) => {
    const id = ++seq, data = JSON.stringify([0, id, name, params]);
    const timer = setTimeout(() => { pending.delete(id); reject(Error('Timeout: ' + name)); }, 15000);
    pending.set(id, { resolve: v => { clearTimeout(timer); resolve(v); }, reject: e => { clearTimeout(timer); reject(e); } });
    socket.write(Buffer.byteLength(data) + ':' + data);
  });
  await command('WebDriver:NewSession');
  if (process.env.MEMORY) {
    assert.equal(process.platform, 'linux');
    const pss = async () => {
      const processes = new Map();
      for (const pid of (await readdir('/proc')).filter(x => /^\d+$/.test(x))) {
        try {
          const stat = await readFile('/proc/' + pid + '/stat', 'utf8');
          const fields = stat.slice(stat.lastIndexOf(')') + 2).split(' ');
          processes.set(Number(pid), Number(fields[1]));
        } catch {}
      }
      const tree = new Set([browser.pid]);
      for (let changed = true; changed;) {
        changed = false;
        for (const [pid, parent] of processes) if (tree.has(parent) && !tree.has(pid)) { tree.add(pid); changed = true; }
      }
      let kb = 0, count = 0;
      for (const pid of tree) {
        try {
          const data = await readFile('/proc/' + pid + '/smaps_rollup', 'utf8');
          const match = data.match(/^Pss:\s+(\d+) kB/m);
          if (match) { kb += Number(match[1]); count++; }
        } catch {}
      }
      return { kb, count };
    };
    await delay(1000);
    const baseline = await pss();
    assert.ok(baseline.count > 0, 'PSS unavailable');
    let peak = baseline.kb, running = true;
    const sampling = (async () => {
      while (running) { const sample = await pss(); peak = Math.max(peak, sample.kb); await delay(50); }
    })();
    const prototype = new URL('/modern/prototype.html', url);
    prototype.search = new URLSearchParams({ size: '500', framework: process.env.FRAMEWORK ?? 'Svelte', engine: process.env.ENGINE ?? 'cytoscape' });
    await command('WebDriver:Navigate', { url: prototype.href });
    const script = async script => (await command('WebDriver:ExecuteScript', { script, args: [], newSandbox: false })).value;
    let status = '';
    for (let i=0;i<300;i++) {
      status = await script('return document.querySelector("#status")?.textContent || ""');
      if (status.startsWith('Render listo')) break;
      await delay(50);
    }
    assert.ok(status.startsWith('Render listo'), status);
    await delay(500); running = false; await sampling;
    console.log(JSON.stringify({ framework: process.env.FRAMEWORK ?? 'Svelte', engine: process.env.ENGINE ?? 'cytoscape', size: 500, baselinePssKiB: baseline.kb, sampledPeakPssKiB: peak }));
  } else if (process.env.COMPARE) {
    const measurements = [];
    for (const size of [6, 100, 500]) {
      const prototype = new URL('/modern/prototype.html', url);
      prototype.searchParams.set('size', String(size));
      await command('WebDriver:Navigate', { url: prototype.href });
      const script = async script => (await command('WebDriver:ExecuteScript', { script, args: [], newSandbox: false })).value;
      await script('window.cspViolations=[]; document.addEventListener("securitypolicyviolation",e=>window.cspViolations.push(e.violatedDirective+":"+e.blockedURI)); return true');
      for (const framework of ['Svelte', 'Vue']) for (const engine of ['cytoscape', 'g6']) {
        const times = [];
        for (let i = 0; i < 5; i++) {
          await script('const f=document.querySelector("#framework"), e=document.querySelector("#engine"); f.value=' + JSON.stringify(framework) + '; e.value=' + JSON.stringify(engine) + '; e.dispatchEvent(new Event("change")); return true');
          let status = '';
          for (let j = 0; j < 300; j++) {
            status = await script('return document.querySelector("#status").textContent');
            if (status.startsWith('Render listo') || status.startsWith('Error')) break;
            await delay(50);
          }
          assert.ok(status.startsWith('Render listo'), framework + ' ' + engine + ': ' + status);
          assert.ok(await script('return document.querySelectorAll("canvas").length') > 0);
          times.push(Number(status.match(/[\d.]+/)[0]));
        }
        measurements.push({ size, framework, engine, timesMs: times });
      }
      const violations = await script('return window.cspViolations');
      assert.deepEqual(violations, [], 'CSP violations');
      const resources = await script('return performance.getEntriesByType("resource").map(e=>e.name)');
      assert.ok(resources.every(name => new URL(name).origin === url.origin), 'External prototype resource');
    }
    console.log(JSON.stringify(measurements, null, 2));
  } else {
  await command('WebDriver:Navigate', { url: url.href });
  const script = async script => (await command('WebDriver:ExecuteScript', { script, args: [], newSandbox: false })).value;
  let state;
  for (let i = 0; i < 100; i++) {
    state = await script('return {text: document.body.innerText, canvas: document.querySelectorAll("canvas").length, error: document.querySelector("[role=alert]")?.textContent || ""}');
    if (state.error || (state.text.includes('Grupos') && state.canvas)) break;
    await delay(200);
  }
  assert.equal(state.error, '', state.text);
  assert.ok(state.text.includes('Grupos'), state.text);
  assert.ok(state.canvas > 0, 'Graph canvas missing: ' + state.text);
  console.log('Arquitectura y grafo visibles:', state.canvas, 'canvas');
  const waitFor = async (expression) => {
    for (let i=0;i<100;i++) { if (await script('return Boolean(' + expression + ')')) return; await delay(100); }
    throw Error('No se cumplió: ' + expression + '\n' + await script('return document.body.innerText'));
  };
  if (process.env.DEPTH_PATH) {
    const setDepth = async value => {
      await script('const s=document.querySelector(".workspace select"); s.value=' + JSON.stringify(String(value)) + '; s.dispatchEvent(new Event("change",{bubbles:true})); return true');
      await waitFor('document.querySelector(".workspace .panel")?.getAttribute("aria-busy") === "false"');
    };
    const hasPath = 'Array.from(document.querySelectorAll(".workspace .items button")).some(b=>b.textContent.includes(' + JSON.stringify(process.env.DEPTH_PATH) + '))';
    await setDepth(1);
    assert.equal(await script('return Boolean(' + hasPath + ')'), false, 'Deep group visible at level 1');
    await setDepth(3);
    await waitFor(hasPath);
    const parentPath = process.env.DEPTH_PATH.split('/').slice(0, -1).join('/');
    await script('const item=Array.from(document.querySelectorAll(".workspace .items li")).find(li=>li.querySelector("button")?.textContent.trim().startsWith(' + JSON.stringify(parentPath + ' ·') + ')); if(!item) throw Error("parent missing"); item.querySelectorAll("button")[1].click(); return true');
    await waitFor('Array.from(document.querySelectorAll(".crumbs button")).some(b=>b.textContent.trim() === ' + JSON.stringify(parentPath.split('/').at(-1)) + ')');
    await script('document.querySelector(".crumbs button").click(); return true');
    await waitFor(hasPath);
    console.log('Profundidad 1 y 3 verificadas:', process.env.DEPTH_PATH);
  }
  const click = async text => {
    await script('const b=Array.from(document.querySelectorAll("button")).find(b=>b.textContent.includes(' + JSON.stringify(text) + ') && !b.disabled); if(!b) throw Error("button missing"); b.focus(); b.click(); return true');
  };
  const resources = await script('return performance.getEntriesByType("resource").map(e=>e.name)');
  assert.ok(resources.every(name => new URL(name).origin === url.origin), 'External resource');
  assert.ok(await script('return document.querySelector("a.skip-link")?.getAttribute("href") === "#contenido" && !!document.querySelector("main#contenido")'));
  assert.ok(await script('return !!document.querySelector("nav[aria-label=Vistas] button[aria-current=page]")'));
  assert.ok(await script('return !!document.querySelector("[role=status]") && !!document.querySelector("[role=alert]")'));
  const unnamed = await script(`return Array.from(document.querySelectorAll('input:not([type=hidden]),select,button')).filter(e => {
    const name = e.getAttribute('aria-label') || e.getAttribute('aria-labelledby') || Array.from(e.labels || []).map(l=>l.textContent).join(' ') || (e.tagName === 'BUTTON' ? e.textContent : '');
    return !name.trim();
  }).map(e=>e.outerHTML.slice(0,160))`);
  assert.deepEqual(unnamed, [], 'Controls without accessible names');
  await script('document.querySelector(".skip-link").focus(); return true');
  await command('WebDriver:PerformActions', { actions: [{ type: 'key', id: 'keyboard', actions: [
    { type: 'keyDown', value: '\uE007' }, { type: 'keyUp', value: '\uE007' }
  ] }] });
  assert.ok(await script('return document.activeElement.id === "contenido"'));

  await script('Array.from(document.querySelectorAll("button")).find(b=>b.textContent.includes("Investigación e impacto")).focus(); return true');
  await command('WebDriver:PerformActions', { actions: [{ type: 'key', id: 'keyboard', actions: [
    { type: 'keyDown', value: '\uE007' }, { type: 'keyUp', value: '\uE007' }
  ] }] });
  await waitFor('document.querySelector("input[required]") && document.body.innerText.includes("Localizar")');
  const term = process.env.SEARCH ?? 'welcome';
  await script('const i=document.querySelector(".workspace form input"); i.value=' + JSON.stringify(term) + '; i.dispatchEvent(new Event("input",{bubbles:true})); return true');
  await click('Localizar');
  await waitFor('Array.from(document.querySelectorAll(".items button")).some(b=>b.textContent.includes(' + JSON.stringify(term) + '))');
  await click(term);
  await waitFor('document.body.innerText.includes("Investigar símbolo")');
  await click('Explorar símbolo');
  await waitFor('document.querySelector(".symbol-card-selected")');
  await script('const s=document.querySelector(".workspace select"); s.value="3"; s.dispatchEvent(new Event("change",{bubbles:true})); return true');
  await waitFor('document.querySelector(".symbol-map")?.getAttribute("aria-busy") === "false"');
  await click('Investigación e impacto');

  await click('Impacto');
  await waitFor('document.body.innerText.includes("Impacto potencial") || document.body.innerText.includes("Elemento seleccionado")');
  await click('Flujo candidato');
  await waitFor('document.body.innerText.includes("Candidato seleccionado")');
  await click('Revisiones');
  await waitFor('document.body.innerText.includes("Crear grupo")');
  await script('const labels=Array.from(document.querySelectorAll("fieldset")); const inputs=document.querySelectorAll(".workspace form input"); for(const [v,i] of Array.from(inputs).entries()){i.value=["Grupo de prueba","Revisión sintética"][v]; i.dispatchEvent(new Event("input",{bubbles:true}));} return true');
  await click('Crear grupo');
  await waitFor('document.querySelector("fieldset")');
  await click('Añadir símbolo seleccionado');
  await script('const s=document.querySelector("fieldset select"); s.value="accepted"; s.dispatchEvent(new Event("change",{bubbles:true})); return true');
  await click('Validar y aplicar borrador');
  await waitFor('document.body.innerText.includes("Revisión aplicada a esta sesión")');
  await click('Arquitectura');
  await waitFor('document.body.innerText.includes("Grupo de prueba")');
  await click('Revisiones');
  await waitFor('document.body.innerText.includes("Restablecer sesión")');
  await click('Restablecer sesión');
  await waitFor('document.body.innerText.includes("Revisiones de sesión eliminadas")');
  await click('Comparar y exportar');
  await waitFor('document.body.innerText.includes("Captura anterior")');
  await script('for (const s of document.querySelectorAll(".workspace form select")) { s.value=s.options[1].value; s.dispatchEvent(new Event("change",{bubbles:true})); } return true');
  await script('document.querySelector(".workspace form button").click(); return true');
  await waitFor('document.body.innerText.includes("Nodos ·")');
  assert.ok(await script('return !!document.querySelector("a[download]")'));
  console.log('Búsqueda, impacto, flujo, revisión, comparación y exportación verificados');
  }
  if (process.env.SCREENSHOT) {
    const shot = await command('WebDriver:TakeScreenshot', { full: false });
    await writeFile(process.env.SCREENSHOT, Buffer.from(shot.value, 'base64'));
  }
  await command('WebDriver:DeleteSession');
} finally {
  socket?.destroy(); browser.kill(); await delay(300); await rm(profile, { recursive: true, force: true });
}
