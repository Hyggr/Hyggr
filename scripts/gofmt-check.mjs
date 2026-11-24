// Fails, listing the files, when any Go file in the current directory is not
// formatted with gofmt. Used by `mise run check:server` (and CI).
import { spawnSync } from "node:child_process";

const result = spawnSync("gofmt", ["-l", "."], { encoding: "utf8" });
if (result.error) {
  console.error(`Could not run gofmt: ${result.error.message}`);
  process.exit(1);
}
process.stderr.write(result.stderr);
if (result.status !== 0) process.exit(result.status ?? 1);

const files = result.stdout.trim();
if (files) {
  console.log(files);
  process.exit(1);
}
