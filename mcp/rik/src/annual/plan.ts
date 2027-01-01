import { z } from 'zod';
import { prepare, report } from './micro.js';
import { AnnualError, company, date, status } from './register.js';

const balance = [
  'cash',
  'investments',
  'liabilities',
  'capital',
  'unpaidCapital',
  'retained',
  'profit',
];
const income = ['sales', 'operatingExpenses', 'investmentResult', 'otherFinance'];
const sections = {
  balance: balance.flatMap((k) => ['current.' + k, 'previous.' + k]),
  income: income.flatMap((k) => ['current.' + k, 'previous.' + k]),
  notes: ['employees', 'correctionNote'],
  activity: ['activityCode', 'activitySalesEUR'],
  proposal: [
    'proposal.retainedEUR',
    'proposal.profitEUR',
    'proposal.dividendsEUR',
    'proposal.closingEUR',
  ],
};

export const draft = z
  .object({
    registryCode: company,
    start: date,
    end: date,
    template: z.literal('MICRO_EUR_SCHEME_1'),
    previousStart: date,
    previousEnd: date,
    state: z.literal('EDITABLE_DRAFT'),
    matchingDrafts: z.literal(1),
    section: z.enum(['balance', 'income', 'notes', 'activity', 'proposal']),
    fields: z
      .array(
        z
          .object({
            key: z.string().min(1).max(64),
            ref: z.string().regex(/^[A-Za-z0-9_-]{1,100}$/),
            value: z.union([z.number().int().safe(), z.string().max(4000), z.null()]),
          })
          .strict()
      )
      .min(1)
      .max(32),
  })
  .strict();
export const planInput = z.object({ report, draft }).strict();

// Only propose edits for observed, editable inputs in a single fresh browser snapshot.
// Never return selectors supplied by the page or navigation/signature actions.
export async function plan(input: unknown) {
  const { report: data, draft: view } = planInput.parse(input);
  const { forms } = prepare(data);
  for (const key of ['registryCode', 'start', 'end', 'previousStart', 'previousEnd'] as const) {
    if (view[key] !== forms[key]) throw new AnnualError('Draft identity or period mismatch');
  }
  const seen = new Set<string>(),
    refs = new Set<string>();
  const edits = [],
    conflicts: string[] = [];
  for (const field of view.fields) {
    const { key, ref, value } = field;
    if (!sections[view.section].includes(key) || seen.has(key) || refs.has(ref))
      throw new AnnualError('Ambiguous or unsupported draft field');
    seen.add(key);
    refs.add(ref);
    const expected = key
      .split('.')
      .reduce<unknown>((a, k) => (a as Record<string, unknown>)[k], forms);
    if (value === expected) continue;
    if (value !== null || expected === null) {
      conflicts.push(key);
      continue;
    }
    edits.push({ key, ref, value: expected });
  }
  const record = await status({
    registryCode: forms.registryCode,
    start: forms.start,
    end: forms.end,
  });
  if (record.state !== 'NOT_FILED')
    throw new AnnualError('No unique unfiled period on the registry card');
  return {
    registryCode: record.registryCode,
    name: record.name,
    start: record.start,
    end: record.end,
    section: view.section,
    checkedAt: record.checkedAt,
    conflicts,
    edits: conflicts.length ? [] : edits,
    scope: 'OBSERVED_INPUTS_ONLY',
    saved: false,
  };
}
