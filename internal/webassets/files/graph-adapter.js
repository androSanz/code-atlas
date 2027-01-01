"use strict";
// Renderer boundary. Features provide view DTOs and selection callbacks.
function createGraphAdapter(canvas, makeSVG, activateNode) {
function render(data, openGroup) {
  canvas.replaceChildren();
  const positions = new Map();
  const cols = 3, width = 280, height = 64, gap = 24;
  const rows = Math.max(1,Math.ceil(data.groups.length / cols));
  canvas.setAttribute("viewBox","0 0 900 " + (rows * (height + gap) + gap));
  data.groups.forEach((g,i) => positions.set(g.id,{
    x:12 + (i % cols) * (width + gap), y:gap + Math.floor(i / cols) * (height + gap)
  }));
  for (const d of data.dependencies) {
    const a=positions.get(d.source), b=positions.get(d.target);
    if (!a || !b || d.source===d.target) continue;
    const line=makeSVG("line",{x1:a.x+width/2,y1:a.y+height/2,x2:b.x+width/2,y2:b.y+height/2,
      stroke:"#547fa8","stroke-width":2,"stroke-dasharray":Object.keys(d.counts).some(k=>k.endsWith(":probable")) ? "5 4" : "none"});
    const title=makeSVG("title",{},Object.entries(d.counts).map(([k,v])=>k+" "+v).join(", "));
    line.append(title); canvas.append(line);
  }
  for (const g of data.groups) {
    const p=positions.get(g.id), card=makeSVG("g",{"aria-label":g.name,role:"button"});
    card.append(makeSVG("rect",{x:p.x,y:p.y,width,height,rx:6,fill:"#20354a",stroke:"#78a5cd"}));
    card.append(makeSVG("text",{x:p.x+12,y:p.y+25,fill:"#ffffff","font-size":15},g.name.length>31 ? g.name.slice(0,30)+"…" : g.name));
    card.append(makeSVG("text",{x:p.x+12,y:p.y+47,fill:"#c3d7e8","font-size":12},g.directMembers+" archivos · "+g.children+" subgrupos"));
    activateNode(card,() => openGroup(g));
    canvas.append(card);
  }
}

$("invest-run").onclick = () => guarded(async () => {
  if (!snapshot) throw new Error("Selecciona una captura.");
  const intent=$("invest-intent").value;
  if (intent!=="locate" && !selected) throw new Error("Selecciona un símbolo en el grafo.");
  const data=await operation("investigation",{intent,focus:selected,text:$("invest-text").value,depth:2,limit:100,direction:intent==="impact"?"in":"both"});
  const list=$("invest-results");list.replaceChildren();
  list.append(data.warning + (data.truncated ? " Resultado truncado." : ""));
  for (const r of data.results) buttonItem(list,r.node.name+" · "+r.reason,() => {selectNode(r.node);inspectValue(r,"Contexto y evidencia del recorrido");});
});
$("flow-run").onclick = () => guarded(async () => {
  if (!snapshot || !selected) throw new Error("Selecciona un símbolo en el grafo.");
  const data=await operation("flow",{entry:selected,depth:3,limit:100});
  const list=$("invest-results");list.replaceChildren(data.warning);
  if (data.truncated) list.append(" Resultado truncado.");
  for (const edge of [...data.edges,...data.unresolved]) buttonItem(list,edge.kind+" · "+edge.resolution,() => inspectValue(edge,"Candidato estático"));
});

return {
  setData: render,
  fit() { canvas.setAttribute("preserveAspectRatio","xMidYMid meet"); },
  destroy() { canvas.replaceChildren(); }
};
}
