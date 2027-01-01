import { plan, planInput } from './plan.js';
import type { Tool } from '@modelcontextprotocol/sdk/types.js';
import { z } from 'zod';
import { zodToJsonSchema } from 'zod-to-json-schema';
import { compare, compareInput, prepare, report } from './micro.js';
import { AnnualError, period, status } from './register.js';

function tool(name: string, description: string, schema: z.ZodTypeAny): Tool {
  const { $schema, ...input } = zodToJsonSchema(schema, { $refStrategy: 'none' });
  return {
    name,
    description,
    inputSchema: input as Tool['inputSchema'],
    annotations: {
      readOnlyHint: true,
      openWorldHint: name === 'get_annual_report_status' || name === 'plan_micro_report_fields',
    },
  };
}
export const annualTools = [
  tool(
    'get_annual_report_status',
    'Check a public RIK card for one exact period. VALID means Kehtiv. No access to private drafts.',
    period
  ),
  tool(
    'prepare_micro_report',
    'Offline Estonian calendar-year micro report, scheme 1. Signed integer cents, one activity, no dividends. Returns whole-euro portal fields and a proposal. Does not upload.',
    report
  ),
  tool(
    'plan_micro_report_fields',
    'Plan typing into empty editable fields of a single verified browser draft section. Supply snapshot refs and current values (null only for a blank). Checks live public status. No edits, navigation or submission.',
    planInput
  ),
  tool(
    'compare_micro_report',
    'Compare prepared figures to independently read portal fields in whole euros. Never signs or files.',
    compareInput
  ),
];

export function runAnnual(name: string, input: unknown) {
  switch (name) {
    case 'get_annual_report_status':
      return status(input);
    case 'prepare_micro_report':
      return prepare(input);
    case 'plan_micro_report_fields':
      return plan(input);
    case 'compare_micro_report':
      return compare(input);
    default:
      throw new Error('Unsupported annual report operation');
  }
}

// Never echo input data, filenames, URLs from redirects or raw portal content.
export function safeError(e: unknown) {
  if (e instanceof z.ZodError)
    return 'Invalid or missing field: ' + (e.issues[0]?.path.join('.') || 'input');
  if (e instanceof AnnualError) return e.message;
  return 'Annual report operation failed. Check input, connectivity and registry availability.';
}
