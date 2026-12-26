import React, { useEffect, useMemo, useState } from 'react'
import { Plus, Download, Printer, CreditCard, Search, Link2, Check, Ban, Pencil, ChevronDown } from 'lucide-react'
import { apiRequest, downloadBillPDF, formatAadhaar, formatINR } from '../api/client'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'
import ReceiptModal from '../components/ReceiptModal'
import BillEditorForm from '../components/BillEditorForm'

export default function BillingPage() {
  const { center } = useAuth()

  const [bills, setBills] = useState([])
  const [clients, setClients] = useState([])
  const [services, setServices] = useState([])
  const [statusFilter, setStatusFilter] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showBillModal, setShowBillModal] = useState(false)
  const [editingBill, setEditingBill] = useState(null)
  const [saving, setSaving] = useState(false)

  const [payTarget, setPayTarget] = useState(null)
  const [payForm, setPayForm] = useState({ payment_status: 'paid', paid_amount: 0, payment_method: 'upi' })
  const [payError, setPayError] = useState('')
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
        apiRequest('/api/services'),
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

  const openCreateModal = () => {
    setEditingBill(null)
    setShowBillModal(true)
  }

  const openEditModal = (b) => {
    setEditingBill(b)
    setShowBillModal(true)
  }

  const openPayModal = (b, useCurrentStatus = false) => {
    const status = useCurrentStatus ? (b.payment_status || 'unpaid') : 'paid'
    setPayTarget(b)
    setPayError('')
    setPayForm({
      payment_status: status,
      paid_amount: status === 'paid' ? b.total_amount : status === 'unpaid' ? 0 : b.paid_amount,
      payment_method: b.payment_method || 'upi',
    })
  }

  const selectPayStatus = (nextStatus) => {
    if (!payTarget) return
    setPayError('')
    setPayForm((prev) => ({
      ...prev,
      payment_status: nextStatus,
      paid_amount:
        nextStatus === 'paid'
          ? payTarget.total_amount
          : nextStatus === 'unpaid'
            ? 0
            : Number(prev.paid_amount) > 0 && Number(prev.paid_amount) < Number(payTarget.total_amount)
              ? prev.paid_amount
              : '',
    }))
  }

  const submitPayment = async (e) => {
    e.preventDefault()
    if (!payTarget) return
    setPayError('')

    const total = Number(payTarget.total_amount || 0)
    const paidVal = Number(payForm.paid_amount || 0)
    if (payForm.payment_status === 'partial' && total > 0 && (paidVal <= 0 || paidVal >= total - 0.01)) {
      setPayError('For Partial status, enter a paid amount between ₹1 and less than Net Total.')
      return
    }

    setSaving(true)
    try {
      const res = await apiRequest(`/api/bills/${payTarget.id}/payment`, {
        method: 'PATCH',
        body: {
          payment_status: payForm.payment_status,
          paid_amount:
            payForm.payment_status === 'paid'
              ? total
              : payForm.payment_status === 'unpaid'
                ? 0
                : paidVal,
          payment_method:
            payForm.payment_status === 'paid' || payForm.payment_status === 'partial'
              ? payForm.payment_method
              : '',
        },
      })
      setPayTarget(null)
      if (res.bill?.payment_status !== 'void') {
        setPreviewBill(res.bill)
      }
      loadAll()
    } catch (err) {
      setPayError(err.message)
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

  const statusBadgeClass = (st) =>
    st === 'paid' ? 'badge-sage' : st === 'void' ? 'badge-danger' : 'badge-amber'

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Billing &amp; Receipts</h1>
          <p className="page-sub">Create, edit bills and receipts, add services, change status, and download PDF receipts.</p>
        </div>
        <button type="button" className="btn btn-primary btn-sm" onClick={openCreateModal}>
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
                        <div style={{ fontSize: 11.5, color: balance > 0.01 && b.payment_status !== 'void' ? 'var(--danger)' : 'var(--sage)' }}>
                          {balance > 0.01 && b.payment_status !== 'void' ? `Due ${formatINR(balance)}` : `Paid ${formatINR(b.paid_amount)}`}
                        </div>
                      </td>
                      <td>
                        <button
                          type="button"
                          className={`badge badge-cap ${statusBadgeClass(b.payment_status)}`}
                          style={{ border: 'none', cursor: 'pointer' }}
                          onClick={() => openPayModal(b, true)}
                          title="Click to change status"
                        >
                          {b.payment_status} <ChevronDown size={11} />
                        </button>
                      </td>
                      <td style={{ textAlign: 'right' }}>
                        <div style={{ display: 'inline-flex', gap: 6, flexWrap: 'wrap', justifyContent: 'flex-end' }}>
                          <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(b.id, b.bill_number)}>
                            <Download size={13} /> PDF
                          </button>
                          <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPreviewBill(b)} title="Preview / Edit Receipt">
                            <Printer size={13} />
                          </button>
                          <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEditModal(b)} title="Edit Bill & Services">
                            <Pencil size={13} /> Edit
                          </button>
                          {b.payment_status !== 'paid' && b.payment_status !== 'void' && (
                            <button
                              type="button"
                              className="btn btn-emerald btn-sm"
                              onClick={() => openPayModal(b, false)}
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
                        <button
                          type="button"
                          className={`badge badge-cap ${statusBadgeClass(b.payment_status)}`}
                          style={{ border: 'none', cursor: 'pointer' }}
                          onClick={() => openPayModal(b, true)}
                        >
                          {b.payment_status} <ChevronDown size={11} />
                        </button>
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
                        <Printer size={13} /> Receipt
                      </button>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEditModal(b)}>
                        <Pencil size={13} /> Edit
                      </button>
                      {b.payment_status !== 'paid' && b.payment_status !== 'void' && (
                        <button
                          type="button"
                          className="btn btn-emerald btn-sm"
                          onClick={() => openPayModal(b, false)}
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

      {showBillModal && (
        <Modal
          title={editingBill ? `Edit Bill — ${editingBill.bill_number}` : 'Create New Bill'}
          wide
          onClose={() => {
            setShowBillModal(false)
            setEditingBill(null)
          }}
        >
          <BillEditorForm
            key={editingBill ? `edit-${editingBill.id}` : 'create-new'}
            initialBill={editingBill}
            clients={clients}
            services={services}
            onCancel={() => {
              setShowBillModal(false)
              setEditingBill(null)
            }}
            onSaved={(savedBill) => {
              setShowBillModal(false)
              setEditingBill(null)
              setPreviewBill(savedBill)
              loadAll()
            }}
          />
        </Modal>
      )}

      {payTarget && (
        <Modal title={`Update Status & Payment — ${payTarget.bill_number}`} onClose={() => setPayTarget(null)}>
          <form onSubmit={submitPayment} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div style={{ fontSize: 13.5, color: 'var(--ink-muted)' }}>
              Client: <strong>{payTarget.client_name}</strong> • Total: <strong>{formatINR(payTarget.total_amount)}</strong>
            </div>

            {payError && <div className="alert-error" style={{ marginBottom: 0 }}>{payError}</div>}

            <div className="field">
              <label className="label">Status</label>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {[
                  { id: 'paid', label: 'Paid', cls: 'btn-emerald' },
                  { id: 'partial', label: 'Partial', cls: 'btn-primary' },
                  { id: 'unpaid', label: 'Unpaid', cls: 'btn-primary' },
                  { id: 'void', label: 'Void', cls: 'btn-danger' },
                ].map((opt) => (
                  <button
                    key={opt.id}
                    type="button"
                    className={`btn btn-sm ${payForm.payment_status === opt.id ? opt.cls : 'btn-secondary'}`}
                    onClick={() => selectPayStatus(opt.id)}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            {(payForm.payment_status === 'paid' || payForm.payment_status === 'partial') && (
              <div className={payForm.payment_status === 'partial' ? 'grid-2' : ''}>
                {payForm.payment_status === 'partial' && (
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
                )}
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
            )}

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap', paddingTop: 6 }}>
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => {
                  const target = payTarget
                  setPayTarget(null)
                  openEditModal(target)
                }}
              >
                <Pencil size={13} /> Edit Services / Amounts
              </button>
              <div style={{ display: 'flex', gap: 8 }}>
                <button type="button" className="btn btn-secondary" onClick={() => setPayTarget(null)}>Cancel</button>
                <button type="submit" className="btn btn-emerald" disabled={saving}>{saving ? 'Saving...' : 'Save Status'}</button>
              </div>
            </div>
          </form>
        </Modal>
      )}

      <ReceiptModal
        bill={previewBill}
        center={center}
        clients={clients}
        services={services}
        onClose={() => setPreviewBill(null)}
        onUpdated={(updated) => {
          setPreviewBill(updated)
          loadAll()
        }}
      />
    </div>
  )
}
