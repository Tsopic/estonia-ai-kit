import { afterEach, describe, expect, it, vi } from 'vitest';
import input from '../examples/micro.json';
import { compare, prepare } from '../src/annual/micro';
import { plan } from '../src/annual/plan';
import { parseCard, status } from '../src/annual/register';
import { annualTools, runAnnual, safeError } from '../src/annual/tools';
import { CompanyHandlers } from '../src/handlers/company-handlers';

const target = { registryCode: input.registryCode, start: '2026-01-01', end: '2026-12-31' };
const row = (state: string, when = '-') => `<tr><td>2026</td><td>${when}</td>
<td>01.01.2026 - 31.12.2026</td><td>${state}</td><td></td></tr>`;
const unfiled = row('Esitamata <br><span>(tähtaeg 30.06.2027)</span>');
const valid = row('Kehtiv', '01.02.2027');
const card = (rows: string) => `<title>Example OÜ | e-Äriregister</title>
<div><div>Registrikood</div><div>10000000</div></div>
<table><tr><th>Aasta</th><th>Esitatud</th><th>Periood</th><th>Staatus</th><th></th></tr>
${rows}<tr class="hidden_fiscal_row_2026 d-none"><td>Bilanss</td><td></td><td>PDF</td></tr></table>`;
function mock(rows: string) {
  const read = vi.fn(
    async () =>
      new Response(card(rows), { headers: { 'content-type': 'text/html; charset=UTF-8' } })
  );
  vi.stubGlobal('fetch', read);
  return read;
}
afterEach(() => vi.unstubAllGlobals());

describe('public card', () => {
  it('uses the exact company and both dates, does not infer a draft', async () => {
    const fetch = mock(unfiled);
    expect(await status(target)).toMatchObject({
      name: 'Example OÜ',
      state: 'NOT_FILED',
      dueDate: '2027-06-30',
      draftStatus: 'NOT_CHECKED',
    });
    expect(fetch).toHaveBeenCalledWith(
      'https://ariregister.rik.ee/est/company/10000000',
      expect.objectContaining({ redirect: 'error' })
    );
    expect((await status({ ...target, start: '2026-02-01' })).state).toBe('UNKNOWN');
    const result = await new CompanyHandlers({} as never).getAnnualReports(input.registryCode);
    expect(result.reports).toHaveLength(1);
  });
  it('requires a valid submission date and a unique active report', async () => {
    mock(valid);
    expect(await runAnnual('get_annual_report_status', target)).toMatchObject({
      state: 'VALID',
      submittedOn: '2027-02-01',
    });
    for (const rows of [
      valid + unfiled,
      row('Kehtiv', '31.02.2027'),
      row('Kontrollimisel'),
      row('Kehtiv'),
      row('Esitamata (tähtaeg 30.06.2027)', '01.02.2027'),
    ]) {
      mock(rows);
      expect((await status(target)).state).toBe('UNKNOWN');
    }
  });
  it('fails closed for mismatched identity, broken markup, invalid dates and missing responses', async () => {
    expect(() => parseCard('10000001', card(valid))).toThrow();
    expect(() => parseCard(input.registryCode, card('<tr><td>2026</td></tr>'))).toThrow();
    const fetch = mock(valid);
    await expect(status({ ...target, end: '2026-02-30' })).rejects.toThrow();
    await expect(status({ ...target, registryCode: '123/../x' })).rejects.toThrow();
    expect(fetch).not.toHaveBeenCalled();
    fetch.mockResolvedValue(new Response('Access denied', { status: 403 }));
    await expect(status(target)).rejects.toThrow();
  });
});

