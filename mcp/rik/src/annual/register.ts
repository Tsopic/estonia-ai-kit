import { load } from 'cheerio';
import { z } from 'zod';

export class AnnualError extends Error {}

export const company = z.string().regex(/^[1-9]\d{7}$/);
export const date = z.string().date();
export const period = z
  .object({
    registryCode: company,
    start: date,
    end: date,
  })
  .strict()
  .refine((v) => v.start <= v.end, 'Invalid reporting period');

export const portal = 'https://ariregister.rik.ee/est/auth/redirect_xbrl';
const card = (code: string) => 'https://ariregister.rik.ee/est/company/' + company.parse(code);
const clean = (s: string) => s.replace(/\s+/gu, ' ').trim();
function iso(local: string) {
  const match = /^(\d\d)\.(\d\d)\.(\d{4})$/.exec(local);
  if (!match) return null;
  const parsed = date.safeParse([match[3], match[2], match[1]].join('-'));
  return parsed.success ? parsed.data : null;
}

type Row = {
  start: string;
  end: string;
  state: 'VALID' | 'NOT_FILED' | 'UNKNOWN';
  submittedOn: string | null;
  dueDate: string | null;
};

export function parseCard(code: string, html: string) {
  const source = card(code);
  const $ = load(html);
  const ids = $('div')
    .filter((_, e) => clean($(e).text()) === 'Registrikood')
    .map((_, e) => clean($(e).next().text()))
    .get();
  const name = clean($('title').text()).replace(/\s*\| e-Äriregister$/u, '');
  if (!name || ids.length !== 1 || ids[0] !== code)
    throw new AnnualError('Cannot verify registry card identity');
  const tables = $('table').filter(
    (_, e) =>
      $(e)
        .find('th')
        .map((_, th) => clean($(th).text()))
        .get()
        .slice(0, 4)
        .join('|') === 'Aasta|Esitatud|Periood|Staatus'
  );
  if (tables.length !== 1) throw new AnnualError('Cannot identify the annual report table');
  const reports: Row[] = [];
  tables.find('tr').each((_, e) => {
    const cells = $(e)
      .children('td')
      .map((_, c) => clean($(c).text()))
      .get();
    if (!cells.length || ($(e).is('[class*="hidden_fiscal_row_"]') && cells.length === 3)) return;
    const [year, submitted, range, status] = cells;
    const [start, end, ...extra] = (range ?? '').split(' - ').map(iso);
    if (
      cells.length !== 5 ||
      !/^[0-9]{4}$/.test(year) ||
      !start ||
      !end ||
      start > end ||
      year !== end.slice(0, 4) ||
      extra.length
    )
      throw new AnnualError('Unrecognized annual report row');
    const due = /^Esitamata\s*\(tähtaeg (\d{2}\.\d{2}\.\d{4})\)$/.exec(status);
    const submittedOn = iso(submitted),
      dueDate = due && iso(due[1]);
    let state: Row['state'] = 'UNKNOWN';
    if (status === 'Kehtiv' && submittedOn && submittedOn >= end) state = 'VALID';
    if (dueDate && dueDate >= end && submitted === '-') state = 'NOT_FILED';
    reports.push({ start, end, state, submittedOn, dueDate });
  });
  return { registryCode: code, name, source, reports };
}

export async function readCard(code: string) {
  const res = await fetch(card(code), {
    redirect: 'error',
    signal: AbortSignal.timeout(15000),
    headers: { 'Cache-Control': 'no-cache' },
  });
  if (!res.ok || !res.headers.get('content-type')?.startsWith('text/html') || !res.body)
    throw new AnnualError('Registry card unavailable');
  const chunks: Buffer[] = [];
  let size = 0;
  for await (const chunk of res.body) {
    size += chunk.length;
    if (size > 4 * 1024 * 1024) throw new AnnualError('Registry card too large');
    chunks.push(Buffer.from(chunk));
  }
  return {
    ...parseCard(code, Buffer.concat(chunks).toString('utf8')),
    checkedAt: new Date().toISOString(),
  };
}

export async function status(input: unknown) {
  const target = period.parse(input);
  const { reports, ...identity } = await readCard(target.registryCode);
  const matches = reports.filter((r) => r.start === target.start && r.end === target.end);
  const row = matches.length === 1 ? matches[0] : null;
  return {
    ...identity,
    ...target,
    state: row?.state ?? 'UNKNOWN',
    submittedOn: row?.submittedOn ?? null,
    dueDate: row?.dueDate ?? null,
    portal,
    draftStatus: 'NOT_CHECKED' as const,
  };
}
