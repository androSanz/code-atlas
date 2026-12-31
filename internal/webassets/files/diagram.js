"use strict";

// Descriptions are based on the observed node kind. No source code is evaluated.
const kindInfo = {
  Project:["Proyecto","Agrupación de archivos de un proyecto."],
  Module:["Módulo","Unidad de código con importaciones y exportaciones."],
  File:["Archivo","Archivo de código o configuración analizado."],
  Class:["Clase","Clase declarada en el código."],
  Interface:["Interfaz","Contrato de tipos declarado en el código."],
  Method:["Método","Función asociada a una clase u objeto."],
  Function:["Función","Bloque de código declarado como función."],
  Property:["Propiedad","Miembro de datos de una clase u objeto."],
  Variable:["Variable","Nombre asociado a un valor."],
  Type:["Tipo","Declaración de tipo."],
  Enum:["Enumeración","Conjunto de valores enumerados."],
  ExternalDependency:["Dependencia externa","Dependencia declarada o referenciada desde el proyecto."]
};
function nodeInfo(node) {
  return kindInfo[node.kind] || [node.kind,"Elemento del grafo."];
}
function shorten(value,limit) {
  const chars = Array.from(String(value || ""));
  return chars.length > limit ? chars.slice(0,limit-1).join("") + "…" : chars.join("");
}
function wrapText(value,limit,maxLines) {
  const chars = Array.from(String(value || ""));
  const lines = [];
  while (chars.length && lines.length < maxLines) {
    if (chars.length <= limit) { lines.push(chars.join("")); break; }
    if (lines.length === maxLines-1) { lines.push(shorten(chars.join(""),limit)); break; }
    let cut = chars.slice(0,limit+1).lastIndexOf(" ");
    if (cut < limit/2) cut = limit;
    lines.push(chars.splice(0,cut).join(""));
    if (chars[0] === " ") chars.shift();
  }
  return lines;
}
function cardData(node, members) {
  const [kind,description] = nodeInfo(node);
  const details = wrapText(description,32,2);
  const location = node.path ? node.path + (node.range ? ":" + node.range.startLine : "") : "";
  const paths = location ? wrapText(location,32,2) : [];
  const hasMembers = node.kind === "Class" || node.kind === "Interface";
  const visibleMembers = hasMembers ? members.slice(0,3) : [];
  const height = 52 + details.length*16 + paths.length*15 + (hasMembers ? 28+visibleMembers.length*17 : 0) + 10;
  return {node,kind,details,paths,hasMembers,members:visibleMembers,memberCount:members.length,width:248,height};
}

// Columns follow incoming and outgoing relationships from the selected node.
// Each column is packed using the actual card heights.
function layoutDiagram(nodes, edges, selected) {
  const cards = new Map(), members = new Map(), adjacent = new Map();
  for (const edge of edges.values()) {
    if (!edge.target || !nodes.has(edge.source) || !nodes.has(edge.target)) continue;
    if (!adjacent.has(edge.source)) adjacent.set(edge.source,[]);
    if (!adjacent.has(edge.target)) adjacent.set(edge.target,[]);
    adjacent.get(edge.source).push([edge.target,1]);
    adjacent.get(edge.target).push([edge.source,-1]);
    if (edge.kind === "CONTAINS") {
      if (!members.has(edge.source)) members.set(edge.source,new Set());
      members.get(edge.source).add(edge.target);
    }
  }
  for (const n of nodes.values()) {
    const children = [...(members.get(n.id) || [])].map(id => nodes.get(id)).filter(Boolean)
      .sort((a,b) => a.name.localeCompare(b.name) || a.id.localeCompare(b.id));
    cards.set(n.id,cardData(n,children));
  }
  if (!cards.size) return {cards,bounds:{x:0,y:0,width:1,height:1}};
  const root = cards.has(selected) ? selected : cards.keys().next().value;
  const columns = new Map([[root,0]]), queue = [root];
  for (let i=0;i<queue.length;i++) {
    for (const [id,step] of adjacent.get(queue[i]) || []) {
      if (columns.has(id)) continue;
      columns.set(id,Math.max(-3,Math.min(3,columns.get(queue[i])+step)));
      queue.push(id);
    }
  }
  for (const id of cards.keys()) if (!columns.has(id)) columns.set(id,0);
  const groups = new Map();
  for (const id of [root,...[...cards.keys()].filter(id => id !== root)]) {
    const col = columns.get(id);
    if (!groups.has(col)) groups.set(col,[]);
    groups.get(col).push(cards.get(id));
  }
  let minX=Infinity,minY=Infinity,maxX=-Infinity,maxY=-Infinity;
  for (const [col,group] of groups) {
    const total = group.reduce((sum,c) => sum+c.height,0) + (group.length-1)*32;
    let y = -total/2;
    for (const card of group) {
      card.x = col*340; card.y = y; y += card.height+32;
      minX=Math.min(minX,card.x); minY=Math.min(minY,card.y);
      maxX=Math.max(maxX,card.x+card.width); maxY=Math.max(maxY,card.y+card.height);
    }
  }
  return {cards,bounds:{x:minX-36,y:minY-36,width:maxX-minX+72,height:maxY-minY+72}};
}

function connectionDirection(edge,selected) {
  return edge.target === selected && edge.source !== selected ? "incoming" : "outgoing";
}
function connectionPath(a,b) {
  if (a === b) {
    const x=a.x+a.width, y=a.y+a.height/2;
    return "M "+x+" "+y+" C "+(x+55)+" "+(y-45)+" "+(x+55)+" "+(y+45)+" "+x+" "+(y+12);
  }
  if (a.x !== b.x) {
    const right = b.x > a.x;
    const x1 = a.x+(right?a.width:0), x2 = b.x+(right?0:b.width);
    const y1 = a.y+a.height/2, y2 = b.y+b.height/2, mid = (x1+x2)/2;
    return "M "+x1+" "+y1+" C "+mid+" "+y1+" "+mid+" "+y2+" "+x2+" "+y2;
  }
  const down = b.y > a.y;
  const x1=a.x+a.width/2, x2=b.x+b.width/2;
  const y1=a.y+(down?a.height:0), y2=b.y+(down?0:b.height);
  const bend=a.x+a.width+22;
  return "M "+x1+" "+y1+" C "+bend+" "+y1+" "+bend+" "+y2+" "+x2+" "+y2;
}
if (typeof module !== "undefined" && module.exports) {
  module.exports = {nodeInfo,shorten,wrapText,cardData,layoutDiagram,connectionPath,connectionDirection};
}
