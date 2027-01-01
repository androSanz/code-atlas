package analyzer

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"codeatlas/internal/domain"
	"codeatlas/internal/scanner"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func analyzeFixture(t *testing.T, root string) domain.Graph {
	t.Helper()
	inv, err := scanner.Discover(context.Background(), root, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	graph, err := Analyze(context.Background(), root, inv)
	if err != nil {
		t.Fatal(err)
	}
	return graph
}

func findNode(g domain.Graph, kind, name, file string) string {
	for _, n := range g.Nodes {
		if n.Kind == kind && n.QualifiedName == name && n.Path == file {
			return n.ID
		}
	}
	return ""
}

func findEdge(g domain.Graph, kind, source, target, resolution string) bool {
	for _, e := range g.Edges {
		if e.Kind == kind && e.Source == source && e.Target == target && e.Resolution == resolution {
			return true
		}
	}
	return false
}

func TestAnalyzeModulesSymbolsAndEvidence(t *testing.T) {
	files := map[string]string{
		"tsconfig.json": `{"compilerOptions":{"baseUrl":".","paths":{"@/*":["src/*"]}}}`,
		"package.json":  `{"name":"app","dependencies":{"some-lib":"^1"}}`,
		"src/greet.ts": `export interface Greeter { run(): string }
export function greet(name: string) { return "Hi " + name; }`,
		"src/util.ts":   `export const utility = () => 1;`,
		"src/barrel.ts": `export { greet as hello } from "./greet.js";`,
		"src/app.ts": `import { hello } from "./barrel";
import type { Greeter } from "./greet";
import { utility } from "@/util";
import lib from "some-lib";
export class Service implements Greeter {
  run(): string { hello("Ada"); utility(); return this.work(); }
  work(): string { return "ok"; }
}
export function make() { return new Service(); }`,
		"src/main.js": `import { greet } from "./greet.js"; export function start() { return greet("JS"); }`,
	}
	root := fixture(t, files)
	g := analyzeFixture(t, root)
	if !g.Complete {
		t.Fatalf("incomplete: %+v", g.Diagnostics)
	}
	service := findNode(g, "Class", "Service", "src/app.ts")
	run := findNode(g, "Method", "Service.run", "src/app.ts")
	work := findNode(g, "Method", "Service.work", "src/app.ts")
	greeter := findNode(g, "Interface", "Greeter", "src/greet.ts")
	greet := findNode(g, "Function", "greet", "src/greet.ts")
	utility := findNode(g, "Function", "utility", "src/util.ts")
	makeID := findNode(g, "Function", "make", "src/app.ts")
	start := findNode(g, "Function", "start", "src/main.js")
	for name, id := range map[string]string{"service": service, "run": run, "work": work, "greeter": greeter, "greet": greet, "utility": utility, "make": makeID, "start": start} {
		if id == "" {
			t.Errorf("missing %s; nodes: %+v", name, g.Nodes)
		}
	}
	for _, tc := range []struct{ kind, source, target, status string }{
		{"IMPLEMENTS", service, greeter, "confirmed"},
		{"CALLS", run, greet, "confirmed"},
		{"CALLS", run, utility, "confirmed"},
		{"CALLS", run, work, "probable"},
		{"CALLS", makeID, service, "confirmed"},
		{"CALLS", start, greet, "confirmed"},
	} {
		if !findEdge(g, tc.kind, tc.source, tc.target, tc.status) {
			t.Errorf("missing edge %+v; edges: %+v", tc, g.Edges)
		}
	}
	external := false
	for _, n := range g.Nodes {
		if n.Kind == "ExternalDependency" && n.Name == "some-lib" {
			external = true
		}
	}
	if !external {
		t.Error("missing declared external dependency")
	}
	nodes := map[string]bool{}
	for _, n := range g.Nodes {
		nodes[n.ID] = true
	}
	for _, e := range g.Edges {
		if !nodes[e.Source] || (e.Target != "" && !nodes[e.Target]) || len(e.Evidence) == 0 {
			t.Fatalf("invalid edge: %+v", e)
		}
		if e.Resolution == "confirmed" && (e.Target == "" || e.Confidence != "high") {
			t.Fatalf("invalid certainty: %+v", e)
		}
		for _, ev := range e.Evidence {
			src, ok := files[ev.Path]
			if !ok || ev.Range.StartByte < 0 || ev.Range.EndByte > len(src) || ev.Range.EndByte < ev.Range.StartByte || ev.Range.StartLine < 1 || ev.Detector == "" {
				t.Fatalf("invalid evidence: %+v", ev)
			}
		}
	}
	if second := analyzeFixture(t, root); !reflect.DeepEqual(g, second) {
		t.Fatal("graph is not deterministic")
	}
}

func TestUncertainAndShadowedReferences(t *testing.T) {
	root := fixture(t, map[string]string{
		"a.ts": `export function work() {}
export function f(work: () => void) { work(); missing(); }
export class A { run() { this.work(); } work() {} }
import { x } from "./ambiguous";
import { nope } from "./absent";
import type { A as OnlyType } from "./a";
function invalid() { new OnlyType(); }`,
		"ambiguous.ts": "export const x = 1;",
		"ambiguous.js": "export const x = 2;",
		"broken.ts":    "export function broken( {",
		"dynamic.js":   `function f(require, name) { require("./a"); import(name); }`,
	})
	g := analyzeFixture(t, root)
	if g.Complete {
		t.Fatal("syntax errors should mark graph partial")
	}
	f := findNode(g, "Function", "f", "a.ts")
	if f == "" {
		t.Fatal("missing f")
	}
	for _, e := range g.Edges {
		if e.Source == f && e.Kind == "CALLS" && e.Resolution != "unresolved" {
			t.Errorf("shadowed or missing call resolved: %+v", e)
		}
	}
	var ambiguous, shadowed, dynamic, typeOnly bool
	for _, e := range g.Edges {
		for _, ev := range e.Evidence {
			ambiguous = ambiguous || strings.Contains(ev.Reason, "multiple candidates")
			shadowed = shadowed || strings.Contains(ev.Reason, "shadowed")
		}
		dynamic = dynamic || (e.Kind == "IMPORTS" && e.Reference == "<dynamic>" && e.Resolution == "unresolved")
		typeOnly = typeOnly || (e.Kind == "CALLS" && e.Reference == "OnlyType" && e.Resolution == "unresolved")
	}
	if !ambiguous || !shadowed || !dynamic || !typeOnly {
		t.Fatalf("missing uncertainty markers: %v %v %v %v; %+v", ambiguous, shadowed, dynamic, typeOnly, g.Edges)
	}
}

func TestReexportsCyclesAndChangedFiles(t *testing.T) {
	root := fixture(t, map[string]string{
		"a.ts": `export * from "./b"; export function a() {}`,
		"b.ts": `export * from "./a"; export function b() {}`,
		"c.ts": `import { b } from "./a"; export function c() { b(); }`,
	})
	g := analyzeFixture(t, root)
	c, b := findNode(g, "Function", "c", "c.ts"), findNode(g, "Function", "b", "b.ts")
	if !findEdge(g, "CALLS", c, b, "confirmed") {
		t.Fatalf("reexport not resolved: %+v", g.Edges)
	}
	inv, err := scanner.Discover(context.Background(), root, scanner.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "b.ts"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	g, err = Analyze(context.Background(), root, inv)
	if err != nil || g.Complete {
		t.Fatalf("expected partial graph: %+v, %v", g.Diagnostics, err)
	}
	found := false
	for _, d := range g.Diagnostics {
		found = found || (d.Path == "b.ts" && d.Code == "file_changed_or_unreadable")
	}
	if !found {
		t.Fatal("missing changed-file diagnostic")
	}
}

func TestCommonJSAndConservativeBindings(t *testing.T) {
	root := fixture(t, map[string]string{
		"lib.cjs":    `function greet() {} module.exports = { greet };`,
		"single.cjs": `module.exports = () => 1;`,
		"app.js": `const { greet } = require("./lib.cjs");
const single = require("./single.cjs");
export function run() { greet(); single(); }`,
		"class.ts":  `export class C {}`,
		"types.ts":  `export type { C } from "./class";`,
		"use.ts":    `import { C } from "./types"; function make() { return new C(); }`,
		"mutate.ts": `let f = () => 1; f = other; function run() { f(); }`,
	})
	g := analyzeFixture(t, root)
	run := findNode(g, "Function", "run", "app.js")
	greet := findNode(g, "Function", "greet", "lib.cjs")
	single := findNode(g, "Function", "default", "single.cjs")
	if !findEdge(g, "CALLS", run, greet, "confirmed") || !findEdge(g, "CALLS", run, single, "confirmed") {
		t.Fatalf("CommonJS resolution failed: %+v", g.Edges)
	}
	makeID := findNode(g, "Function", "make", "use.ts")
	mutated := findNode(g, "Function", "run", "mutate.ts")
	for _, e := range g.Edges {
		if e.Kind == "CALLS" && (e.Source == makeID || e.Source == mutated) && e.Resolution == "confirmed" {
			t.Fatalf("unsafe confirmed call: %+v", e)
		}
	}
}

func TestNearestProjectAndReferences(t *testing.T) {
	root := fixture(t, map[string]string{
		"package.json":    `{"name":"root","dependencies":{"lib":"1"}}`,
		"tsconfig.json":   `{"references":[{"path":"./z"}]}`,
		"z/package.json":  `{"name":"child","dependencies":{"child-lib":"2"}}`,
		"z/tsconfig.json": `{"compilerOptions":{"baseUrl":".","paths":{"@/*":["src/*"]}}}`,
		"z/src/util.ts":   `export function util() {}`,
		"z/app.ts":        `import { util } from "@/util"; import x from "child-lib"; function run() { util(); }`,
	})
	g := analyzeFixture(t, root)
	run := findNode(g, "Function", "run", "z/app.ts")
	util := findNode(g, "Function", "util", "z/src/util.ts")
	if !findEdge(g, "CALLS", run, util, "confirmed") {
		t.Fatalf("nearest tsconfig not used: %+v", g.Edges)
	}
	rootProject := findNode(g, "Project", ".", "package.json")
	child := findNode(g, "Project", "z", "z/package.json")
	if rootProject == "" || child == "" || !findEdge(g, "PROJECT_REFERENCES", rootProject, child, "confirmed") {
		t.Fatalf("missing project reference: %+v", g.Edges)
	}
	var childExternal bool
	for _, n := range g.Nodes {
		if n.Kind == "ExternalDependency" && n.Name == "child-lib" {
			childExternal = true
		}
	}
	if !childExternal {
		t.Fatal("missing child package dependency")
	}
}

func TestNamespaceTypesAndRuntimeHeritage(t *testing.T) {
	root := fixture(t, map[string]string{
		"types.ts": `export interface Shape {} export class Base {}`,
		"app.ts": `import * as Types from "./types";
import type { Base } from "./types";
export class Good implements Types.Shape {}
export class Bad extends Base {}`,
	})
	g := analyzeFixture(t, root)
	good := findNode(g, "Class", "Good", "app.ts")
	bad := findNode(g, "Class", "Bad", "app.ts")
	shape := findNode(g, "Interface", "Shape", "types.ts")
	base := findNode(g, "Class", "Base", "types.ts")
	if !findEdge(g, "IMPLEMENTS", good, shape, "confirmed") {
		t.Fatalf("namespace type not resolved: %+v", g.Edges)
	}
	if findEdge(g, "EXTENDS", bad, base, "confirmed") {
		t.Fatal("type-only import used as runtime superclass")
	}
}

func TestAmbiguousExtensionAndUnknownStar(t *testing.T) {
	root := fixture(t, map[string]string{
		"lib.ts":    `export function f() {}`,
		"lib.js":    `export function f() {}`,
		"barrel.ts": `export * from "./lib.js"; export * from "unknown";`,
		"app.ts":    `import { f } from "./barrel"; function run() { f(); }`,
	})
	g := analyzeFixture(t, root)
	run := findNode(g, "Function", "run", "app.ts")
	for _, e := range g.Edges {
		if e.Source == run && e.Kind == "CALLS" && e.Resolution != "unresolved" {
			t.Fatalf("ambiguous call resolved: %+v", e)
		}
	}
}

func TestLexicalCallContexts(t *testing.T) {
	root := fixture(t, map[string]string{"a.ts": `
function yes() {}
function no() {}
export function run(flag: boolean) {
 if (flag) { yes(); } else { no(); }
 return flag ? yes() : no();
}
`})
	g := analyzeFixture(t, root)
	counts := map[string]int{}
	for _, e := range g.Edges {
		if e.Kind != "CALLS" {
			continue
		}
		for _, ev := range e.Evidence {
			for _, c := range ev.Context {
				if c.Range.EndByte <= c.Range.StartByte {
					t.Fatal("invalid branch range")
				}
				counts[c.Kind]++
			}
		}
	}
	if counts["then"] != 2 || counts["else"] != 2 {
		t.Fatalf("contexts: %+v", counts)
	}
}
