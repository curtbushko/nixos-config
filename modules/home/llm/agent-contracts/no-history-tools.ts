import { Type } from '@sinclair/typebox';
import { runCurrentBash } from './no-history-tools.mjs';
export default function noHistoryTools(pi) {
  pi.registerTool({
    name: 'bash',
    label: 'Bash (no history)',
    description: 'Run Bash in the current workspace. Returns at most 8 KiB of output in memory; discarded output is not logged. Optional timeout is in seconds. Use ownership scripts for current state and skill-template checkboxes.',
    parameters: Type.Object({ command: Type.String(), timeout: Type.Optional(Type.Number({ exclusiveMinimum: 0 })) }),
    async execute(_id, args, signal, _onUpdate, ctx) {
      const result = await runCurrentBash(args.command, { cwd: ctx.cwd, timeout: args.timeout, signal });
      const text = `${result.output}${result.truncated ? '\n[Earlier output discarded; no log saved.]' : ''}\n[Exit ${result.exitCode}${result.timedOut ? ', timed out' : ''}]`;
      return { content: [{ type: 'text', text }], details: undefined, isError: result.exitCode !== 0 };
    },
  });
}
