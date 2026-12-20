import React, { useEffect, useMemo, useState } from 'react'
import { Plus, Download, Printer, CreditCard, Search, Link2, Check, Trash2, Ban } from 'lucide-react'
import { apiRequest, downloadBillPDF, formatAadhaar, formatINR, todayISO } from '../api/client'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'
import ReceiptModal from '../components/ReceiptModal'

const emptyBillLine = () => ({
  service_id: '',
  description: '',
  qty: 1,
  unit_price: 0,
})

export default function BillingPage() {
  const { center } = useAuth()

  const [bills, setBills] = useState([])
  const [clients, setClients] = useState([])
  const [services, setServices] = useState([])
  const [statusFilter, setStatusFilter] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showCreate, setShowCreate] = useState(false)
  const [saving, setSaving] = useState(false)
  const [showDiscountGst, setShowDiscountGst] = useState(false)
  const [paymentMode, setPaymentMode] = useState('upi')
  const [form, setForm] = useState({
    client_id: '',
    bill_date: todayISO(),
    discount_amount: 0,
    tax_pct: 0,
    paid_amount: '',
    notes: '',
    items: [emptyBillLine()],
  })

  const [payTarget, setPayTarget] = useState(null)
  const [payForm, setPayForm] = useState({ paid_amount: 0, payment_method: 'upi' })
  const [previewBill, setPreviewBill] = useState(null)
  const [copiedId, setCopiedId] = useState(null)

  const loadAll = async () => {
    setLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams()
      if (statusFilter) qs.set('status', statusFilter)
      if (query.trim()) qs.set('q', query.trim())
      const [bRes, cRes, sRes] = await Promise.all([
        apiRequest(`/api/bills?${qs.toString()}`),
        apiRequest('/api/clients'),
        apiRequest('/api/services?active=1'),
      ])
      setBills(bRes.bills || [])
      setClients(cRes.clients || [])
      setServices(sRes.services || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(loadAll, 150)
    return () => clearTimeout(t)
  }, [statusFilter, query])

  const kpis = useMemo(() => {
    const active = bills.filter((b) => b.payment_status !== 'void')
    const billed = active.reduce((s, b) => s + Number(b.total_amount || 0), 0)
    const paid = active.reduce((s, b) => s + Number(b.paid_amount || 0), 0)
    return {
      count: active.length,
      billed,
      paid,
      pending: Math.max(0, billed - paid),
    }
  }, [bills])

  const formSubtotal = useMemo(() => {
    return form.items.reduce((s, it) => s + Number(it.qty || 1) * Number(it.unit_price || 0), 0)
  }, [form.items])

  const formTotal = useMemo(() => {
    const taxable = Math.max(0, formSubtotal - Number(form.discount_amount || 0))
    return Math.round((taxable + taxable * (Number(form.tax_pct || 0) / 100)) * 100) / 100
  }, [formSubtotal, form.discount_amount, form.tax_pct])

  const setLineService = (idx, svcId) => {
    if (svcId === '__custom__') {
      setForm((prev) => ({
        ...prev,
        items: prev.items.map((it, i) => (i === idx ? { ...it, service_id: '__custom__' } : it)),
      }))
      return
    }
    const svc = services.find((s) => String(s.id) === String(svcId))
    setForm((prev) => ({
      ...prev,
      items: prev.items.map((it, i) => {
        if (i !== idx) return it
        if (!svc) return { ...it, service_id: '', description: '', unit_price: 0 }
        return {
          ...it,
          service_id: String(svc.id),
          description: svc.name,
          unit_price: Number(svc.charges),
        }
      }),
    }))
  }

  const createBill = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      const paidVal = paymentMode === 'unpaid' ? 0 : form.paid_amount === '' ? formTotal : Number(form.paid_amount || 0)
      const res = await apiRequest('/api/bills', {
        method: 'POST',
        body: {
          client_id: Number(form.client_id),
          bill_date: form.bill_date,
          discount_amount: Number(form.discount_amount || 0),
          tax_pct: Number(form.tax_pct || 0),
          paid_amount: paidVal,
          payment_method: paidVal > 0 ? paymentMode : '',
          notes: form.notes,
          items: form.items.map((it) => ({
            service_id: it.service_id && it.service_id !== '__custom__' ? Number(it.service_id) : null,
            description: it.description,
            qty: Number(it.qty || 1),
            unit_price: Number(it.unit_price || 0),
            extra_charge: 0,
          })),
        },
      })
      setShowCreate(false)
      setPreviewBill(res.bill)
      setPaymentMode('upi')
      setShowDiscountGst(false)
      setForm({
        client_id: '',
        bill_date: todayISO(),
        discount_amount: 0,
        tax_pct: 0,
        paid_amount: '',
        notes: '',
        items: [emptyBillLine()],
      })
      loadAll()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const submitPayment = async (e) => {
    e.preventDefault()
    if (!payTarget) return
    setSaving(true)
    try {
      const res = await apiRequest(`/api/bills/${payTarget.id}/payment`, {
        method: 'PATCH',
        body: {
          paid_amount: Number(payForm.paid_amount || 0),
          payment_method: payForm.payment_method,
          action: 'pay',
        },
      })
      setPayTarget(null)
      setPreviewBill(res.bill)
      loadAll()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const voidBill = async (b) => {
    if (!window.confirm(`Void bill ${b.bill_number}? Linked entries will become unbilled.`)) return
    try {
      await apiRequest(`/api/bills/${b.id}/payment`, {
        method: 'PATCH',
        body: { action: 'void' },
      })
      loadAll()
    } catch (err) {
      setError(err.message)
    }
  }

  const copyFeedbackLink = (b) => {
    const url = `${window.location.origin}/feedback/${b.feedback_token}`
    if (navigator.clipboard) navigator.clipboard.writeText(url).catch(() => {})
    setCopiedId(b.id)
    setTimeout(() => setCopiedId(null), 1800)
  }

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Billing &amp; Receipts</h1>
          <p className="page-sub">Create bills, record payments, and download PDF receipts.</p>
        </div>
        <button type="button" className="btn btn-primary btn-sm" onClick={() => setShowCreate(true)}>
          <Plus size={15} /> Create Bill
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="grid-4" style={{ marginBottom: 14 }}>
        <div className="stat-card">
          <div className="stat-label">Bills</div>
          <div className="stat-value">{kpis.count}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Billed</div>
          <div className="stat-value">{formatINR(kpis.billed)}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Collected</div>
          <div className="stat-value" style={{ color: 'var(--sage)' }}>{formatINR(kpis.paid)}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Pending</div>
          <div className="stat-value" style={{ color: kpis.pending > 0 ? 'var(--danger)' : 'var(--ink)' }}>{formatINR(kpis.pending)}</div>
        </div>
      </div>

      <div className="sheet-card">
        <div className="sheet-head">
          <div className="tabs">
            {[
              { k: '', label: 'All' },
              { k: 'paid', label: 'Paid' },
              { k: 'partial', label: 'Partial' },
              { k: 'unpaid', label: 'Unpaid' },
              { k: 'void', label: 'Void' },
            ].map((t) => (
              <button
                key={t.k}
                type="button"
                className={`tab-btn ${statusFilter === t.k ? 'active' : ''}`}
                onClick={() => setStatusFilter(t.k)}
              >
                {t.label}
              </button>
            ))}
          </div>

          <div className="search-box" style={{ flex: '1 1 200px', maxWidth: 300 }}>
            <Search size={14} style={{ position: 'absolute', left: 10, top: 11, color: 'var(--ink-muted)' }} />
            <input
              className="input input-sm search-input"
              placeholder="Search bill #, client, mobile..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
        </div>

        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Bill # / Date</th>
                <th>Client</th>
                <th>Services</th>
                <th style={{ textAlign: 'right' }}>Total / Paid</th>
                <th>Status</th>
                <th style={{ textAlign: 'right' }}>Receipt &amp; Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>Loading bills...</td></tr>
              ) : bills.length === 0 ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No bills found.</td></tr>
              ) : (
                bills.map((b) => {
                  const balance = Math.max(0, Number(b.total_amount || 0) - Number(b.paid_amount || 0))
                  return (
                    <tr key={b.id}>
                      <td>
                        <div className="mono" style={{ fontWeight: 700, whiteSpace: 'nowrap' }}>{b.bill_number}</div>
                        <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{b.bill_date}</div>
                      </td>
                      <td>
                        <div style={{ fontWeight: 600 }}>{b.client_name}</div>
                        <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                          {b.client_mobile} {b.client_aadhar ? `• ${formatAadhaar(b.client_aadhar, true)}` : ''}
                        </div>
                      </td>
                      <td>
                        {(b.items || []).map((it) => it.description).join(', ') || '—'}
                      </td>
                      <td className="tabular" style={{ textAlign: 'right' }}>
                        <div style={{ fontWeight: 700 }}>{formatINR(b.total_amount)}</div>
                        <div style={{ fontSize: 11.5, color: balance > 0.01 ? 'var(--danger)' : 'var(--sage)' }}>
                          {balance > 0.01 && b.payment_status !== 'void' ? `Due ${formatINR(balance)}` : `Paid ${formatINR(b.paid_amount)}`}
                        </div>
                      </td>
                      <td>
                        <span className={`badge badge-cap ${b.payment_status === 'paid' ? 'badge-sage' : b.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                          {b.payment_status}
                        </span>
                      </td>
                      <td style={{ textAlign: 'right' }}>
                        <div style={{ display: 'inline-flex', gap: 6, flexWrap: 'wrap', justifyContent: 'flex-end' }}>
                          <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(b.id, b.bill_number)}>
                            <Download size={13} /> PDF
                          </button>
                          <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPreviewBill(b)} title="Preview / Print">
                            <Printer size={13} />
                          </button>
                          {b.payment_status !== 'paid' && b.payment_status !== 'void' && (
                            <button
                              type="button"
                              className="btn btn-emerald btn-sm"
                              onClick={() => {
                                setPayTarget(b)
                                setPayForm({ paid_amount: b.total_amount, payment_method: b.payment_method || 'upi' })
                              }}
                            >
                              <CreditCard size={13} /> Pay
                            </button>
                          )}
                          <button type="button" className="btn btn-ghost btn-sm" onClick={() => copyFeedbackLink(b)} title="Copy feedback link">
                            {copiedId === b.id ? <Check size={13} color="var(--sage)" /> : <Link2 size={13} />}
                          </button>
                          {b.payment_status !== 'void' && (
                            <button type="button" className="btn btn-ghost btn-sm" onClick={() => voidBill(b)} title="Void bill">
                              <Ban size={13} color="var(--danger)" />
                            </button>
                          )}
                        </div>
                      </td>
                    </tr>
                  )
                })
              )}
            </tbody>
          </table>
        </div>

        <div className="mobile-only">
          <div className="mobile-cards-list">
            {loading ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>Loading bills...</div>
            ) : bills.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No bills found.</div>
            ) : (
              bills.map((b) => {
                const balance = Math.max(0, Number(b.total_amount || 0) - Number(b.paid_amount || 0))
                return (
                  <div key={b.id} className="mobile-record-card">
                    <div className="mobile-record-head">
                      <div>
                        <div style={{ fontWeight: 700, fontSize: 14.5 }}>{b.client_name}</div>
                        <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{b.bill_number} • {b.bill_date}</div>
                      </div>
                      <div style={{ textAlign: 'right' }}>
                        <div className="tabular" style={{ fontWeight: 700, fontSize: 15.5 }}>{formatINR(b.total_amount)}</div>
                        <span className={`badge badge-cap ${b.payment_status === 'paid' ? 'badge-sage' : b.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                          {b.payment_status}
                        </span>
                      </div>
                    </div>
                    <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                      {(b.items || []).map((it) => it.description).join(', ') || '—'}
                    </div>
                    {balance > 0.01 && b.payment_status !== 'void' && (
                      <div style={{ fontSize: 12, color: 'var(--danger)', fontWeight: 600 }}>Balance Due: {formatINR(balance)}</div>
                    )}
                    <div className="mobile-record-actions">
                      <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(b.id, b.bill_number)}>
                        <Download size={13} /> PDF Receipt
                      </button>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPreviewBill(b)}>
                        <Printer size={13} /> Print
                      </button>
                      {b.payment_status !== 'paid' && b.payment_status !== 'void' && (
                        <button
                          type="button"
                          className="btn btn-emerald btn-sm"
                          onClick={() => {
                            setPayTarget(b)
                            setPayForm({ paid_amount: b.total_amount, payment_method: b.payment_method || 'upi' })
                          }}
                        >
                          <CreditCard size={13} /> Pay
                        </button>
                      )}
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => copyFeedbackLink(b)}>
                        {copiedId === b.id ? <Check size={13} color="var(--sage)" /> : <Link2 size={13} />}
                        {copiedId === b.id ? 'Copied' : 'Feedback'}
                      </button>
                    </div>
                  </div>
                )
              })
            )}
          </div>
        </div>
      </div>

      {showCreate && (
        <Modal title="Create New Bill" wide onClose={() => setShowCreate(false)}>
          <form onSubmit={createBill} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <div className="entry-grid">
              <div className="field mobile-span-2 col-span-3">
                <label className="label">Client <span className="req">*</span></label>
                <select className="select" required value={form.client_id} onChange={(e) => setForm({ ...form, client_id: e.target.value })}>
                  <option value="">-- Select Client --</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>{c.name} ({c.mobile})</option>
                  ))}
                </select>
              </div>
              <div className="field mobile-span-2">
                <label className="label">Bill Date</label>
                <input type="date" className="input" value={form.bill_date} onChange={(e) => setForm({ ...form, bill_date: e.target.value })} />
              </div>
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {form.items.map((it, idx) => (
                <div
                  key={idx}
                  style={{ border: '1px solid var(--border)', borderRadius: 10, padding: 12, background: 'var(--surface-warm)', display: 'flex', flexDirection: 'column', gap: 10 }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <span style={{ fontWeight: 700, fontSize: 12.5, color: 'var(--ink-muted)' }}>Item #{idx + 1}</span>
                    {form.items.length > 1 && (
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ padding: '4px 6px', minHeight: 28 }}
                        onClick={() => setForm((p) => ({ ...p, items: p.items.filter((_, i) => i !== idx) }))}
                      >
                        <Trash2 size={14} color="var(--danger)" />
                      </button>
                    )}
                  </div>
                  <div className="entry-grid">
                    <div className="field mobile-span-2 col-span-2">
                      <label className="label">Service <span className="req">*</span></label>
                      <select
                        className="select"
                        required={it.service_id !== '__custom__'}
                        value={it.service_id}
                        onChange={(e) => setLineService(idx, e.target.value)}
                      >
                        <option value="">-- Choose Service --</option>
                        {services.map((s) => (
                          <option key={s.id} value={s.id}>{s.name} — {formatINR(s.charges)}</option>
                        ))}
                        <option value="__custom__">Other (Custom Item)</option>
                      </select>
                      {it.service_id === '__custom__' && (
                        <input
                          className="input"
                          style={{ marginTop: 6 }}
                          required
                          placeholder="Enter service description..."
                          value={it.description}
                          onChange={(e) => setForm((p) => ({
                            ...p,
                            items: p.items.map((x, i) => (i === idx ? { ...x, description: e.target.value } : x)),
                          }))}
                        />
                      )}
                    </div>
                    <div className="field">
                      <label className="label">Charges (₹)</label>
                      <input
                        type="number"
                        inputMode="decimal"
                        min={0}
                        step="0.01"
                        className="input tabular"
                        value={it.unit_price}
                        onChange={(e) => setForm((p) => ({
                          ...p,
                          items: p.items.map((x, i) => (i === idx ? { ...x, unit_price: e.target.value } : x)),
                        }))}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Qty</label>
                      <input
                        type="number"
                        inputMode="numeric"
                        min={1}
                        className="input tabular"
                        value={it.qty}
                        onChange={(e) => setForm((p) => ({
                          ...p,
                          items: p.items.map((x, i) => (i === idx ? { ...x, qty: e.target.value } : x)),
                        }))}
                      />
                    </div>
                  </div>
                </div>
              ))}
              <div>
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => setForm((p) => ({ ...p, items: [...p.items, emptyBillLine()] }))}
                >
                  <Plus size={13} /> Add Service
                </button>
              </div>
            </div>

            <div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 6 }}>
                <label className="label">Payment Method</label>
                <button type="button" className="btn btn-ghost btn-sm" onClick={() => setShowDiscountGst((v) => !v)}>
                  {showDiscountGst ? 'Hide Discount / GST' : '+ Discount / GST'}
                </button>
              </div>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {[
                  { id: 'upi', label: 'UPI / GPay' },
                  { id: 'cash', label: 'Cash' },
                  { id: 'card', label: 'Card' },
                  { id: 'bank_transfer', label: 'Bank' },
                  { id: 'unpaid', label: 'Pay Later (Unpaid)' },
                ].map((opt) => (
                  <button
                    key={opt.id}
                    type="button"
                    className={`btn btn-sm ${paymentMode === opt.id ? 'btn-primary' : 'btn-secondary'}`}
                    onClick={() => setPaymentMode(opt.id)}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            {showDiscountGst && (
              <div className="entry-grid">
                <div className="field">
                  <label className="label">Discount (₹)</label>
                  <input type="number" inputMode="decimal" min={0} step="0.01" className="input input-sm tabular" value={form.discount_amount} onChange={(e) => setForm({ ...form, discount_amount: e.target.value })} />
                </div>
                <div className="field">
                  <label className="label">GST (%)</label>
                  <input type="number" inputMode="decimal" min={0} max={28} step="0.5" className="input input-sm tabular" value={form.tax_pct} onChange={(e) => setForm({ ...form, tax_pct: e.target.value })} />
                </div>
                {paymentMode !== 'unpaid' && (
                  <div className="field">
                    <label className="label">Paid Now (₹)</label>
                    <input type="number" inputMode="decimal" min={0} step="0.01" placeholder={String(formTotal)} className="input input-sm tabular" value={form.paid_amount} onChange={(e) => setForm({ ...form, paid_amount: e.target.value })} />
                  </div>
                )}
                <div className="field">
                  <label className="label">Note</label>
                  <input className="input input-sm" placeholder="Optional note" value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
                </div>
              </div>
            )}

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10, flexWrap: 'wrap', paddingTop: 10, borderTop: '1px solid var(--border)' }}>
              <div className="tabular" style={{ fontWeight: 700, fontSize: 18 }}>
                Total: {formatINR(formTotal)}
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <button type="button" className="btn btn-secondary" onClick={() => setShowCreate(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary" disabled={saving}>{saving ? 'Creating...' : 'Create & View Receipt'}</button>
              </div>
            </div>
          </form>
        </Modal>
      )}

      {payTarget && (
        <Modal title={`Record Payment — ${payTarget.bill_number}`} onClose={() => setPayTarget(null)}>
          <form onSubmit={submitPayment} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div style={{ fontSize: 13.5, color: 'var(--ink-muted)' }}>
              Client: <strong>{payTarget.client_name}</strong> • Total: <strong>{formatINR(payTarget.total_amount)}</strong>
            </div>
            <div className="grid-2">
              <div className="field">
                <label className="label">Paid Amount (₹)</label>
                <input
                  type="number"
                  inputMode="decimal"
                  min={0}
                  max={payTarget.total_amount}
                  step="0.01"
                  className="input tabular"
                  required
                  value={payForm.paid_amount}
                  onChange={(e) => setPayForm({ ...payForm, paid_amount: e.target.value })}
                />
              </div>
              <div className="field">
                <label className="label">Payment Method</label>
                <select className="select" value={payForm.payment_method} onChange={(e) => setPayForm({ ...payForm, payment_method: e.target.value })}>
                  <option value="upi">UPI</option>
                  <option value="cash">Cash</option>
                  <option value="card">Card</option>
                  <option value="bank_transfer">Bank Transfer</option>
                </select>
              </div>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setPayTarget(null)}>Cancel</button>
              <button type="submit" className="btn btn-emerald" disabled={saving}>{saving ? 'Saving...' : 'Save Payment'}</button>
            </div>
          </form>
        </Modal>
      )}

      <ReceiptModal bill={previewBill} center={center} onClose={() => setPreviewBill(null)} />
    </div>
  )
}
