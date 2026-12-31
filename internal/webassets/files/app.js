"use strict";
const $ = id => document.getElementById(id);
const token = document.querySelector('meta[name="codeatlas-token"]').content;
let snapshot = "", selected = "", scan = "", nextSearch = -1, nextNeighbor = -1;
let nodes = new Map(), edges = new Map(), epoch = 0;
const ns = "http://www.w3.org/2000/svg";
function showError(error) { $("error").textContent = error ? String(error.message || error) : ""; }
async function request(path, body) {
  const options = body === undefined ? {} : {method:"POST", headers:{"Content-Type":"application/json","X-CodeAtlas-Token":token}, body:JSON.stringify(body)};
  const res = await fetch("/api/v1/" + path, options);
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data;
}
function operation(name, params = {}) {
  const query = new URLSearchParams();
  Object.entries(params).forEach(([k,v]) => { if (v !== "" && v !== undefined) query.set(k,String(v)); });
  return request("snapshots/" + encodeURIComponent(snapshot) + "/" + name + "?" + query);
}
function buttonItem(list, text, action) {
  const li = document.createElement("li"), b = document.createElement("button");
  b.type = "button"; b.textContent = text; b.addEventListener("click", () => guarded(action));
  li.append(b); list.append(li);
}
async function guarded(fn) { try { showError(null); await fn(); } catch (e) { showError(e); } }
function resetView() {
  epoch++; nodes.clear(); edges.clear(); selected = ""; nextNeighbor = -1;
  $("inspector").textContent = "Selecciona un nodo o una relación para ver sus datos y evidencias.";
  $("expand").disabled = $("impact").disabled = true; $("next-neighbors").hidden = true;
  $("exploration").replaceChildren(); render();
}
async function refresh(preferred) {
  const data = await request("snapshots");
  $("snapshots").replaceChildren(new Option("Selecciona una captura",""));
  $("before").replaceChildren(); $("after").replaceChildren();
  for (const s of data.snapshots) {
    const label = s.rootPath + " · " + new Date(s.createdAt).toLocaleString();
    $("before").add(new Option(label,s.id)); $("after").add(new Option(label,s.id));
    $("snapshots").add(new Option(s.rootPath + " · " + new Date(s.createdAt).toLocaleString() + (s.complete ? "" : " · parcial"),s.id));
  }
  if (data.snapshots.length > 1) $("before").selectedIndex = 1;
  $("diff-results").replaceChildren(); $("diff-summary").textContent = ""; $("diff-more").hidden = true;
  if (preferred) $("snapshots").value = preferred;
  else if (snapshot) $("snapshots").value = snapshot;
  if (!$("snapshots").value && data.snapshots.length) $("snapshots").selectedIndex = 1;
  await changeSnapshot();
  if (data.issues.length) showError(new Error(data.issues.length + " snapshots no se pudieron leer."));
}
async function changeSnapshot() {
  snapshot = $("snapshots").value; resetView(); $("results").replaceChildren(); $("more").hidden = true;
  $("summary").textContent = "";
  if (!snapshot) return;
  const current = snapshot;
  const data = await request("snapshots/" + encodeURIComponent(current));
  if (snapshot !== current) return;
  $("summary").textContent = data.rootPath + (data.complete ? "" : " · análisis parcial") + " · " + data.diagnostics.length + " diagnósticos";
  $("kind").value = "Project";
  await search(0);
  if (snapshot === current && !$("results").children.length) { $("kind").value = ""; await search(0); }
}
async function search(offset) {
  if (!snapshot) return;
  const current = snapshot;
  const data = await operation("nodes",{query:$("query").value,kind:$("kind").value,offset,limit:50});
  if (current !== snapshot) return;
  if (!offset) $("results").replaceChildren();
  for (const n of data.nodes) buttonItem($("results"),n.kind + " · " + n.name + (n.path ? " · " + n.path : ""), () => selectNode(n));
  nextSearch = data.nextOffset; $("more").hidden = nextSearch < 0;
}
function selectNode(n) {
  if (!nodes.has(n.id) && nodes.size >= 150) throw new Error("Vista limitada a 150 nodos. Limpia la vista para continuar.");
  nodes.set(n.id,n); selected = n.id; nextNeighbor = -1;
  $("next-neighbors").hidden = true; $("inspector").textContent = JSON.stringify(n,null,2);
  $("expand").disabled = $("impact").disabled = false; render();
}
async function expand(offset = 0) {
  if (!selected) return;
  const current = selected, version = epoch;
  const data = await operation("neighbors",{node:current,direction:$("direction").value,kind:$("edge-kind").value,resolution:$("resolution").value,offset,limit:30});
  if (current !== selected || version !== epoch) return;
  let limited = false;
  const allowed = new Set(nodes.keys());
  for (const n of data.nodes) {
    if (allowed.has(n.id) || nodes.size < 150) { nodes.set(n.id,n); allowed.add(n.id); }
    else limited = true;
  }
  for (const e of data.edges) {
    if (edges.size >= 350) { limited = true; break; }
    if (allowed.has(e.source) && (!e.target || allowed.has(e.target))) edges.set(e.id,e);
  }
  nextNeighbor = limited ? -1 : data.nextOffset;
  $("next-neighbors").hidden = nextNeighbor < 0; render();
  if (limited) showError(new Error("Vista limitada. Limpia la vista para continuar."));
}
function svg(tag,attrs,text) {
  const e = document.createElementNS(ns,tag);
  Object.entries(attrs).forEach(([k,v]) => e.setAttribute(k,String(v)));
  if (text !== undefined) e.textContent = text;
  return e;
}
function activate(el,fn) {
  el.setAttribute("tabindex","0"); el.setAttribute("role","button");
  el.addEventListener("click",fn);
  el.addEventListener("keydown",e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); fn(); } });
}
function render() {
  const canvas = $("graph"); canvas.replaceChildren();
  const list = [...nodes.values()].filter(n => n.id !== selected);
  if (nodes.has(selected)) list.unshift(nodes.get(selected));
  const positions = new Map();
  list.forEach((n,i) => {
    if (!i) { positions.set(n.id,[450,270]); return; }
    const ring = Math.floor((i-1)/24), slot = (i-1)%24;
    const count = Math.min(24,list.length-1-ring*24);
    const angle = 2*Math.PI*slot/count - Math.PI/2;
    const radius = 105 + ring*22;
    positions.set(n.id,[450+Math.cos(angle)*Math.min(390,radius*1.7),270+Math.sin(angle)*Math.min(230,radius)]);
  });
  for (const e of edges.values()) {
    const a = positions.get(e.source), b = positions.get(e.target);
    if (!a || !b) continue;
    const line = svg("line",{x1:a[0],y1:a[1],x2:b[0],y2:b[1],class:"edge " + e.resolution,"aria-label":e.kind});
    activate(line,() => { $("inspector").textContent = JSON.stringify(e,null,2); });
    canvas.append(line);
  }
  for (const n of list) {
    const [x,y] = positions.get(n.id);
    const group = svg("g",{class:"node" + (n.id === selected ? " selected" : ""),"aria-label":n.name});
    group.append(svg("circle",{cx:x,cy:y,r:9}),svg("text",{x:x+13,y:y+4},n.name.length > 22 ? n.name.slice(0,21)+"…" : n.name));
    activate(group,() => selectNode(n)); canvas.append(group);
  }
  $("view-status").textContent = nodes.size + " nodos · " + edges.size + " relaciones. Selecciona un nodo para expandirlo.";
}
async function explore(type, offset = 0) {
  if (!snapshot || (type === "impact" && !selected)) return;
  const current = snapshot, node = selected;
  const data = await operation(type,{node:type === "impact" ? node : undefined,kind:$("edge-kind").value,probable:$("probable").checked,offset:type === "cycles" ? offset : undefined});
  if (current !== snapshot || (type === "impact" && selected !== node)) return;
  const list = $("exploration");
  if (!offset) list.replaceChildren();
  if (type === "cycles") {
    for (const c of data.cycles) buttonItem(list,"Ciclo · " + c.nodes.length + " nodos",async () => {
      const n = await operation("node",{id:c.nodes[0]}); selectNode(n);
      $("inspector").textContent = JSON.stringify(c,null,2);
    });
    if (!data.total) list.textContent = "No hay ciclos con estos filtros.";
    if (data.nextOffset >= 0) {
      const li = document.createElement("li"), b = document.createElement("button");
      b.textContent = "Más ciclos";
      b.onclick = () => guarded(async () => { li.remove(); await explore("cycles",data.nextOffset); });
      li.append(b); list.append(li);
    }
  } else {
    for (const v of data.visits) buttonItem(list,v.depth + " · " + v.node.name + " · " + v.confidence,async () => {
      selectNode(v.node);
      if (v.viaEdge) {
        const edge = await operation("edge",{id:v.viaEdge});
        $("inspector").textContent = JSON.stringify({visit:v,edge},null,2);
      }
    });
    if (data.truncated) list.append(document.createTextNode("Resultado truncado."));
  }
}
async function poll(id) {
  while (scan === id) {
    const job = await request("scans/" + encodeURIComponent(id));
    $("progress").textContent = job.state + " · " + job.phase + (job.error ? " · " + job.error : "");
    if (["completed","failed","cancelled"].includes(job.state)) {
      scan = ""; $("cancel").disabled = true;
      if (job.snapshotId) await refresh(job.snapshotId);
      return;
    }
    await new Promise(resolve => setTimeout(resolve,600));
  }
}
$("scan-form").addEventListener("submit",e => { e.preventDefault(); guarded(async () => {
  if (scan) return;
  const job = await request("scans",{root:$("root").value});
  scan = job.id; $("cancel").disabled = false; await poll(scan);
}); });
$("cancel").onclick = () => guarded(async () => { if (scan) await request("scans/" + encodeURIComponent(scan) + "/cancel",{}); });
$("refresh").onclick = () => guarded(() => refresh());
$("snapshots").onchange = () => guarded(changeSnapshot);
$("search-form").onsubmit = e => { e.preventDefault(); guarded(() => search(0)); };
$("more").onclick = () => guarded(() => search(nextSearch));
$("reset").onclick = resetView;
$("expand").onclick = () => guarded(() => expand());
$("next-neighbors").onclick = () => guarded(() => expand(nextNeighbor));
$("cycles").onclick = () => guarded(() => explore("cycles"));
$("impact").onclick = () => guarded(() => explore("impact"));
$("cycles").disabled = false;
guarded(() => refresh());

