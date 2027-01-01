"use strict";
const $ = id => document.getElementById(id);
const token = document.querySelector('meta[name="codeatlas-token"]').content;
let snapshot = "", selected = "", scan = "", nextSearch = -1, nextNeighbor = -1;
let nodes = new Map(), edges = new Map(), epoch = 0;
let seeds = new Set(), expansions = new Map(), refreshing = false;
let camera = {x:0,y:0,zoom:1}, diagram = {cards:new Map(),bounds:{x:0,y:0,width:1,height:1}};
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
  epoch++; nodes.clear(); edges.clear(); seeds.clear(); expansions.clear(); selected = ""; nextNeighbor = -1;
  refreshing = false; $("refresh-graph").disabled = true; camera = {x:0,y:0,zoom:1};
  $("inspector").textContent = "Selecciona un nodo o una relación para ver sus datos y evidencias.";
  $("inspector-description").textContent = "";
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
  await loadArchitecture();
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
  for (const n of data.nodes) buttonItem($("results"),n.kind + " · " + n.name + (n.path ? " · " + n.path : ""), () => {
    selectNode(n);
    if (window.matchMedia("(max-width: 850px)").matches) $("canvas").scrollIntoView({block:"center",behavior:"auto"});
  });
  nextSearch = data.nextOffset; $("more").hidden = nextSearch < 0;
}
function inspectValue(value,description = "") {
  $("inspector").textContent = JSON.stringify(value,null,2);
  $("inspector-description").textContent = description;
}
function selectNode(n) {
  if (refreshing) return;
  if (!nodes.has(n.id) && nodes.size >= 150) throw new Error("Vista limitada a 150 nodos. Limpia la vista para continuar.");
  if (!nodes.has(n.id)) seeds.add(n.id);
  nodes.set(n.id,n); selected = n.id; nextNeighbor = -1;
  $("refresh-graph").disabled = false;
  $("next-neighbors").hidden = true; inspectValue(n,nodeInfo(n)[1]);
  $("expand").disabled = $("impact").disabled = false; render();
}
async function expand(offset = 0) {
  if (!selected || refreshing) return;
  const current = selected, version = epoch;
  const spec = {node:current,direction:$("direction").value,kind:$("edge-kind").value,resolution:$("resolution").value,offset,limit:30};
  const data = await operation("neighbors",spec);
  if (current !== selected || version !== epoch) return;
  const limited = mergeNeighbors(nodes,edges,data);
  // Store the actual request options so refreshing reproduces the visible expansion.
  expansions.set(JSON.stringify(spec),spec);
  nextNeighbor = limited ? -1 : data.nextOffset;
  $("next-neighbors").hidden = nextNeighbor < 0; render();
  if (limited) showError(new Error("Vista limitada. Limpia la vista para continuar."));
}
function mergeNeighbors(targetNodes,targetEdges,data) {
  let limited = false;
  const allowed = new Set(targetNodes.keys());
  for (const n of data.nodes) {
    if (allowed.has(n.id) || targetNodes.size < 150) { targetNodes.set(n.id,n); allowed.add(n.id); }
    else limited = true;
  }
  for (const e of data.edges) {
    if (targetEdges.size >= 350 && !targetEdges.has(e.id)) { limited = true; break; }
    if (allowed.has(e.source) && (!e.target || allowed.has(e.target))) targetEdges.set(e.id,e);
  }
  return limited;
}
async function refreshGraph() {
  if (!snapshot || !selected || refreshing) return;
  const current = snapshot, version = ++epoch, focus = selected;
  refreshing = true; $("refresh-graph").disabled = true;
  $("view-status").textContent = "Actualizando la vista…";
  try {
    const freshNodes = new Map(), freshEdges = new Map();
    for (const id of seeds) {
      const n = await operation("node",{id});
      freshNodes.set(n.id,n);
    }
    for (const spec of expansions.values()) {
      const page = await operation("neighbors",spec);
      mergeNeighbors(freshNodes,freshEdges,page);
    }
    if (current !== snapshot || version !== epoch) return;
    if (!freshNodes.has(focus)) freshNodes.set(focus,await operation("node",{id:focus}));
    if (current !== snapshot || version !== epoch) return;
    nodes = freshNodes; edges = freshEdges;
    inspectValue(nodes.get(focus),nodeInfo(nodes.get(focus))[1]);
    render();
    $("view-status").textContent += " · Vista actualizada.";
  } finally {
    if (version === epoch) {
      refreshing = false; $("refresh-graph").disabled = !selected;
    }
  }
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
const measure = document.createElement("canvas").getContext("2d");
function fitLabel(text,font,width = 224) {
  if (!measure) return shorten(text,25);
  measure.font = font + " system-ui, sans-serif";
  const chars = Array.from(String(text));
  if (measure.measureText(chars.join("")).width <= width) return chars.join("");
  let lo=0, hi=chars.length;
  while (lo < hi) {
    const mid = Math.ceil((lo+hi)/2);
    if (measure.measureText(chars.slice(0,mid).join("")+"…").width <= width) lo=mid;
    else hi=mid-1;
  }
  return chars.slice(0,lo).join("")+"…";
}
function render() {
  const canvas = $("graph"); canvas.replaceChildren();
  diagram = layoutDiagram(nodes,edges,selected);
  const defs = svg("defs",{});
  for (const direction of ["incoming","outgoing"]) {
    const marker = svg("marker",{id:"arrow-"+direction,viewBox:"0 0 10 10",refX:9,refY:5,markerWidth:7,markerHeight:7,orient:"auto-start-reverse"});
    marker.append(svg("path",{d:"M 0 0 L 10 5 L 0 10 z",class:"arrow "+direction}));
    defs.append(marker);
  }
  canvas.append(defs);
  for (const e of edges.values()) {
    const a = diagram.cards.get(e.source), b = diagram.cards.get(e.target);
    if (!a || !b) continue;
    const direction = connectionDirection(e,selected);
    const d = connectionPath(a,b);
    const group = svg("g",{class:"connection "+direction+" "+e.resolution,"aria-label":e.kind+" · "+direction});
    group.append(svg("path",{d,class:"edge-hit"}),svg("path",{d,class:"edge-line","marker-end":"url(#arrow-"+direction+")"}));
    activate(group,() => inspectValue(e,e.kind+" · "+e.resolution+" · "+e.confidence));
    canvas.append(group);
  }
  for (const card of diagram.cards.values()) {
    const n = card.node;
    const group = svg("g",{class:"node-card"+(n.id === selected ? " selected" : ""),transform:"translate("+card.x+" "+card.y+")","aria-label":card.kind+" "+n.name});
    group.append(svg("title",{},n.qualifiedName + (n.path ? " · " + n.path : "")));
    group.append(svg("rect",{width:card.width,height:card.height,rx:9,class:"card-bg"}));
    group.append(svg("text",{x:12,y:19,class:"card-kind"},card.kind));
    group.append(svg("text",{x:12,y:41,class:"card-title"},fitLabel(n.name,"700 17px")));
    group.append(svg("path",{d:"M 0 50 H "+card.width,class:"card-rule"}));
    let y = 66;
    for (const line of card.details) { group.append(svg("text",{x:12,y,class:"card-description"},fitLabel(line,"400 13px"))); y += 16; }
    for (const line of card.paths) { group.append(svg("text",{x:12,y,class:"card-path"},fitLabel(line,"400 12px"))); y += 15; }
    if (card.hasMembers) {
      group.append(svg("path",{d:"M 0 "+(y-4)+" H "+card.width,class:"card-rule"}));
      group.append(svg("text",{x:12,y:y+12,class:"card-kind"},"Miembros visibles · "+card.memberCount));
      y += 28;
      for (const member of card.members) {
        group.append(svg("text",{x:12,y:y+1,class:"card-member"},fitLabel(nodeInfo(member)[0]+" · "+member.name,"400 13px"))); y += 17;
      }
    }
    activate(group,() => selectNode(n)); canvas.append(group);
  }
  focusSelection();
  renderRelations();
  $("view-status").textContent = nodes.size+" nodos · "+edges.size+" relaciones. Selecciona una tarjeta para expandirla.";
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
      inspectValue(c,"Componente con un ciclo.");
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
        inspectValue({visit:v,edge},"Paso del recorrido de impacto.");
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
$("snapshots").onchange = () => guarded(async () => { await changeSnapshot(); await loadArchitecture(); });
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
const canvas = $("graph");
function viewport() { return [Math.max(1,canvas.clientWidth),Math.max(1,canvas.clientHeight)]; }
function setView() {
  const [w,h] = viewport(), vw = w/camera.zoom, vh = h/camera.zoom;
  canvas.setAttribute("viewBox",[camera.x-vw/2,camera.y-vh/2,vw,vh].join(" "));
}
function focusSelection() {
  const card = diagram.cards.get(selected);
  if (card) { camera.x = card.x+card.width/2; camera.y = card.y+card.height/2; }
  setView();
}
function zoomBy(factor,clientX,clientY) {
  const rect = canvas.getBoundingClientRect(), [w,h] = viewport();
  const px = clientX === undefined ? 0 : (clientX-rect.left-w/2);
  const py = clientY === undefined ? 0 : (clientY-rect.top-h/2);
  const old = camera.zoom, next = Math.max(.015,Math.min(2.5,old*factor));
  camera.x += px/old-px/next; camera.y += py/old-py/next; camera.zoom = next; setView();
}
canvas.addEventListener("wheel",e => {
  e.preventDefault(); zoomBy(e.deltaY > 0 ? 1/1.15 : 1.15,e.clientX,e.clientY);
},{passive:false});
let drag = null;
canvas.addEventListener("pointerdown",e => {
  if (e.target !== canvas || e.button !== 0) return;
  drag = {x:e.clientX,y:e.clientY,cx:camera.x,cy:camera.y}; canvas.setPointerCapture(e.pointerId);
});
canvas.addEventListener("pointermove",e => {
  if (!drag) return;
  camera.x = drag.cx-(e.clientX-drag.x)/camera.zoom;
  camera.y = drag.cy-(e.clientY-drag.y)/camera.zoom; setView();
});
for (const event of ["pointerup","pointercancel","lostpointercapture"]) canvas.addEventListener(event,() => { drag=null; });
$("zoom-in").onclick = () => zoomBy(1.25);
$("zoom-out").onclick = () => zoomBy(1/1.25);
$("focus").onclick = () => { camera.zoom = Math.max(.9,camera.zoom); focusSelection(); };
$("fit").onclick = () => {
  const b = diagram.bounds, [w,h] = viewport();
  camera = {x:b.x+b.width/2,y:b.y+b.height/2,zoom:Math.min(1,w/b.width,h/b.height)};
  setView();
};
$("refresh-graph").onclick = () => guarded(refreshGraph);
if (typeof ResizeObserver !== "undefined") new ResizeObserver(setView).observe(canvas);
else window.addEventListener("resize",setView);
setView();
renderRelations();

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
        inspectValue(item,"Cambio entre capturas.");
      });
    }
  }
  $("diff-more").hidden = data.nextOffset < 0;
  $("diff-more").onclick = () => guarded(() => comparePage(data.nextOffset));
}
$("compare").onclick = () => guarded(() => comparePage());

