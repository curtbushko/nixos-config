// Native Pi rendering with an engine-owned, single-assignment lifetime.
export default function actorUI(pi) {
  let stopReason;
  pi.on("message_end", ({ message }) => {
    if (message.role === "assistant") stopReason = message.stopReason;
  });
  // agent_end can precede automatic retries/recovery. Wait for final settlement.
  pi.on("agent_settled", (event, ctx) => {
    if (event.aborted || stopReason !== "stop") {
      // Pi's orderly interactive shutdown explicitly exits 0. Preserve failure
      // at Node's exit boundary so a prior submission cannot mask an abort/error.
      process.once("exit", () => { process.exitCode = 1; });
    }
    ctx.shutdown();
  });
}
