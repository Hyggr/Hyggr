// Updates nix/hashes.json, the hashes of the Go modules and the web app's
// packages that the Nix package (nix/package.nix) pins. CI runs it, so nobody
// has to; it needs Nix. Builds each set of dependencies and, when Nix reports a
// different hash, writes that one in.
// Usage: node scripts/nix-hash.mjs
import { spawnSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";

const file = new URL("../nix/hashes.json", import.meta.url);
const parts = {
  go: ".#hyggr.server.goModules",
  pnpm: ".#hyggr.web.pnpmDeps",
};

const hashes = JSON.parse(readFileSync(file, "utf8"));
let changed = false;
for (const [name, attr] of Object.entries(parts)) {
  const result = spawnSync(
    "nix",
    ["--extra-experimental-features", "nix-command flakes", "build", "--no-link", attr],
    { encoding: "utf8" },
  );
  if (result.error) {
    console.error(`Could not run nix: ${result.error.message}`);
    process.exit(1);
  }
  if (result.status === 0) {
    console.log(`${name}: up to date`);
    continue;
  }
  const got = result.stderr.match(/got:\s+(sha256-\S+)/);
  if (!got) {
    process.stderr.write(result.stderr);
    console.error(`${name}: the build failed for another reason (above)`);
    process.exit(1);
  }
  console.log(`${name}: ${hashes[name]} -> ${got[1]}`);
  hashes[name] = got[1];
  changed = true;
  // The next build reads the file, so write it now.
  writeFileSync(file, JSON.stringify(hashes, null, 2) + "\n");
}
if (!changed) console.log("nix/hashes.json is up to date");
