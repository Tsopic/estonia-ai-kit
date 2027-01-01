#!/usr/bin/env node
import { parseArgs } from 'node:util';
import { readFile, writeFile } from 'node:fs/promises';
import { plan } from './plan.js';
import { prepare, compare } from './micro.js';
import { status, portal } from './register.js';
import { safeError } from './tools.js';

const help = `rik annual <command> [--output NEW_FILE]
  portal                                            Show official portal entry URL
  status --company CODE --start YYYY-MM-DD --end YYYY-MM-DD
  receipt --company CODE --start YYYY-MM-DD --end YYYY-MM-DD --output NEW_FILE
  prepare --file REPORT.json                         Signed integer cents to whole euros
  plan --file REPORT.json --draft SECTION.json      Plan empty fields, exit 2 on conflict
  compare --file REPORT.json --observed PORTAL.json  Check read-back, exit 2 on mismatch
Use --file - to read the report from stdin. JSON output. No signing or submission.
receipt saves the public Kehtiv status only. Exit 2 for an unknown status.`;

async function main() {
  const [area, action, ...args] = process.argv.slice(2);
  if (!area || area === '--help' || (area === 'annual' && (!action || action === '--help'))) {
    console.log(help);
    return;
  }
  if (area !== 'annual') throw new Error('Invalid command');
  const required: Record<string, string[]> = {
    portal: [],
    status: ['company', 'start', 'end'],
    receipt: ['company', 'start', 'end', 'output'],
    prepare: ['file'],
    plan: ['file', 'draft'],
    compare: ['file', 'observed'],
  };
  if (!Object.hasOwn(required, action)) throw new Error('Invalid command');
  const keys = new Set([...required[action], 'output']);
  const { values, tokens } = parseArgs({
    args,
    tokens: true,
    options: Object.fromEntries([...keys].map((k) => [k, { type: 'string' as const }])),
  });
  if (tokens.length !== Object.keys(values).length || required[action].some((k) => !values[k]))
    throw new Error('Invalid flags');
  let result: unknown;
  if (action === 'portal') result = { portal };
  else if (action === 'status' || action === 'receipt') {
    const record = await status({
      registryCode: values.company,
      start: values.start,
      end: values.end,
    });
    if (action === 'receipt' && record.state !== 'VALID') {
      console.error('No unique Kehtiv record for this period. No receipt written.');
      process.exitCode = 2;
      return;
    }
    if (record.state === 'UNKNOWN') process.exitCode = 2;
    result = record;
  } else {
    const input = JSON.parse(
      values.file === '-' ? await readStdin() : await readFile(String(values.file), 'utf8')
    );
    if (action === 'prepare') result = prepare(input);
    else if (action === 'plan') {
      const proposal = await plan({
        report: input,
        draft: JSON.parse(await readFile(String(values.draft), 'utf8')),
      });
      if (proposal.conflicts.length) process.exitCode = 2;
      result = proposal;
    } else {
      const observed = JSON.parse(await readFile(String(values.observed), 'utf8'));
      const check = compare({ report: input, observed });
      if (!check.matches) process.exitCode = 2;
      result = check;
    }
  }
  const json = JSON.stringify(result, null, 2) + '\n';
  if (values.output) await writeFile(String(values.output), json, { mode: 0o600, flag: 'wx' });
  else process.stdout.write(json);
}
async function readStdin() {
  process.stdin.setEncoding('utf8');
  let text = '';
  for await (const chunk of process.stdin) text += chunk;
  return text;
}
main().catch((e) => {
  console.error(e?.code === 'EEXIST' ? 'Output already exists. Choose a new file.' : safeError(e));
  console.error('Run rik annual --help for usage.');
  process.exitCode = 1;
});
