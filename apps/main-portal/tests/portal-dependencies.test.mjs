import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { join, posix } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import ts from "typescript";

const root = fileURLToPath(new URL("../src/", import.meta.url));
const files = new Set(readdirSync(root, { recursive: true })
  .map(path => path.replaceAll("\\", "/"))
  .filter(path => /\.tsx?$/.test(path) && !path.endsWith(".d.ts")));

function runtimeSpecifier(node) {
  if (ts.isCallExpression(node) && node.expression.kind === ts.SyntaxKind.ImportKeyword) {
    const arg = node.arguments[0];
    return arg && ts.isStringLiteralLike(arg) ? arg.text : undefined;
  }
  if (!ts.isImportDeclaration(node) && !ts.isExportDeclaration(node)) return;
  const clause = node.importClause;
  const names = clause?.namedBindings ?? node.exportClause;
  if (node.isTypeOnly || clause?.isTypeOnly) return;
  if (!clause?.name && names?.elements?.length && names.elements.every(item => item.isTypeOnly)) return;
  return node.moduleSpecifier?.text;
}

function runtimeDependencies(file) {
  const code = readFileSync(join(root, file), "utf8");
  const source = ts.createSourceFile(file, code, ts.ScriptTarget.Latest);
  const targets = new Set();
  function visit(node) {
    const spec = runtimeSpecifier(node);
    if (spec?.startsWith(".") || spec?.startsWith("@/")) {
      const base = spec.startsWith("@/") ? spec.slice(2) : posix.join(posix.dirname(file), spec);
      const target = ["", ".ts", ".tsx", "/index.ts", "/index.tsx"].map(suffix => base + suffix).find(path => files.has(path));
      if (target) targets.add(target);
    }
    ts.forEachChild(node, visit);
  }
  visit(source);
  return targets;
}

test("runtime imports including lazy components are acyclic and shared libraries do not import routes", () => {
  const done = new Set();
  const stack = [];
  function visit(file) {
    if (done.has(file)) return;
    assert.ok(!stack.includes(file), [...stack, file].join(" -> "));
    stack.push(file);
    for (const target of runtimeDependencies(file)) {
      assert.ok(!(file.startsWith("lib/") && target.startsWith("app/")), file + " imports " + target);
      visit(target);
    }
    stack.pop();
    done.add(file);
  }
  for (const file of files) visit(file);
});
