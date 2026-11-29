import { readFileSync, statSync, watch } from 'node:fs';
import { dirname, isAbsolute, join } from 'node:path';

// A current wake marker is a hint, not an event queue or business-state writer.
export default function currentNotifications(pi, dependencies = {}) {
  const read = dependencies.read ?? ((path) => readFileSync(path, 'utf8'));
  const stat = dependencies.stat ?? statSync;
  const watchDirectory = dependencies.watch ?? watch;
  let watcher;
  let context;
  let directory;
  let active = false;
  let queued;
  let observed;
  const json = (path) => {
    try { return JSON.parse(read(path)); } catch { return null; }
  };
  // Match the scripts' identifier contract without coercion or partial matches.
  const validRunID = (value) => typeof value === 'string' && value.length <= 80
    && /^[a-zA-Z0-9]/.test(value) && !/[^a-zA-Z0-9._-]/.test(value);
  const stamp = () => {
    try { return stat(join(directory, 'wake')).mtimeMs; } catch { return null; }
  };
  const scan = () => {
    if (!active) return;
    const current = stamp();
    if (current === null || current === observed || queued) return;
    observed = current;
    queued = context.role === 'coordinator'
      ? 'Current owned state changed. Run agent-coordinate collect --wait 0s; inspect only current state and template checkbox results.'
      : 'Current coordinator input changed. Run agent-work receive; follow only the current assigned input.';
    pi.sendUserMessage(queued, { deliverAs: 'followUp' });
  };
  pi.on('session_start', () => {
    watcher?.close();
    watcher = undefined;
    active = false;
    queued = undefined;
    const path = dependencies.contextFile ?? process.env.AGENT_CONTEXT_FILE;
    if (!path || !isAbsolute(path)) return;
    context = json(path);
    if (context?.retention !== 'current' || !['coordinator', 'skill'].includes(context.role)
      || !validRunID(context.runID)) return;
    directory = dirname(path);
    active = true;
    observed = stamp();
    try {
      watcher = watchDirectory(directory, (_event, name) => { if (!name || String(name) === 'wake') scan(); });
      watcher.on?.('error', () => { /* Scripts still support bounded waits. */ });
    } catch { /* No activity log; scripts still support bounded waits. */ }
    scan();
  });
  pi.on('message_start', ({ message }) => {
    if (queued && message.role === 'user' && message.content?.length === 1
      && message.content[0].type === 'text' && message.content[0].text === queued) {
      queued = undefined;
    }
  });
  pi.on('agent_before_settle', (_event, ctx) => {
    if (!active) return;
    const state = json(join(directory, 'state.json'));
    if (validRunID(state?.workflow?.runID) && state.workflow.runID === context.runID
      && ['completed', 'failed', 'cancelled'].includes(state.workflow.state)) {
      ctx.shutdown();
      return;
    }
    scan();
  });
  pi.on('session_shutdown', () => {
    active = false;
    watcher?.close();
    watcher = undefined;
    queued = undefined;
    observed = undefined;
  });
}