const draft = {
  ...target,
  template: 'MICRO_EUR_SCHEME_1',
  previousStart: '2025-01-01',
  previousEnd: '2025-12-31',
  state: 'EDITABLE_DRAFT',
  matchingDrafts: 1,
  section: 'balance',
  fields: [
    { key: 'current.cash', ref: 'r1', value: null },
    { key: 'previous.cash', ref: 'r2', value: 2100 },
  ],
};
describe('browser handoff', () => {
  it('returns only empty inputs and withholds the full batch on a conflicting value', async () => {
    mock(unfiled);
    expect((await plan({ report: input, draft })).edits).toEqual([
      { key: 'current.cash', ref: 'r1', value: 2700 },
    ]);
    const conflict = { ...draft, fields: [draft.fields[0], { ...draft.fields[1], value: 0 }] };
    expect(await plan({ report: input, draft: conflict })).toMatchObject({
      edits: [],
      conflicts: ['previous.cash'],
    });
  });
  it('rejects duplicate drafts, stale identity, unknown controls, repeated refs and signed or filed reports', async () => {
    const read = mock(valid);
    for (const delta of [
      { template: 'STANDARD' },
      { matchingDrafts: 2 },
      { registryCode: '10000001' },
      { previousEnd: '2025-12-30' },
      { state: 'SIGNED' },
      { fields: [{ key: 'submit', ref: 'r1', value: null }] },
      { fields: [draft.fields[0], { ...draft.fields[1], ref: 'r1' }] },
    ]) {
      await expect(plan({ report: input, draft: { ...draft, ...delta } })).rejects.toThrow();
    }
    expect(read).not.toHaveBeenCalled();
    await expect(plan({ report: input, draft })).rejects.toThrow(/unfiled/);
  });
});
describe('micro report', () => {
  it('checks cent arithmetic before rounding and previous-year continuity', () => {
    for (const delta of [
      { profit: 60001 },
      { assets: 360001 },
      { cash: 270001 },
      { operatingExpenses: -9999 },
      { retained: 50001, capital: 249999 },
    ]) {
      expect(() => prepare({ ...input, current: { ...input.current, ...delta } })).toThrow();
    }
    expect(() => prepare({ ...input, restated: true })).toThrow();
    expect(() => prepare({ ...input, retainAllProfit: false })).toThrow();
    expect(() => prepare({ ...input, microEligibilityVerified: false })).toThrow();
    expect(() => prepare({ ...input, microEligibilityVerified: undefined })).toThrow();
    expect(() => prepare({ ...input, extra: 'private' })).toThrow();
  });
  it('requires explicit rounding and retains signed amounts', () => {
    const data = {
      ...input,
      restated: true,
      correctionNote: 'Prior period correction',
      previous: {
        ...input.previous,
        operatingExpenses: -10055,
        otherFinance: 155,
        profit: 20100,
        cash: 210100,
        assets: 300100,
      },
      current: { ...input.current, retained: 50100, cash: 270100, assets: 360100 },
    };
    expect(() => prepare(data)).not.toThrow();
    const prev = {
      ...data.previous,
      operatingExpenses: -10055,
      otherFinance: 140,
      profit: 20085,
      cash: 210085,
      assets: 300085,
    };
    const cur = { ...data.current, retained: 50085, cash: 270085, assets: 360085 };
    expect(() => prepare({ ...data, previous: prev, current: cur })).toThrow(/whole-euro profit/);
    expect(
      prepare({ ...data, previous: { ...prev, otherFinanceRoundingEUR: 1 }, current: cur }).forms
        .previous
    ).toMatchObject({ otherFinance: 2, operatingExpenses: -101, profit: 201 });
  });
  it('diffs identity, comparatives, activity and proposal without echoing supplied values', () => {
    const observed = prepare(input).forms;
    expect(compare({ report: input, observed }).matches).toBe(true);
    observed.previous.profit++;
    observed.registryCode = '10000001';
    observed.proposal.dividendsEUR = 5;
    observed.activityCode = '11111';
    expect(compare({ report: input, observed }).differences).toEqual([
      'registryCode',
      'previous.profit',
      'activityCode',
      'proposal.dividendsEUR',
    ]);
    expect(() => compare({ report: input, observed: { ...observed, current: {} } })).toThrow();
  });
  it('advertises strict MCP schemas and redacts errors', () => {
    expect(annualTools.map((t) => t.inputSchema.type)).toEqual([
      'object',
      'object',
      'object',
      'object',
    ]);
    expect(safeError(new Error('secret location'))).not.toContain('secret');
  });
});