// The relationship list also exposes unresolved references, which have no
// second endpoint to draw on the canvas.
function renderRelations() {
  const list = $("relations"); list.replaceChildren();
  for (const e of edges.values()) {
    if (e.source !== selected && e.target !== selected) continue;
    buttonItem(list,e.kind + " · " + e.resolution + " · " + (e.reference || e.target || "sin destino"),async () => {
      $("inspector").textContent = JSON.stringify(e,null,2);
    });
  }
}
const originalRender = render;
render = function() { originalRender(); renderRelations(); };

const canvas = $("graph");
let view = [0,0,900,540], drag = null;
function setView() { canvas.setAttribute("viewBox",view.join(" ")); }
function point(x,y) {
  const p = canvas.createSVGPoint(); p.x=x; p.y=y;
  return p.matrixTransform(canvas.getScreenCTM().inverse());
}
canvas.addEventListener("wheel",e => {
  e.preventDefault();
  const p = point(e.clientX,e.clientY), factor = e.deltaY > 0 ? 1.15 : 1/1.15;
  const width = Math.max(225,Math.min(1800,view[2]*factor)), scale=width/view[2];
  view = [p.x-(p.x-view[0])*scale,p.y-(p.y-view[1])*scale,width,width*0.6]; setView();
},{passive:false});
canvas.addEventListener("pointerdown",e => {
  if (e.target !== canvas || e.button !== 0) return;
  drag = {x:e.clientX,y:e.clientY,view:[...view]}; canvas.setPointerCapture(e.pointerId);
});
canvas.addEventListener("pointermove",e => {
  if (!drag) return;
  const rect = canvas.getBoundingClientRect(), scale = drag.view[2]/rect.width;
  view = [drag.view[0]-(e.clientX-drag.x)*scale,drag.view[1]-(e.clientY-drag.y)*scale,drag.view[2],drag.view[3]]; setView();
});
for (const event of ["pointerup","pointercancel","lostpointercapture"]) canvas.addEventListener(event,() => { drag=null; });
$("fit").onclick = () => { view=[0,0,900,540]; setView(); };

