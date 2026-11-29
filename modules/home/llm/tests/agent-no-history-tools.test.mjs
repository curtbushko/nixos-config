import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { setTimeout as delay } from 'node:timers/promises';
import { mkdtemp, readdir } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { runCurrentBash } from '../agent-contracts/no-history-tools.mjs';

test('large command output is bounded in memory, never spooled to a log', async () => {
  const cwd = await mkdtemp(join(tmpdir(), 'agent-no-history-'));
  const result = await runCurrentBash('for ((n=0;n<10000;n++)); do printf "output line %s\\n" "$n"; done', { cwd });
  assert.equal(result.exitCode, 0);
  assert.ok(result.truncated);
  assert.ok(Buffer.byteLength(result.output) < 9000);
  assert.match(result.output, /9999/);
  assert.deepEqual(await readdir(cwd), []);
});
test('failure status and small output remain observable without a saved report', async () => {
  const result = await runCurrentBash('printf problem >&2; exit 7', { cwd: tmpdir() });
  assert.equal(result.exitCode, 7);
  assert.match(result.output, /problem/);
});
test('timeout stops the owned command without a log or orphaned writer', async () => {
  const cwd = await mkdtemp(join(tmpdir(), 'agent-no-history-'));
  const result = await runCurrentBash('sleep 30', { cwd, timeout: 0.05 });
  assert.ok(result.timedOut);
  assert.notEqual(result.exitCode, 0);
  assert.deepEqual(await readdir(cwd), []);
});

function running(pid) {
  try { return !execFileSync('ps', ['-p', String(pid), '-o', 'stat='], { encoding: 'utf8' }).trim().startsWith('Z'); }
  catch { return false; }
}
for (const mode of ['timeout', 'cancel']) {
  test(`${mode}: shell exit zero cannot cancel descendant SIGKILL escalation`, async () => {
    const controller = new AbortController();
    const cancel = mode === 'cancel' ? setTimeout(() => controller.abort(), 200) : undefined;
    let pid;
    try {
      const result = await runCurrentBash(`(trap '' TERM; exec sleep 30) >/dev/null 2>&1 & printf '%s\\n' "$!"; trap 'exit 0' TERM; wait`, {
        timeout: mode === 'timeout' ? 0.2 : undefined, signal: controller.signal,
      });
      pid = Number(result.output.trim());
      assert.ok(Number.isInteger(pid) && pid > 0);
      await delay(350);
      assert.equal(running(pid), false, 'TERM-ignoring descendant survived shell close');
      assert.notEqual(result.exitCode, 0, 'interrupted command must not report success');
      assert.equal(result.timedOut, mode === 'timeout');
      assert.equal(result.cancelled, mode === 'cancel');
    } finally {
      clearTimeout(cancel);
      if (pid && running(pid)) process.kill(pid, 'SIGKILL');
    }
  });
  test(`${mode}: cooperative zero exit still reports interruption as failure`, async () => {
    const controller = new AbortController();
    const cancel = mode === 'cancel' ? setTimeout(() => controller.abort(), 100) : undefined;
    try {
      const result = await runCurrentBash(`trap 'exit 0' TERM; sleep 30`, {
        timeout: mode === 'timeout' ? 0.1 : undefined, signal: controller.signal,
      });
      assert.notEqual(result.exitCode, 0);
      assert.equal(result.timedOut, mode === 'timeout');
      assert.equal(result.cancelled, mode === 'cancel');
    } finally { clearTimeout(cancel); }
  });
}
test('pre-cancelled command never runs', async () => {
  const controller = new AbortController();
  controller.abort();
  await assert.rejects(runCurrentBash('exit 0', { signal: controller.signal }), /Cancelled/);
});
test('spawn failure rejects without hanging', async () => {
  const cwd = await mkdtemp(join(tmpdir(), 'agent-spawn-error-'));
  await assert.rejects(runCurrentBash('exit 0', { cwd: join(cwd, 'missing') }), { code: 'ENOENT' });
});
