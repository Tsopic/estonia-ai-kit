import { z } from 'zod';
import { AnnualError, company, date, portal } from './register.js';

// Integer cents throughout. Bound the sums below Number.MAX_SAFE_INTEGER.
const cents = z.number().int().min(-1e13).max(1e13);
const positive = cents.nonnegative();
const figures = z
  .object({
    cash: positive,
    investments: positive,
    liabilities: positive,
    capital: positive,
    unpaidCapital: cents.nonpositive(),
    retained: cents,
    sales: positive,
    operatingExpenses: cents.nonpositive(),
    investmentResult: cents,
    otherFinance: cents,
    profit: cents,
    assets: positive,
    otherFinanceRoundingEUR: z.union([z.literal(-1), z.literal(1)]).optional(),
  })
  .strict();
const emtak = z.string().regex(/^[0-9]{5}$/);
const count = z.number().int().min(0).max(1e7);
const note = z.string().trim().min(1).max(4000);
export const report = z
  .object({
    registryCode: company,
    year: z.number().int().min(2000).max(2099),
    current: figures,
    previous: figures,
    restated: z.boolean(),
    correctionNote: note.optional(),
    employees: count,
    activityCode: emtak,
    // This template covers the simple case only. Require affirmative verification.
    microEligibilityVerified: z.literal(true),
    continuing: z.literal(true),
    noOffBalanceObligationsOrGuarantees: z.literal(true),
    noManagementLoansOrAdvances: z.literal(true),
    noOwnShareTransactions: z.literal(true),
    retainAllProfit: z.literal(true),
  })
  .strict();

const labels = {
  cash: 'Raha',
  investments: 'Finantsinvesteeringud',
  assets: 'Kokku varad',
  liabilities: 'Kokku kohustised',
  capital: 'Osakapital nimiväärtuses',
  unpaidCapital: 'Sissemaksmata osakapital',
  retained: 'Eelmiste perioodide jaotamata kasum (kahjum)',
  profit: 'Aruandeaasta kasum (kahjum)',
  equity: 'Kokku omakapital',
  total: 'Kokku kohustised ja omakapital',
  sales: 'Müügitulu',
  operatingExpenses: 'Mitmesugused tegevuskulud',
  operatingProfit: 'Ärikasum (kahjum)',
  investmentResult: 'Kasum (kahjum) finantsinvesteeringutelt',
  otherFinance: 'Muud finantstulud ja -kulud',
  beforeTax: 'Kasum (kahjum) enne tulumaksustamist',
  netIncome: 'Aruandeaasta kasum (kahjum)',
};
const euros = (n: number) => Math.sign(n) * Math.round(Math.abs(n) / 100) || 0;
function column(f: z.infer<typeof figures>, year: number) {
  const check = (ok: boolean, field: string) => {
    if (!ok) throw new AnnualError(year + ' ' + field + ' does not reconcile');
  };
  check(f.cash + f.investments === f.assets, 'assets');
  check(f.capital + f.unpaidCapital >= 0, 'unpaid capital');
  check(
    f.capital + f.unpaidCapital + f.retained + f.profit + f.liabilities === f.assets,
    'balance sheet'
  );
  check(f.sales + f.operatingExpenses + f.investmentResult + f.otherFinance === f.profit, 'profit');
  const { otherFinanceRoundingEUR = 0, ...amounts } = f;
  const v = Object.fromEntries(Object.entries(amounts).map(([k, n]) => [k, euros(n)])) as Record<
    keyof typeof amounts,
    number
  >;
  v.otherFinance += otherFinanceRoundingEUR;
  const equity = v.capital + v.unpaidCapital + v.retained + v.profit;
  const operatingProfit = v.sales + v.operatingExpenses;
  check(
    v.assets === v.cash + v.investments && equity + v.liabilities === v.assets,
    'whole-euro balance sheet'
  );
  check(operatingProfit + v.investmentResult + v.otherFinance === v.profit, 'whole-euro profit');
  return {
    ...v,
    equity,
    total: v.assets,
    operatingProfit,
    beforeTax: v.profit,
    netIncome: v.profit,
  };
}
const whole = z.number().int().min(-1e12).max(1e12);
const fields = z.object(Object.fromEntries(Object.keys(labels).map((k) => [k, whole]))).strict();
export const readback = z
  .object({
    registryCode: company,
    start: date,
    end: date,
    template: z.literal('MICRO_EUR_SCHEME_1'),
    previousStart: date,
    previousEnd: date,
    current: fields,
    previous: fields,
    employees: count,
    activityCode: emtak,
    activitySalesEUR: whole,
    correctionNote: note.nullable(),
    proposal: z
      .object({ retainedEUR: whole, profitEUR: whole, dividendsEUR: whole, closingEUR: whole })
      .strict(),
  })
  .strict();

export function prepare(input: unknown) {
  const d = report.parse(input);
  if (d.restated !== Boolean(d.correctionNote))
    throw new AnnualError('Provide a correction note exactly when comparatives are restated');
  if (d.current.profit < 0 || d.current.sales <= 0)
    throw new AnnualError('This template requires sales and a nonnegative result');
  if (d.previous.retained + d.previous.profit !== d.current.retained)
    throw new AnnualError('Opening retained earnings differ from comparative closing earnings');
  const current = column(d.current, d.year),
    previous = column(d.previous, d.year - 1);
  if (previous.retained + previous.profit !== current.retained)
    throw new AnnualError('Whole-euro retained earnings do not reconcile');
  const proposal = {
    retainedEUR: current.retained,
    profitEUR: current.profit,
    dividendsEUR: 0,
    closingEUR: current.retained + current.profit,
  };
  if (proposal.closingEUR !== euros(d.current.retained + d.current.profit))
    throw new AnnualError('Whole-euro proposal does not reconcile');
  const forms = readback.parse({
    registryCode: d.registryCode,
    start: d.year + '-01-01',
    end: d.year + '-12-31',
    template: 'MICRO_EUR_SCHEME_1',
    previousStart: d.year - 1 + '-01-01',
    previousEnd: d.year - 1 + '-12-31',
    current,
    previous,
    employees: d.employees,
    activityCode: d.activityCode,
    activitySalesEUR: current.sales,
    correctionNote: d.correctionNote ?? null,
    proposal,
  });
  return {
    portal,
    template: 'MICRO_EUR_SCHEME_1',
    labels,
    forms,
    roundingEUR: {
      current: d.current.otherFinanceRoundingEUR ?? 0,
      previous: d.previous.otherFinanceRoundingEUR ?? 0,
    },
    proposalOnly: true,
    portalChecked: false,
  };
}

export const compareInput = z.object({ report, observed: readback }).strict();
export function compare(input: unknown) {
  const { report: d, observed } = compareInput.parse(input);
  const expected = prepare(d).forms;
  const differences: string[] = [];
  function compareFields(a: Record<string, unknown>, b: Record<string, unknown>, prefix = '') {
    for (const [key, value] of Object.entries(a)) {
      if (value !== null && typeof value === 'object')
        compareFields(
          value as Record<string, unknown>,
          b[key] as Record<string, unknown>,
          prefix + key + '.'
        );
      else if (value !== b[key]) differences.push(prefix + key);
    }
  }
  compareFields(expected, observed);
  return { matches: differences.length === 0, differences, scope: 'SUPPLIED_FIELDS_ONLY' };
}
