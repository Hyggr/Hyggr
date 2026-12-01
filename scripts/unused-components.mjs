// Fails, listing them, when a component in src/components isn't used by the
// app: not imported, directly or through other components, from anything in
// src outside components/ and design/. A component only shown on the design
// board counts as unused. Run from web/ by `mise run check:web` (and CI).
import { readdirSync, readFileSync, statSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";

const src = resolve("src");
const components = join(src, "components");
const design = join(src, "design");

function files(dir) {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return files(path);
    return /\.(svelte|ts|js)$/.test(name) ? [path] : [];
  });
}

// The .svelte files a file imports, as absolute paths.
function imports(file) {
  const code = readFileSync(file, "utf8");
  const found = [];
  for (const m of code.matchAll(/(?:from|import)\s*\(?\s*["']([^"']+\.svelte)["']/g)) {
    if (m[1].startsWith(".")) found.push(resolve(dirname(file), m[1]));
  }
  return found;
}

const inside = (dir, path) => !relative(dir, path).startsWith("..");
const entries = files(src).filter((f) => !inside(components, f) && !inside(design, f));

const used = new Set();
const queue = entries.flatMap(imports);
while (queue.length) {
  const file = queue.pop();
  if (used.has(file) || !inside(components, file)) continue;
  used.add(file);
  queue.push(...imports(file));
}

const unused = files(components).filter((f) => f.endsWith(".svelte") && !used.has(f));
if (unused.length) {
  console.log("Components the app doesn't use (the design board doesn't count):");
  for (const f of unused) console.log(`  ${relative(process.cwd(), f)}`);
  console.log("Use them, or delete them and their samples in src/design/Board.svelte.");
  process.exit(1);
}
