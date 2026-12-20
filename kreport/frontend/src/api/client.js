const TOKEN_KEY = 'kreport_auth_token'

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
  constructor(status, code, message) {
    super(message || 'Request failed')
    this.status = status
    this.code = code || 'ERROR'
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
    throw new ApiError(res.status, code, msg)
  }

  return payload
}

export async function downloadBillPDF(billId, billNumber) {
  const token = getToken()
  const res = await fetch(`/api/bills/${billId}/receipt.pdf`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })
  if (!res.ok) {
    throw new Error('Could not download receipt PDF')
  }
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `Receipt-${billNumber || billId}.pdf`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

export function formatINR(value) {
  const num = Number(value || 0)
  return new Intl.NumberFormat('en-IN', {
    style: 'currency',
    currency: 'INR',
    maximumFractionDigits: num % 1 === 0 ? 0 : 2,
  }).format(num)
}

export function formatAadhaar(raw, masked = false) {
  const d = String(raw || '').replace(/\D/g, '')
  if (d.length !== 12) return raw || '—'
  if (masked) return `XXXX XXXX ${d.slice(8)}`
  return `${d.slice(0, 4)} ${d.slice(4, 8)} ${d.slice(8)}`
}

export function todayISO() {
  const d = new Date()
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

export function daysAgoISO(n) {
  const d = new Date()
  d.setDate(d.getDate() - n)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

export function buildWhatsAppReceiptUrl(bill, center, feedbackUrl) {
  const rawPhone = String(bill?.client_mobile || '').replace(/\D/g, '')
  if (rawPhone.length < 10) return ''
  const phone = rawPhone.length === 10 ? `91${rawPhone}` : rawPhone
  const balance = Math.max(0, Number(bill.total_amount || 0) - Number(bill.paid_amount || 0))
  const lines = [
    `Hello ${bill.client_name},`,
    `Thank you for visiting *${center?.name || 'KReport Service Kendra'}*.`,
    `Receipt: *${bill.bill_number}* (${bill.bill_date})`,
    `Total: *${formatINR(bill.total_amount)}* | Paid: *${formatINR(bill.paid_amount)}*`,
  ]
  if (balance > 0.01) {
    lines.push(`Balance Due: *${formatINR(balance)}*`)
  }
  if (feedbackUrl) {
    lines.push(`Please share your quick feedback here: ${feedbackUrl}`)
  }
  return `https://wa.me/${phone}?text=${encodeURIComponent(lines.join('\n'))}`
}

export function buildWhatsAppFeedbackUrl(mobile, clientName, centerName, feedbackUrl) {
  const rawPhone = String(mobile || '').replace(/\D/g, '')
  if (rawPhone.length < 10) return ''
  const phone = rawPhone.length === 10 ? `91${rawPhone}` : rawPhone
  const text = `Hello ${clientName || 'Valued Client'},\nThank you for choosing *${centerName || 'KReport Service Kendra'}*. Please take 20 seconds to rate your experience:\n${feedbackUrl}`
  return `https://wa.me/${phone}?text=${encodeURIComponent(text)}`
}
