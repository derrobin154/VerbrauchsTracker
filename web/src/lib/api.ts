export type CostMode = 'none' | 'price' | 'budget'
export type Interval = 'weekly' | 'monthly' | 'quarterly' | 'yearly'

export interface User {
  id: number
  username: string
  display_name: string
  email: string
  role: 'admin' | 'user'
  active: boolean
  has_password: boolean
  sso_linked: boolean
  created_at: string
  last_login_at: string | null
}

export interface Period {
  from: string
  to: string
  days: number
  consumption: number
  per_day: number
  change: number | null
  change_pct: number | null
  per_day_change_pct: number | null
  /** Consumption in the same days one year earlier. */
  last_year: number | null
  last_year_change: number | null
  last_year_change_pct: number | null
  usual: number | null
  /** Far more than usual, by the setting of the meter. */
  high: boolean
  /** Euros, null without a price. */
  cost: number | null
}

export interface MeterInput {
  name: string
  kind: string
  unit: string
  serial: string
  location: string
  interval: Interval
  /** Frame color as #rrggbb, or empty for the default. */
  color: string
  /** Percent above usual that count as high consumption, 0 for never. */
  warn_pct: number
  archived: boolean
  cost_mode: CostMode
  unit_price: number
  base_fee: number
  payment: number
  payments_per_year: number
  billing_start: string
}

/** Expected cost of the current billing year, amounts in euros. */
export interface Forecast {
  from: string
  to: string
  until: string
  consumption: number
  cost: number
  cost_so_far: number
  payments: number
  /** Positive if money has to be paid on top. */
  difference: number
  suggested_payment: number
  basis: 'last_year' | 'average'
}

export interface Meter extends MeterInput {
  id: number
  last_reading: { date: string; value: number; base: number } | null
  next_due?: string
  due: boolean
  recent: Period[]
  forecast: Forecast | null
}

export interface Reading {
  id: number
  meter_id: number
  date: string
  value: number
  new_start: number | null
  note: string
  photos: number[]
  period: Period | null
}

export interface Year {
  year: number
  consumption: number
  per_day: number
  days_covered: number
  complete: boolean
  change: number | null
  change_pct: number | null
  cost: number | null
}

export interface MeterReport {
  meter_id: number
  name: string
  kind: string
  unit: string
  serial: string
  years: Year[]
}

export interface ApiKey {
  id: number
  name: string
  prefix: string
  scope: 'read' | 'write'
  created_at: string
  expires_at: string | null
  last_used_at: string | null
  key?: string
}

export interface SSOSettings {
  enabled: boolean
  label: string
  issuer: string
  client_id: string
  has_secret: boolean
  auto_create: boolean
  trust_email: boolean
  callback_url: string
}

export interface MQTTSettings {
  enabled: boolean
  host: string
  port: number
  tls: boolean
  username: string
  has_password: boolean
  lang: string
  connected: boolean
}

export interface Status {
  version: string
  setup_required: boolean
  sso: { enabled: boolean; label: string }
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly details?: Record<string, number>,
  ) {
    super(message)
  }
}

let onSignedOut = () => {}

/** Registers what happens when the session has ended. */
export function whenSignedOut(callback: () => void) {
  onSignedOut = callback
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const form = body instanceof FormData
  let response: Response
  try {
    response = await fetch('/api/v1' + path, {
      method,
      headers: body !== undefined && !form ? { 'Content-Type': 'application/json' } : undefined,
      body: body === undefined ? undefined : form ? body : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'offline', 'The server is not reachable.')
  }
  if (response.status === 204) return undefined as T
  const data = await response.json().catch(() => null)
  if (!response.ok) {
    const error = data?.error
    if (error?.code === 'unauthorized') onSignedOut()
    throw new ApiError(response.status, error?.code ?? 'internal', error?.message ?? response.statusText, error?.details)
  }
  return data as T
}

export const get = <T>(path: string) => request<T>('GET', path)
export const post = <T>(path: string, body?: unknown) => request<T>('POST', path, body)
export const put = <T>(path: string, body: unknown) => request<T>('PUT', path, body)
export const del = (path: string) => request<void>('DELETE', path)

/** Uploads a photo, scaled down first where the browser can do so. */
export async function uploadPhoto(readingId: number, file: File) {
  const form = new FormData()
  form.append('photo', await shrink(file), 'photo.jpg')
  return post<{ id: number }>(`/readings/${readingId}/photos`, form)
}

const maxSide = 2000

async function shrink(file: File): Promise<Blob> {
  try {
    const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
    const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.max(1, Math.round(bitmap.width * scale))
    canvas.height = Math.max(1, Math.round(bitmap.height * scale))
    const context = canvas.getContext('2d')!
    context.fillStyle = '#fff'
    context.fillRect(0, 0, canvas.width, canvas.height)
    context.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    bitmap.close()
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.88))
    return blob ?? file
  } catch {
    return file // the server decides whether it can read the format
  }
}
