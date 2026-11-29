// Runs `podman compose <args>` when Podman is installed, and `docker compose
// <args>` otherwise. A script rather than shell syntax in mise.toml, so it
// works the same with sh (macOS, Linux) and cmd (Windows).
// Usage: node scripts/compose.mjs up -d
import { spawnSync } from "node:child_process";

const hasPodman = !spawnSync("podman", ["--version"], { stdio: "ignore" }).error;
const engine = hasPodman ? "podman" : "docker";

const result = spawnSync(engine, ["compose", ...process.argv.slice(2)], {
  stdio: "inherit",
});
if (result.error) {
  console.error(`Could not run ${engine}: ${result.error.message}`);
  process.exit(1);
}
process.exit(result.status ?? 1);
