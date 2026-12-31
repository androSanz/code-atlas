const test = require("node:test");
const assert = require("node:assert/strict");
const {nodeInfo,wrapText,layoutDiagram,connectionPath,connectionDirection} = require("./files/diagram.js");

test("descriptions and wrapped labels", () => {
  assert.equal(nodeInfo({kind:"Class"})[0],"Clase");
  assert.ok(nodeInfo({kind:"Unknown"})[1]);
  assert.deepEqual(wrapText("one two three four",8,2),["one two","three f…"]);
});

test("cards follow direction and show contained members", () => {
  const nodes = new Map([
    ["class",{id:"class",kind:"Class",name:"Example",path:"a.ts"}],
    ["method",{id:"method",kind:"Method",name:"run"}],
    ["caller",{id:"caller",kind:"Function",name:"call"}]
  ]);
  const edges = new Map([
    ["contains",{source:"class",target:"method",kind:"CONTAINS"}],
    ["calls",{source:"caller",target:"class",kind:"CALLS"}]
  ]);
  const {cards,bounds} = layoutDiagram(nodes,edges,"class");
  const root = cards.get("class"), caller = cards.get("caller"), method = cards.get("method");
  assert.ok(caller.x < root.x && root.x < method.x);
  assert.equal(root.members[0].id,"method");
  assert.equal(root.memberCount,1);
  assert.ok(bounds.width > root.width);
  assert.equal(connectionDirection(edges.get("calls"),"class"),"incoming");
  assert.equal(connectionDirection(edges.get("contains"),"class"),"outgoing");
  assert.match(connectionPath(caller,root),/^M .* C /);
  assert.match(connectionPath(root,root),/^M .* C /);
});

test("large and cyclic diagrams do not overlap cards", () => {
  const nodes = new Map(), edges = new Map();
  for (let i=0;i<150;i++) nodes.set(String(i),{id:String(i),kind:i%2?"Class":"Function",name:"Node "+i,path:"long/path/file.ts"});
  for (let i=0;i<150;i++) edges.set(String(i),{source:String(i),target:String((i+1)%150),kind:"REFERENCES"});
  const {cards} = layoutDiagram(nodes,edges,"0");
  const all = [...cards.values()];
  for (let i=0;i<all.length;i++) for (let j=i+1;j<all.length;j++) {
    const a=all[i], b=all[j];
    assert.ok(a.x+a.width <= b.x || b.x+b.width <= a.x || a.y+a.height <= b.y || b.y+b.height <= a.y);
  }
  assert.equal(layoutDiagram(new Map(),new Map(),"").cards.size,0);
});
