const TOKEN_KEY = 'dnyansonsdesk_salon_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY) || ''
}

export function setToken(token) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

export class ApiError extends Error {
  constructor(status, code, message, requiredPlan = '') {
    super(message || 'Request failed')
    this.status = status
    this.code = code || 'ERROR'
    this.requiredPlan = requiredPlan
  }
}

export async function apiRequest(path, { method = 'GET', body, auth = true } = {}) {
  const headers = {
    'Content-Type': 'application/json',
  }
  if (auth) {
    const token = getToken()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
  }

  const res = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  const contentType = res.headers.get('content-type') || ''
  const isJSON = contentType.includes('application/json')
  const payload = isJSON ? await res.json().catch(() => ({})) : await res.text()

  if (!res.ok) {
    const msg = (payload && payload.message) || `Request failed (${res.status})`
    const code = (payload && payload.code) || 'ERROR'
    const reqPlan = (payload && payload.required_plan) || ''
    throw new ApiError(res.status, code, msg, reqPlan)
  }

  return payload
}

export function formatINR(value) {
  const num = Number(value || 0)
  return new Intl.NumberFormat('en-IN', {
    style: 'currency',
    currency: 'INR',
    maximumFractionDigits: num % 1 === 0 ? 0 : 2,
  }).format(num)
}

export function todayISO() {
  const d = new Date()
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}
