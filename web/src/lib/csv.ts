import { parseNumber } from './i18n.svelte'

/** Decodes what spreadsheets write: UTF-8, UTF-16 with a mark, or Windows-1252. */
export function decode(data: ArrayBuffer): string {
  const head = new Uint8Array(data, 0, Math.min(2, data.byteLength))
  if (head[0] === 0xff && head[1] === 0xfe) return new TextDecoder('utf-16le').decode(data)
  if (head[0] === 0xfe && head[1] === 0xff) return new TextDecoder('utf-16be').decode(data)
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(data)
  } catch {
    return new TextDecoder('windows-1252').decode(data)
  }
}

function split(text: string, separator: string, limit = Infinity): string[][] {
  const rows: string[][] = []
  let row: string[] = []
  let cell = ''
  let quoted = false
  const endRow = () => {
    row.push(cell.trim())
    if (row.some((c) => c !== '')) rows.push(row)
    row = []
    cell = ''
  }
  for (let i = 0; i < text.length && rows.length < limit; i++) {
    const c = text[i]
    if (quoted) {
      if (c !== '"') cell += c
      else if (text[i + 1] === '"') cell += text[++i]
      else quoted = false
    } else if (c === '"' && cell.trim() === '') {
      quoted = true
      cell = ''
    } else if (c === separator) {
      row.push(cell.trim())
      cell = ''
    } else if (c === '\n' || c === '\r') endRow()
    else cell += c
  }
  if (rows.length < limit) endRow()
  return rows
}

/** Splits a file into cells and finds the separator by itself. */
export function parseCSV(text: string): { rows: string[][]; separator: string } {
  let best = ';'
  let most = 0
  for (const separator of [';', '\t', ',', '|']) {
    // The right separator gives most lines the same number of cells.
    const counts = new Map<number, number>()
    for (const row of split(text, separator, 30)) counts.set(row.length, (counts.get(row.length) ?? 0) + 1)
    const lines = Math.max(0, ...[...counts].filter(([cells]) => cells > 1).map(([, n]) => n))
    if (lines > most) [best, most] = [separator, lines]
  }
  return { rows: split(text, best), separator: best }
}

export type DateOrder = 'dmy' | 'mdy'

/** Reads 2026-01-31, 31.01.2026, 31.1.26 or 31/01/2026, also with a time behind it. */
export function parseDate(text: string, order: DateOrder = 'dmy'): string | null {
  let y: number, m: number, d: number
  let match = /^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})(?=$|[T\s,])/.exec(text)
  if (match) [y, m, d] = match.slice(1).map(Number)
  else {
    match = /^(\d{1,2})([./-])\s?(\d{1,2})\2\s?(\d{4}|\d{2})(?=$|[T\s,])/.exec(text)
    if (!match) return null
    ;[d, m, y] = [Number(match[1]), Number(match[3]), Number(match[4])]
    if (order === 'mdy' && match[2] === '/') [d, m] = [m, d]
    if (y < 100) y += 2000
  }
  const date = new Date(Date.UTC(y, m - 1, d))
  if (y < 1900 || date.getUTCMonth() !== m - 1 || date.getUTCDate() !== d) return null
  return date.toISOString().slice(0, 10)
}

/** Only 1/31/2026 tells that the month comes first. */
export const dateOrder = (cells: string[]): DateOrder =>
  cells.some((c) => /^\d{1,2}\/(1[3-9]|2\d|3[01])\/\d/.test(c)) ? 'mdy' : 'dmy'

export type Decimal = ',' | '.'

/** The digits of a cell without a unit behind them, or null. */
const digits = (cell: string) => /^(\d[\d.,\s'’]*?)\s*(?:[^\d\s.,].*)?$/.exec(cell)?.[1].replace(/[\s'’]/g, '') ?? null

/** Finds the decimal separator from all cells of a column, or null if none tells. */
export function findDecimal(cells: string[]): Decimal | null {
  for (const cell of cells) {
    const s = digits(cell)
    if (!s) continue
    const comma = s.split(',').length - 1
    const dot = s.split('.').length - 1
    if (comma && dot) return s.lastIndexOf(',') > s.lastIndexOf('.') ? ',' : '.'
    // Several of the same kind must be grouping: 1.234.567
    if (comma > 1) return '.'
    if (dot > 1) return ','
    // 12,5 or 1234,567 cannot be grouping, only 1,234 leaves it open.
    if (comma && !/^[1-9]\d{0,2},\d{3}$/.test(s)) return ','
    if (dot && !/^[1-9]\d{0,2}\.\d{3}$/.test(s)) return '.'
  }
  return null
}

export function parseValue(cell: string, decimal: Decimal): number | null {
  const s = digits(cell)
  if (!s) return null
  const group = decimal === ',' ? '.' : ','
  const [whole, ...rest] = s.split(decimal)
  if (rest.length > 1 || rest[0]?.includes(group)) return null
  if (whole.includes(group) && !new RegExp(`^\\d{1,3}(\\${group}\\d{3})+$`).test(whole)) return null
  return parseNumber(whole.replaceAll(group, '') + (rest[0] ? '.' + rest[0] + '0000' : ''))
}

export interface Columns {
  /** -1 where the file has no such column. */
  date: number
  value: number
  newStart: number
  note: number
  meter: number
}

const names: Record<keyof Columns, RegExp> = {
  date: /datum|date|^tag$|^day$|zeit|time/i,
  value: /stand|reading|^wert|value/i,
  newStart: /startwert|new start/i,
  note: /notiz|note|bemerkung|kommentar|comment/i,
  meter: /^(zähler|meter)(name)?$/i,
}

const isDate = (c: string) => parseDate(c) !== null || parseDate(c, 'mdy') !== null

/**
 * Guesses what the columns hold, first by their titles, then by their cells.
 * The hints name the meter, for tables with one column per meter.
 */
export function guess(rows: string[][], hints: string[]): { header: boolean; columns: Columns } {
  const header = rows.length > 0 && !rows[0].some(isDate)
  const titles = header ? rows[0] : []
  const body = rows.slice(header ? 1 : 0, 50)
  const width = Math.max(0, ...rows.slice(0, 50).map((r) => r.length))
  const used = new Set<number>()
  const share = (i: number, test: (c: string) => boolean) =>
    body.filter((r) => test(r[i] ?? '')).length / Math.max(1, body.length)
  const find = (key: keyof Columns, test?: (c: string) => boolean) => {
    let i = titles.findIndex((c, i) => !used.has(i) && names[key].test(c) && (!test || share(i, test) > 0.5))
    if (i < 0 && test) {
      let most = 0
      for (let c = 0; c < width; c++) {
        const n = used.has(c) ? 0 : share(c, test)
        if (n > most) [i, most] = [c, n]
      }
    }
    if (i >= 0) used.add(i)
    return i
  }
  const isNumber = (c: string) => digits(c) !== null && !isDate(c)
  const meter = find('meter')
  const newStart = find('newStart')
  const note = find('note')
  const date = find('date', isDate)
  const named = hints
    .filter(Boolean)
    .map((h) => titles.findIndex((c, i) => !used.has(i) && c.toLowerCase().includes(h.toLowerCase()) && share(i, isNumber) > 0.5))
    .find((i) => i >= 0)
  return { header, columns: { meter, newStart, note, date, value: named ?? find('value', isNumber) } }
}

/** Undoes the protection against formulas that the export of this app adds. */
export const plainText = (cell: string) => cell.replace(/^'(?=[=+\-@])/, '')
