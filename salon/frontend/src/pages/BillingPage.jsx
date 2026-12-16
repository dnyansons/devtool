import React, { useEffect, useMemo, useState } from 'react'
import { Plus, Receipt, Printer, CreditCard, Trash2, Search, QrCode, CheckCircle2, Save, MessageCircle } from 'lucide-react'
import { apiRequest, formatINR, todayISO } from '../api/client'
import { buildInvoiceWhatsAppUrl } from '../contact'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'
import InvoicePrintModal from '../components/InvoicePrintModal'
import UpiQrBox from '../components/UpiQrBox'

export default function BillingPage({ pendingBillAppointment, onClearPendingAppointment }) {
  const { salon, user, hasModule, updateProfileState } = useAuth()
  const staffEnabled = hasModule('staff')

  const [invoices, setInvoices] = useState([])
  const [customers, setCustomers] = useState([])
  const [services, setServices] = useState([])
  const [staffList, setStaffList] = useState([])
  const [statusFilter, setStatusFilter] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showCreate, setShowCreate] = useState(false)
  const [createErr, setCreateErr] = useState('')
  const [saving, setSaving] = useState(false)
  const [showCreateQR, setShowCreateQR] = useState(false)
  const [invForm, setInvForm] = useState({
    customer_id: '',
    appointment_id: null,
    invoice_date: todayISO(),
    discount_amount: 0,
    tax_pct: 0,
    paid_amount: 0,
    payment_method: 'upi',
    notes: '',
    items: [],
  })

  const [payTarget, setPayTarget] = useState(null)
  const [payForm, setPayForm] = useState({ paid_amount: 0, payment_method: 'upi' })
  const [showPayQR, setShowPayQR] = useState(false)

  const [qrTarget, setQrTarget] = useState(null)
  const [qrAmount, setQrAmount] = useState(0)
  const [upiInput, setUpiInput] = useState('')
  const [upiBusy, setUpiBusy] = useState(false)
  const [upiNotice, setUpiNotice] = useState('')

  const [printInvoice, setPrintInvoice] = useState(null)

  useEffect(() => {
    setUpiInput(salon?.upi_id || '')
  }, [salon?.upi_id])

  const loadAll = async () => {
    setLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams()
      if (statusFilter) qs.set('status', statusFilter)
      if (query.trim()) qs.set('q', query.trim())
      const [invRes, custRes, svcRes] = await Promise.all([
        apiRequest(`/api/invoices?${qs.toString()}`),
        apiRequest('/api/customers'),
        apiRequest('/api/services?active=1'),
      ])
      setInvoices(invRes.invoices || [])
      setCustomers(custRes.customers || [])
      setServices(svcRes.services || [])
      if (staffEnabled) {
        const stRes = await apiRequest('/api/staff?active=1')
        setStaffList(stRes.staff || [])
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(loadAll, 150)
    return () => clearTimeout(t)
  }, [statusFilter, query, staffEnabled])

  useEffect(() => {
    if (!pendingBillAppointment) return
    const a = pendingBillAppointment
    const items = (a.services || []).map((s) => ({
      service_id: String(s.service_id),
      staff_id: a.staff_id ? String(a.staff_id) : '',
      description: s.service_name,
      qty: 1,
      unit_price: s.price_inr,
    }))
    const total = items.reduce((sum, it) => sum + Number(it.qty) * Number(it.unit_price), 0)
    setInvForm({
      customer_id: String(a.customer_id),
      appointment_id: a.id,
      invoice_date: a.appointment_date || todayISO(),
      discount_amount: 0,
      tax_pct: 0,
      paid_amount: total,
      payment_method: 'upi',
      notes: '',
      items,
    })
    setCreateErr('')
    setShowCreateQR(false)
    setShowCreate(true)
    if (onClearPendingAppointment) onClearPendingAppointment()
  }, [pendingBillAppointment, onClearPendingAppointment])

  const openNewInvoice = () => {
    const firstSvc = services[0]
    const initItems = firstSvc
      ? [
          {
            service_id: String(firstSvc.id),
            staff_id: staffList[0] ? String(staffList[0].id) : '',
            description: firstSvc.name,
            qty: 1,
            unit_price: firstSvc.price_inr,
          },
        ]
      : [{ service_id: '', staff_id: '', description: '', qty: 1, unit_price: 0 }]

    const initTotal = initItems.reduce((s, it) => s + Number(it.qty) * Number(it.unit_price), 0)
    setInvForm({
      customer_id: customers[0] ? String(customers[0].id) : '',
      appointment_id: null,
      invoice_date: todayISO(),
      discount_amount: 0,
      tax_pct: 0,
      paid_amount: initTotal,
      payment_method: 'upi',
      notes: '',
      items: initItems,
    })
    setCreateErr('')
    setShowCreateQR(false)
    setShowCreate(true)
  }

  const updateItem = (idx, patch) => {
    setInvForm((prev) => {
      const next = [...prev.items]
      next[idx] = { ...next[idx], ...patch }
      return { ...prev, items: next }
    })
  }

  const addItemRow = () => {
    const firstSvc = services[0]
    setInvForm((prev) => ({
      ...prev,
      items: [
        ...prev.items,
        firstSvc
          ? { service_id: String(firstSvc.id), staff_id: '', description: firstSvc.name, qty: 1, unit_price: firstSvc.price_inr }
          : { service_id: '', staff_id: '', description: '', qty: 1, unit_price: 0 },
      ],
    }))
  }

  const removeItemRow = (idx) => {
    setInvForm((prev) => ({
      ...prev,
      items: prev.items.filter((_, i) => i !== idx),
    }))
  }

  const totals = useMemo(() => {
    const sub = invForm.items.reduce((s, it) => s + Number(it.qty || 0) * Number(it.unit_price || 0), 0)
    const disc = Math.min(Math.max(Number(invForm.discount_amount || 0), 0), sub)
    const taxable = sub - disc
    const tax = taxable * (Number(invForm.tax_pct || 0) / 100)
    const total = taxable + tax
    return { sub, disc, tax, total }
  }, [invForm.items, invForm.discount_amount, invForm.tax_pct])

  const createInvoice = async ({ collectViaUpiScanner = false } = {}) => {
    setCreateErr('')
    setSaving(true)
    try {
      const payload = {
        customer_id: Number(invForm.customer_id),
        appointment_id: invForm.appointment_id || null,
        invoice_date: invForm.invoice_date,
        discount_amount: Number(invForm.discount_amount || 0),
        tax_pct: Number(invForm.tax_pct || 0),
        paid_amount: collectViaUpiScanner ? 0 : Number(invForm.paid_amount || 0),
        payment_method: collectViaUpiScanner ? '' : invForm.payment_method,
        notes: invForm.notes,
        items: invForm.items.map((it) => ({
          service_id: it.service_id ? Number(it.service_id) : null,
          staff_id: it.staff_id ? Number(it.staff_id) : null,
          description: it.description,
          qty: Number(it.qty || 1),
          unit_price: Number(it.unit_price || 0),
        })),
      }
      const created = await apiRequest('/api/invoices', { method: 'POST', body: payload })
      setShowCreate(false)
      loadAll()
      if (collectViaUpiScanner) {
        openUpiScanner(created)
      } else {
        setPrintInvoice(created)
      }
    } catch (err) {
      setCreateErr(err.message)
    } finally {
      setSaving(false)
    }
  }

  const submitInvoice = (e) => {
    e.preventDefault()
    createInvoice({ collectViaUpiScanner: false })
  }

  const openPaymentModal = (inv) => {
    setPayTarget(inv)
    setShowPayQR(false)
    setPayForm({
      paid_amount: inv.total_amount,
      payment_method: inv.payment_method || 'upi',
    })
  }

  const openUpiScanner = (inv) => {
    const balance = Math.max(0, Number(inv.total_amount || 0) - Number(inv.paid_amount || 0))
    setQrTarget(inv)
    setQrAmount(Number(balance.toFixed(2)))
    setUpiInput(salon?.upi_id || '')
    setUpiNotice('')
  }

  const saveSalonUpiId = async () => {
    const clean = upiInput.trim().toLowerCase()
    if (!clean || !clean.includes('@')) {
      setUpiNotice('Enter a valid UPI ID (e.g. yoursalon@okaxis)')
      return
    }
    setUpiBusy(true)
    setUpiNotice('')
    try {
      const res = await apiRequest('/api/profile', {
        method: 'PUT',
        body: {
          user_name: user?.name || salon?.owner_name,
          user_email: user?.email || salon?.email,
          salon_name: salon?.name,
          owner_name: salon?.owner_name,
          phone: salon?.phone,
          email: salon?.email,
          address: salon?.address || '',
          city: salon?.city || '',
          state: salon?.state || '',
          pincode: salon?.pincode || '',
          tagline: salon?.tagline || '',
          gst_number: salon?.gst_number || '',
          opening_hours: salon?.opening_hours || '',
          website: salon?.website || '',
          instagram: salon?.instagram || '',
          about: salon?.about || '',
          upi_id: clean,
        },
      })
      updateProfileState(res.salon, res.user)
      setUpiNotice('UPI ID saved to salon profile!')
    } catch (err) {
      setUpiNotice(err.message)
    } finally {
      setUpiBusy(false)
    }
  }

  const confirmUpiPayment = async () => {
    if (!qrTarget) return
    const collect = Math.max(0, Number(qrAmount || 0))
    if (collect <= 0) return
    const newTotalPaid = Math.min(qrTarget.total_amount, Number(qrTarget.paid_amount || 0) + collect)
    setUpiBusy(true)
    try {
      const updated = await apiRequest(`/api/invoices/${qrTarget.id}/payment`, {
        method: 'PATCH',
        body: {
          paid_amount: newTotalPaid,
          payment_method: 'upi',
          action: 'pay',
        },
      })
      setQrTarget(null)
      setPrintInvoice(updated)
      loadAll()
    } catch (err) {
      setUpiNotice(err.message)
    } finally {
      setUpiBusy(false)
    }
  }

  const submitPayment = async (e) => {
    e.preventDefault()
    try {
      await apiRequest(`/api/invoices/${payTarget.id}/payment`, {
        method: 'PATCH',
        body: {
          paid_amount: Number(payForm.paid_amount),
          payment_method: payForm.payment_method,
          action: 'pay',
        },
      })
      setPayTarget(null)
      loadAll()
    } catch (err) {
      setError(err.message)
    }
  }

  const voidInvoice = async (inv) => {
    try {
      await apiRequest(`/api/invoices/${inv.id}/payment`, {
        method: 'PATCH',
        body: { action: 'void' },
      })
      loadAll()
    } catch (err) {
      setError(err.message)
    }
  }

  const kpis = useMemo(() => {
    let paid = 0
    let pending = 0
    for (const inv of invoices) {
      if (inv.payment_status === 'void') continue
      paid += inv.paid_amount
      if (inv.total_amount > inv.paid_amount) {
        pending += inv.total_amount - inv.paid_amount
      }
    }
    return { paid, pending, count: invoices.length }
  }, [invoices])

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Billing &amp; Invoices</h1>
          <p className="page-sub">Generate itemized invoices, UPI QR payment scanners, and printable salon receipts.</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={openNewInvoice}>
          <Plus size={16} /> New Invoice
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="grid-3" style={{ marginBottom: 18 }}>
        <div className="card">
          <div className="kpi-label">Collected (Filtered)</div>
          <div className="kpi-value" style={{ color: 'var(--sage)' }}>{formatINR(kpis.paid)}</div>
        </div>
        <div className="card">
          <div className="kpi-label">Pending Balance</div>
          <div className="kpi-value" style={{ color: 'var(--amber)' }}>{formatINR(kpis.pending)}</div>
        </div>
        <div className="card">
          <div className="kpi-label">Invoices Listed</div>
          <div className="kpi-value">{kpis.count}</div>
        </div>
      </div>

      <div className="card" style={{ marginBottom: 18, padding: 14, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
        <div className="tabs">
          {[
            { v: '', label: 'All' },
            { v: 'paid', label: 'Paid' },
            { v: 'partial', label: 'Partial' },
            { v: 'unpaid', label: 'Unpaid' },
            { v: 'void', label: 'Void' },
          ].map((t) => (
            <button key={t.v} type="button" className={`tab-btn ${statusFilter === t.v ? 'active' : ''}`} onClick={() => setStatusFilter(t.v)}>
              {t.label}
            </button>
          ))}
        </div>

        <div style={{ position: 'relative', minWidth: 240, flex: '1 1 240px', maxWidth: 340 }}>
          <Search size={15} style={{ position: 'absolute', left: 11, top: 12, color: 'var(--ink-muted)' }} />
          <input
            className="input"
            style={{ paddingLeft: 34 }}
            placeholder="Search invoice # or customer..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
      </div>

      <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
        {loading ? (
          <div style={{ padding: 24 }}>Loading invoices...</div>
        ) : invoices.length === 0 ? (
          <div style={{ padding: 36, textAlign: 'center', color: 'var(--ink-muted)' }}>
            No invoices found.
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Invoice #</th>
                  <th>Date</th>
                  <th>Customer</th>
                  <th>Items</th>
                  <th>Status</th>
                  <th style={{ textAlign: 'right' }}>Total</th>
                  <th style={{ textAlign: 'right' }}>Paid</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {invoices.map((inv) => (
                  <tr key={inv.id}>
                    <td className="tabular" style={{ fontWeight: 700 }}>{inv.invoice_number}</td>
                    <td className="tabular">{inv.invoice_date}</td>
                    <td>
                      <div style={{ fontWeight: 600 }}>{inv.customer_name}</div>
                      <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{inv.customer_phone}</div>
                    </td>
                    <td style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                      {(inv.items || []).map((it) => it.description).join(', ')}
                    </td>
                    <td>
                      <span
                        className={`badge ${
                          inv.payment_status === 'paid'
                            ? 'badge-sage'
                            : inv.payment_status === 'void'
                            ? 'badge-danger'
                            : 'badge-amber'
                        }`}
                      >
                        {inv.payment_status}
                      </span>
                      {inv.payment_method && (
                        <span style={{ fontSize: 11.5, color: 'var(--ink-muted)', marginLeft: 6, textTransform: 'uppercase' }}>
                          {inv.payment_method}
                        </span>
                      )}
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(inv.total_amount)}</td>
                    <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(inv.paid_amount)}</td>
                    <td>
                      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPrintInvoice(inv)} title="Print Receipt">
                          <Printer size={13} />
                        </button>
                        {inv.payment_status !== 'void' && buildInvoiceWhatsAppUrl(inv, salon) && (
                          <a
                            href={buildInvoiceWhatsAppUrl(inv, salon)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="btn btn-whatsapp btn-sm"
                            title="Share Bill on WhatsApp"
                          >
                            <MessageCircle size={13} /> Share
                          </a>
                        )}
                        {inv.payment_status !== 'paid' && inv.payment_status !== 'void' && (
                          <>
                            <button type="button" className="btn btn-secondary btn-sm" onClick={() => openUpiScanner(inv)} title="Generate Customer UPI Payment QR">
                              <QrCode size={13} /> UPI QR
                            </button>
                            <button type="button" className="btn btn-primary btn-sm" onClick={() => openPaymentModal(inv)}>
                              <CreditCard size={13} /> Pay
                            </button>
                          </>
                        )}
                        {inv.payment_status !== 'void' && (
                          <button type="button" className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} onClick={() => voidInvoice(inv)} title="Void Invoice">
                            Void
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {showCreate && (
        <Modal title="Create Invoice" subtitle="Add services, apply discounts, and collect via Cash, Card, or UPI QR." wide onClose={() => setShowCreate(false)}>
          {createErr && <div className="alert-error">{createErr}</div>}
          <form onSubmit={submitInvoice}>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Customer *</label>
                <select className="select" value={invForm.customer_id} onChange={(e) => setInvForm({ ...invForm, customer_id: e.target.value })} required>
                  <option value="">Select customer...</option>
                  {customers.map((c) => (
                    <option key={c.id} value={c.id}>{c.name} ({c.phone})</option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label>Invoice Date *</label>
                <input type="date" className="input" value={invForm.invoice_date} onChange={(e) => setInvForm({ ...invForm, invoice_date: e.target.value })} required />
              </div>
            </div>

            <div className="field">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 6 }}>
                <label style={{ margin: 0 }}>Line Items *</label>
                <button type="button" className="btn btn-secondary btn-sm" onClick={addItemRow}>
                  <Plus size={13} /> Add Line
                </button>
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {invForm.items.map((it, idx) => (
                  <div
                    key={idx}
                    className={`invoice-item-row ${staffEnabled ? 'with-staff' : ''}`}
                  >
                    <select
                      className="select"
                      value={it.service_id}
                      onChange={(e) => {
                        const sid = e.target.value
                        const svc = services.find((s) => String(s.id) === sid)
                        updateItem(idx, {
                          service_id: sid,
                          description: svc ? svc.name : it.description,
                          unit_price: svc ? svc.price_inr : it.unit_price,
                        })
                      }}
                    >
                      <option value="">Custom item...</option>
                      {services.map((s) => (
                        <option key={s.id} value={s.id}>{s.name} ({formatINR(s.price_inr)})</option>
                      ))}
                    </select>

                    {staffEnabled && (
                      <select className="select" value={it.staff_id} onChange={(e) => updateItem(idx, { staff_id: e.target.value })}>
                        <option value="">Staff (comm.)</option>
                        {staffList.map((st) => (
                          <option key={st.id} value={st.id}>{st.name} ({st.commission_pct}%)</option>
                        ))}
                      </select>
                    )}

                    <input
                      type="number"
                      min={1}
                      className="input"
                      value={it.qty}
                      onChange={(e) => updateItem(idx, { qty: e.target.value })}
                    />

                    <input
                      type="number"
                      min={0}
                      className="input"
                      value={it.unit_price}
                      onChange={(e) => updateItem(idx, { unit_price: e.target.value })}
                    />

                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      disabled={invForm.items.length === 1}
                      onClick={() => removeItemRow(idx)}
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                ))}
              </div>
            </div>

            <div className="grid-4" style={{ gap: 10 }}>
              <div className="field">
                <label>Discount (₹)</label>
                <input
                  type="number"
                  min={0}
                  className="input"
                  value={invForm.discount_amount}
                  onChange={(e) => setInvForm({ ...invForm, discount_amount: e.target.value })}
                />
              </div>
              <div className="field">
                <label>GST (%)</label>
                <select className="select" value={invForm.tax_pct} onChange={(e) => setInvForm({ ...invForm, tax_pct: Number(e.target.value) })}>
                  <option value={0}>0% (None)</option>
                  <option value={5}>5% GST</option>
                  <option value={18}>18% GST</option>
                </select>
              </div>
              <div className="field">
                <label>Amount Paid (₹)</label>
                <input
                  type="number"
                  min={0}
                  step="0.01"
                  className="input"
                  value={invForm.paid_amount}
                  onChange={(e) => setInvForm({ ...invForm, paid_amount: e.target.value })}
                />
              </div>
              <div className="field">
                <label>Method</label>
                <select
                  className="select"
                  value={invForm.payment_method}
                  onChange={(e) => {
                    setInvForm({ ...invForm, payment_method: e.target.value })
                    if (e.target.value !== 'upi') setShowCreateQR(false)
                  }}
                >
                  <option value="upi">UPI / Online</option>
                  <option value="cash">Cash</option>
                  <option value="card">Card</option>
                </select>
              </div>
            </div>

            {invForm.payment_method === 'upi' && (
              <div
                style={{
                  border: '1px solid #e7d6cd',
                  background: '#fffaf7',
                  borderRadius: 11,
                  padding: 12,
                  marginBottom: 14,
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                  <div style={{ fontSize: 13 }}>
                    <strong>UPI / Online Selected:</strong> Generate a scannable QR code for the customer to pay{' '}
                    <span className="tabular" style={{ fontWeight: 700 }}>{formatINR(Number(invForm.paid_amount || totals.total))}</span>.
                  </div>
                  <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowCreateQR((v) => !v)}>
                    <QrCode size={14} /> {showCreateQR ? 'Hide QR Preview' : 'Preview Amount Scanner'}
                  </button>
                </div>

                {showCreateQR && (
                  <div style={{ marginTop: 12 }}>
                    <div className="field" style={{ marginBottom: 10 }}>
                      <label>Salon UPI ID</label>
                      <div style={{ display: 'flex', gap: 8 }}>
                        <input
                          className="input"
                          placeholder="e.g. yoursalon@okaxis"
                          value={upiInput}
                          onChange={(e) => setUpiInput(e.target.value.toLowerCase().trim())}
                        />
                        <button type="button" className="btn btn-secondary btn-sm" disabled={upiBusy} onClick={saveSalonUpiId}>
                          <Save size={13} /> Save
                        </button>
                      </div>
                      {upiNotice && <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{upiNotice}</span>}
                    </div>
                    <UpiQrBox
                      upiId={upiInput}
                      salonName={salon?.name}
                      amount={Number(invForm.paid_amount || totals.total)}
                      note={`Salon Bill ${invForm.invoice_date}`}
                      size={170}
                    />
                  </div>
                )}
              </div>
            )}

            <div style={{ background: 'var(--surface-alt)', borderRadius: 10, padding: '12px 16px', marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8 }}>
              <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>
                Subtotal {formatINR(totals.sub)} • Discount -{formatINR(totals.disc)} • Tax {formatINR(totals.tax)}
              </div>
              <div className="tabular" style={{ fontSize: 18, fontWeight: 700 }}>
                Grand Total: {formatINR(totals.total)}
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, flexWrap: 'wrap' }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowCreate(false)}>Cancel</button>
              {invForm.payment_method === 'upi' && (
                <button
                  type="button"
                  className="btn btn-secondary"
                  disabled={saving}
                  onClick={() => createInvoice({ collectViaUpiScanner: true })}
                >
                  <QrCode size={15} /> Save &amp; Open UPI Scanner
                </button>
              )}
              <button type="submit" className="btn btn-primary" disabled={saving}>
                <Receipt size={15} /> {saving ? 'Generating...' : 'Save & View Receipt'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {payTarget && (
        <Modal
          title={`Record Payment — ${payTarget.invoice_number}`}
          subtitle={`Total: ${formatINR(payTarget.total_amount)} • Currently paid: ${formatINR(payTarget.paid_amount)}`}
          onClose={() => setPayTarget(null)}
        >
          <form onSubmit={submitPayment}>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Total Paid Amount (₹)</label>
                <input
                  type="number"
                  min={0}
                  max={payTarget.total_amount}
                  step="0.01"
                  className="input"
                  value={payForm.paid_amount}
                  onChange={(e) => setPayForm({ ...payForm, paid_amount: e.target.value })}
                  required
                />
              </div>
              <div className="field">
                <label>Payment Method</label>
                <select
                  className="select"
                  value={payForm.payment_method}
                  onChange={(e) => {
                    setPayForm({ ...payForm, payment_method: e.target.value })
                    if (e.target.value !== 'upi') setShowPayQR(false)
                  }}
                >
                  <option value="upi">UPI / Online</option>
                  <option value="cash">Cash</option>
                  <option value="card">Card</option>
                </select>
              </div>
            </div>

            {payForm.payment_method === 'upi' && (
              <div style={{ marginBottom: 14 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 10 }}>
                  <span style={{ fontSize: 13, color: 'var(--ink-muted)' }}>
                    Customer paying via UPI / Online?
                  </span>
                  <button type="button" className="btn btn-secondary btn-sm" onClick={() => setShowPayQR((v) => !v)}>
                    <QrCode size={14} /> {showPayQR ? 'Hide Scanner' : 'Generate Amount Scanner'}
                  </button>
                </div>

                {showPayQR && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                    <div className="field" style={{ marginBottom: 0 }}>
                      <label>Salon UPI ID</label>
                      <div style={{ display: 'flex', gap: 8 }}>
                        <input
                          className="input"
                          placeholder="e.g. yoursalon@okaxis"
                          value={upiInput}
                          onChange={(e) => setUpiInput(e.target.value.toLowerCase().trim())}
                        />
                        <button type="button" className="btn btn-secondary btn-sm" disabled={upiBusy} onClick={saveSalonUpiId}>
                          <Save size={13} /> Save
                        </button>
                      </div>
                      {upiNotice && <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{upiNotice}</span>}
                    </div>
                    <UpiQrBox
                      upiId={upiInput}
                      salonName={salon?.name}
                      amount={Math.max(0, Number(payForm.paid_amount || 0) - Number(payTarget.paid_amount || 0)) || payForm.paid_amount}
                      note={payTarget.invoice_number}
                      size={185}
                    />
                  </div>
                )}
              </div>
            )}

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setPayTarget(null)}>Cancel</button>
              <button type="submit" className="btn btn-primary">Update Payment</button>
            </div>
          </form>
        </Modal>
      )}

      {qrTarget && (
        <Modal
          title={`Customer UPI Scanner — ${qrTarget.invoice_number}`}
          subtitle={`${qrTarget.customer_name} • Balance Due: ${formatINR(Math.max(0, qrTarget.total_amount - qrTarget.paid_amount))}`}
          onClose={() => setQrTarget(null)}
        >
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>Amount to Pay (₹)</label>
                <input
                  type="number"
                  min={1}
                  max={Math.max(1, qrTarget.total_amount - qrTarget.paid_amount)}
                  step="0.01"
                  className="input"
                  value={qrAmount}
                  onChange={(e) => setQrAmount(e.target.value)}
                />
              </div>
              <div className="field" style={{ marginBottom: 0 }}>
                <label>Salon UPI ID</label>
                <div style={{ display: 'flex', gap: 6 }}>
                  <input
                    className="input"
                    placeholder="yoursalon@okaxis"
                    value={upiInput}
                    onChange={(e) => setUpiInput(e.target.value.toLowerCase().trim())}
                  />
                  <button type="button" className="btn btn-secondary btn-sm" disabled={upiBusy} onClick={saveSalonUpiId} title="Save UPI ID to profile">
                    <Save size={14} />
                  </button>
                </div>
              </div>
            </div>

            {upiNotice && <div style={{ fontSize: 12.5, color: 'var(--sage)' }}>{upiNotice}</div>}

            <UpiQrBox
              upiId={upiInput}
              salonName={salon?.name}
              amount={qrAmount}
              note={qrTarget.invoice_number}
              size={220}
            />

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10, flexWrap: 'wrap', paddingTop: 4 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setQrTarget(null)}>
                Close
              </button>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                {buildInvoiceWhatsAppUrl(qrTarget, { ...salon, upi_id: upiInput || salon?.upi_id }, qrAmount) && (
                  <a
                    href={buildInvoiceWhatsAppUrl(qrTarget, { ...salon, upi_id: upiInput || salon?.upi_id }, qrAmount)}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="btn btn-whatsapp"
                  >
                    <MessageCircle size={16} /> Share on WhatsApp
                  </a>
                )}
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={upiBusy || Number(qrAmount || 0) <= 0}
                  onClick={confirmUpiPayment}
                >
                  <CheckCircle2 size={16} />
                  {upiBusy ? 'Confirming...' : `Confirm UPI Received (${formatINR(qrAmount)})`}
                </button>
              </div>
            </div>
          </div>
        </Modal>
      )}

      <InvoicePrintModal invoice={printInvoice} salon={salon} onClose={() => setPrintInvoice(null)} />
    </div>
  )
}
