import { spawn } from 'node:child_process';

// Pi's stock bash tool spools large output to a temporary .log. Managed agents
// instead retain only a bounded in-memory tail; no output file is ever created.
export function runCurrentBash(command, { cwd, timeout, signal } = {}) {
  if (timeout !== undefined && (!Number.isFinite(timeout) || timeout <= 0)) throw new Error('Positive timeout required');
  return new Promise((resolve, reject) => {
    if (signal?.aborted) { reject(new Error('Cancelled')); return; }
    const child = spawn('bash', ['--noprofile', '--norc', '-c', command], {
      cwd, detached: process.platform !== 'win32', stdio: ['ignore', 'pipe', 'pipe'],
      env: { ...process.env, HISTFILE: '/dev/null', BASH_ENV: '/dev/null' },
    });
    let tail = Buffer.alloc(0);
    let bytes = 0;
    let timedOut = false;
    let cancelled = false;
    let timer;
    let stopping;
    const collect = (chunk) => {
      bytes += chunk.length;
      tail = Buffer.concat([tail, chunk]);
      if (tail.length > 8192) tail = tail.subarray(-8192);
    };
    const kill = (name) => {
      if (!child.pid) return;
      try { process.kill(process.platform === 'win32' ? child.pid : -child.pid, name); } catch (error) { if (error.code !== 'ESRCH') throw error; }
    };
    const stop = () => {
      stopping ??= new Promise((done) => {
        kill('SIGTERM');
        // Shell close does not establish that its process group has exited.
        setTimeout(() => { kill('SIGKILL'); done(); }, 200);
      });
    };
    const cancel = () => { cancelled = true; stop(); };
    const cleanup = () => {
      clearTimeout(timer);
      signal?.removeEventListener('abort', cancel);
    };
    child.stdout.on('data', collect);
    child.stderr.on('data', collect);
    child.once('error', (error) => { cleanup(); reject(error); });
    child.once('close', async (code, killedBy) => {
      cleanup();
      await stopping;
      resolve({ output: tail.toString('utf8'), truncated: bytes > tail.length, exitCode: timedOut ? 124 : cancelled ? 130 : code ?? 128, timedOut, cancelled, signal: killedBy });
    });
    signal?.addEventListener('abort', cancel, { once: true });
    if (timeout !== undefined) timer = setTimeout(() => { timedOut = true; stop(); }, timeout * 1000);
  });
}
