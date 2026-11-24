// Waits until Synapse answers on http://127.0.0.1:8008/health, for at most
// 90 seconds. Used by `mise run setup-all` between `up` and `dev`.
const url = "http://127.0.0.1:8008/health";
const deadline = Date.now() + 90_000;

console.log("Waiting for Synapse...");
while (Date.now() < deadline) {
  try {
    const res = await fetch(url);
    if (res.ok) process.exit(0);
  } catch {
    // Not up yet: the connection is refused while Synapse starts.
  }
  await new Promise((resolve) => setTimeout(resolve, 1000));
}
console.error(`Synapse did not answer on ${url} within 90 seconds.`);
process.exit(1);