// Structural projection navigation uses the same snapshot as the symbol inspector.
let archParent = "", archTrail = [], archEpoch = 0;
async function loadArchitecture(parent = "", trail = [], offset = 0, dependencyOffset = 0) {
  const version = ++archEpoch, current = snapshot;
  archParent = parent; archTrail = trail;
  for (const id of ["arch-groups","arch-deps","arch-details"]) $(id).replaceChildren();
  $("arch-breadcrumb").textContent = ["Proyecto", ...trail.map(x => x.name)].join(" / ");
  $("arch-status").textContent = "";
  if (!current) return;
  const depth = $("arch-depth").value;
  const params = {depth,parent,offset,dependencyOffset};
  const data = await operation("architecture",params);
  if (version !== archEpoch || current !== snapshot) return;
  $("arch-status").textContent = (data.complete ? "" : "Análisis parcial. ") +
    (data.truncated ? "Vista truncada. " : "") +
    data.unclassified.length + " elementos sin clasificar · " + data.unresolved.length +
    " referencias sin resolver · " + data.cycles.length + " ciclos agregados";
  architectureGraph.setData(data, group => guarded(() => loadArchitecture(group.id,[...trail,group])));
  for (const group of data.groups) buttonItem($("arch-groups"),
    group.name + " · " + group.directMembers + " archivos directos · " + group.children + " subgrupos",
    async () => {
      if (group.id !== data.parent) await loadArchitecture(group.id,[...trail,group]);
      async function showMembers(offset = 0) {
        const members = await operation("architecture",{depth,group:group.id,offset});
        if (current !== snapshot) return;
        if (!offset) $("arch-details").replaceChildren();
        for (const m of members.memberships) buttonItem($("arch-details"),m.path,async () => {
          const n = await operation("node",{id:m.nodeId}); selectNode(n);
        });
        if (members.nextOffset >= 0) buttonItem($("arch-details"),"Más miembros",() => showMembers(members.nextOffset));
      }
      await showMembers();
      buttonItem($("arch-details"),"Impacto potencial del grupo",async () => {
        const result=await operation("investigation",{intent:"impact",focus:group.id,depth:2,limit:100,direction:"in"});
        $("arch-details").replaceChildren(result.warning+(result.truncated?" Resultado truncado.":""));
        for (const item of result.results) buttonItem($("arch-details"),item.node.name+" · "+item.reason,
          () => inspectValue(item,"Camino de impacto potencial"));
      });
    });
  const names = new Map(data.groups.map(g => [g.id,g.name]));
  for (const d of data.dependencies) buttonItem($("arch-deps"),
    (names.get(d.source) || d.source) + " → " + (d.external ? "Externa " + d.target : names.get(d.target) || d.target) +
    " · " + Object.entries(d.counts).map(([k,v]) => k + " " + v).join(", "), async () => {
      $("arch-details").replaceChildren();
      async function showContributions(offset = 0) {
        const contributions = await operation("architecture",{depth,parent,dependency:d.id,offset});
        if (!offset) $("arch-details").replaceChildren();
        for (const id of contributions.edgeIds) buttonItem($("arch-details"),id,async () => {
          const edge = await operation("edge",{id}); inspectValue(edge,"Evidencia de relación original");
        });
        if (contributions.nextOffset >= 0) buttonItem($("arch-details"),"Más contribuciones",() => showContributions(contributions.nextOffset));
      }
      await showContributions();
    });
  if (data.cycles.length) buttonItem($("arch-details"),"Ver ciclos agregados",async () => {
    $("arch-details").replaceChildren();
    for (const cycle of data.cycles) buttonItem($("arch-details"),cycle.map(id=>names.get(id)||id).join(" · "),
      () => inspectValue(cycle,"Ciclo de grupos estructurales"));
  });
  if (data.unresolved.length || data.unclassified.length) buttonItem($("arch-details"),"Inspeccionar elementos sin resolver o clasificar",async () => {
    $("arch-details").replaceChildren();
    for (const id of data.unresolved.slice(0,100)) buttonItem($("arch-details"),"Referencia · "+id,async () => inspectValue(await operation("edge",{id})));
    for (const id of data.unclassified.slice(0,100)) buttonItem($("arch-details"),"Sin clasificar · "+id,async () => inspectValue(await operation("node",{id})));
    if (data.unresolved.length>100 || data.unclassified.length>100) $("arch-details").append("Se muestran los primeros 100 de cada tipo.");
  });
  if (data.nextGroupOffset >= 0) buttonItem($("arch-groups"),"Más grupos",() => loadArchitecture(parent,trail,data.nextGroupOffset,dependencyOffset));
  if (data.nextDependencyOffset >= 0) buttonItem($("arch-deps"),"Más dependencias",() => loadArchitecture(parent,trail,offset,data.nextDependencyOffset));
  if (trail.length) {
    const back = document.createElement("button"); back.textContent = "Volver";
    back.onclick = () => guarded(() => loadArchitecture(trail.length > 1 ? trail[trail.length-2].id : "",trail.slice(0,-1)));
    $("arch-breadcrumb").append(" ",back);
  }
}
$("arch-root").onclick = () => guarded(() => loadArchitecture());
$("arch-depth").onchange = () => guarded(() => loadArchitecture());


const architectureGraph = createGraphAdapter($("arch-graph"),svg,activate);

$("flow-entries").onclick = () => guarded(async () => {
  if (!snapshot) throw new Error("Selecciona una captura.");
  const data=await operation("flow",{entries:true,limit:100});
  const list=$("invest-results");list.replaceChildren("Entradas candidatas por exportación.");
  for (const entry of data.entries) buttonItem(list,entry.node.name+" · "+entry.reason,() => {selectNode(entry.node);inspectValue(entry);});
  if (data.truncated) list.append(" Lista truncada.");
});