$("export").onclick = () => guarded(async () => {
  if (!snapshot) throw new Error("Selecciona una captura.");
  const a = document.createElement("a");
  a.href = "/api/v1/snapshots/" + encodeURIComponent(snapshot) + "/export?format=" + encodeURIComponent($("export-format").value);
  a.download = ""; document.body.append(a); a.click(); a.remove();
});
let comparisonKey = "";
async function comparePage(offset = 0) {
  const before = $("before").value, after = $("after").value, allow = $("different-roots").checked;
  if (!before || !after) throw new Error("Selecciona dos capturas.");
  const key = [before,after,allow].join(":");
  if (offset && key !== comparisonKey) throw new Error("La selección cambió. Compara de nuevo.");
  const query = new URLSearchParams({before,after,allowDifferentRoots:String(allow),offset:String(offset),limit:"50"});
  const data = await request("diff?" + query);
  if (key !== [$("before").value,$("after").value,$("different-roots").checked].join(":")) return;
  comparisonKey = key;
  const list = $("diff-results");
  if (!offset) list.replaceChildren();
  const counts = c => "+" + c.added + " / −" + c.removed + " / ~" + c.changed;
  $("diff-summary").textContent = "Nodos " + counts(data.nodeCounts) + " · Relaciones " + counts(data.edgeCounts) +
    (data.warnings.length ? " · " + data.warnings.join(" · ") : "");
  for (const [group, label] of [["nodes","Nodo"],["edges","Relación"]]) {
    for (const [type, action] of [["added","Añadido"],["removed","Eliminado"],["changed","Cambiado"]]) {
      for (const item of data[group][type]) buttonItem(list,label + " · " + action + " · " + (item.name || item.kind || item.id),async () => {
        $("inspector").textContent = JSON.stringify(item,null,2);
      });
    }
  }
  $("diff-more").hidden = data.nextOffset < 0;
  $("diff-more").onclick = () => guarded(() => comparePage(data.nextOffset));
}
$("compare").onclick = () => guarded(() => comparePage());
