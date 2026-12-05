import assert from "node:assert/strict";
import test from "node:test";
import { spawnSync } from "node:child_process";
import actorUI from "../agent-contracts/pi-actor-ui.mjs";

test("native UI finishes only after automatic work settles", async () => {
  const handlers = new Map();
  actorUI({ on: (event, handler) => handlers.set(event, handler) });
  let shutdowns = 0;
  const ctx = { shutdown: () => shutdowns++ };
  assert.equal(handlers.has("agent_end"), false, "agent_end can precede retries");
  assert.equal(shutdowns, 0);
  handlers.get("message_end")({ message: { role: "assistant", stopReason: "stop" } });
  await handlers.get("agent_settled")({ aborted: false }, ctx);
  assert.equal(shutdowns, 1, "a finished assignment must not leave Pi waiting for input");
});

for (const [name, reasons, aborted, expected] of [
  ["success", ["stop"], false, 0],
  ["recovered error", ["error", "stop"], false, 0],
  ["provider error", ["error"], false, 1],
  ["token limit", ["length"], false, 1],
  ["escape after submission", ["stop"], true, 1],
  ["no final assistant", [], false, 1],
]) {
  test(`${name} preserves the managed process outcome`, () => {
    const source = `
      import actorUI from ${JSON.stringify(new URL("../agent-contracts/pi-actor-ui.mjs", import.meta.url).href)};
      const handlers = new Map();
      actorUI({ on: (name, handler) => handlers.set(name, handler) });
      for (const stopReason of ${JSON.stringify(reasons)}) {
        handlers.get("message_end")?.({ message: { role: "assistant", stopReason } });
      }
      handlers.get("agent_settled")({ aborted: ${aborted} }, { shutdown: () => process.exit(0) });
    `;
    const result = spawnSync(process.execPath, ["--input-type=module", "-e", source]);
    assert.equal(result.status, expected, result.stderr.toString());
  });
}
