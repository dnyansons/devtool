import React, { useEffect, useMemo, useState } from 'react'
import {
  Plus,
  Trash2,
  Search,
  UserPlus,
  UserCheck,
  CheckCircle2,
  Download,
  Printer,
  Link2,
  Check,
  MessageCircle,
  ChevronDown,
  ChevronUp,
} from 'lucide-react'
import {
  apiRequest,
  buildWhatsAppReceiptUrl,
  downloadBillPDF,
  formatAadhaar,
  formatINR,
  todayISO,
} from '../api/client'
import { useAuth } from '../context/AuthContext'
import ReceiptModal from '../components/ReceiptModal'

const emptyNewClient = () => ({
  name: '',
  mobile: '',
  alt_mobile: '',
  email: '',
  aadhar_number: '',
  pan_number: '',
  dob: '',
  gender: '',
  guardian_name: '',
  occupation: '',
  address: '',
  city: '',
  state: '',
  pincode: '',
  reference_by: 'Walk-in',
  notes: '',
})

const emptyLine = () => ({
  service_id: '',
  service_name: '',
  quantity: 1,
  unit_charges: 0,
  reference_no: '',
  remarks: '',
})

export default function DataEntryPage() {
  const { center } = useAuth()

  const [clients, setClients] = useState([])
  const [services, setServices] = useState([])
  const [entries, setEntries] = useState([])
  const [loadingList, setLoadingList] = useState(true)

  // Step 1: Client
  const [clientMode, setClientMode] = useState('new') // 'new' | 'existing'
  const [clientSearch, setClientSearch] = useState('')
  const [selectedClient, setSelectedClient] = useState(null)
  const [newClient, setNewClient] = useState(emptyNewClient())
  const [showExtraKyc, setShowExtraKyc] = useState(false)

  // Step 2: Services
  const [entryDate, setEntryDate] = useState(todayISO())
  const [lines, setLines] = useState([emptyLine()])

  // Step 3: Payment & Billing
  const [paymentMode, setPaymentMode] = useState('upi') // 'upi' | 'cash' | 'card' | 'bank_transfer' | 'unpaid'
  const [showTaxDisc, setShowTaxDisc] = useState(false)
  const [discountAmount, setDiscountAmount] = useState(0)
  const [taxPct, setTaxPct] = useState(0)
  const [paidOverride, setPaidOverride] = useState('')
  const [billNotes, setBillNotes] = useState('')

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [lastSaved, setLastSaved] = useState(null)
  const [copiedFB, setCopiedFB] = useState(false)

  // Recent list
  const [regQuery, setRegQuery] = useState('')
  const [previewBill, setPreviewBill] = useState(null)

  const loadMasterData = async () => {
    try {
      const [cRes, sRes] = await Promise.all([
        apiRequest('/api/clients'),
        apiRequest('/api/services?active=1'),
      ])
      setClients(cRes.clients || [])
      setServices(sRes.services || [])
    } catch (err) {
      setError(err.message)
    }
  }

  const loadEntries = async () => {
    setLoadingList(true)
    try {
      const qs = new URLSearchParams()
      if (regQuery.trim()) qs.set('q', regQuery.trim())
      const res = await apiRequest(`/api/data-entries?${qs.toString()}`)
      setEntries(res.entries || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoadingList(false)
    }
  }

  useEffect(() => {
    loadMasterData()
  }, [])

  useEffect(() => {
    const t = setTimeout(loadEntries, 150)
    return () => clearTimeout(t)
  }, [regQuery])

  const filteredClients = useMemo(() => {
    const q = clientSearch.trim().toLowerCase()
    const digits = clientSearch.replace(/\D/g, '')
    if (!q) return clients.slice(0, 8)
    return clients
      .filter(
        (c) =>
          c.name.toLowerCase().includes(q) ||
          c.client_code.toLowerCase().includes(q) ||
          (digits && (c.mobile.includes(digits) || (c.aadhar_number || '').includes(digits)))
      )
      .slice(0, 8)
  }, [clients, clientSearch])

  const subtotal = useMemo(() => {
    return lines.reduce((sum, l) => sum + Number(l.quantity || 1) * Number(l.unit_charges || 0), 0)
  }, [lines])

  const netTotal = useMemo(() => {
    const afterDisc = Math.max(0, subtotal - Number(discountAmount || 0))
    const tax = afterDisc * (Number(taxPct || 0) / 100)
    return Math.round((afterDisc + tax) * 100) / 100
  }, [subtotal, discountAmount, taxPct])

  const paidAmount = useMemo(() => {
    if (paymentMode === 'unpaid') return 0
    if (paidOverride !== '') return Math.min(netTotal, Math.max(0, Number(paidOverride || 0)))
    return netTotal
  }, [paymentMode, paidOverride, netTotal])

  const handleServiceSelect = (idx, svcId) => {
    if (svcId === '__custom__') {
      setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, service_id: '__custom__' } : l)))
      return
    }
    const svc = services.find((s) => String(s.id) === String(svcId))
    setLines((prev) =>
      prev.map((l, i) => {
        if (i !== idx) return l
        if (!svc) return { ...l, service_id: '', service_name: '', unit_charges: 0 }
        return {
          ...l,
          service_id: String(svc.id),
          service_name: svc.name,
          unit_charges: Number(svc.charges),
        }
      })
    )
    if (svc && Number(svc.gst_pct) > 0 && Number(taxPct) === 0) {
      setTaxPct(Number(svc.gst_pct))
      setShowTaxDisc(true)
    }
  }

  const updateLine = (idx, patch) => {
    setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, ...patch } : l)))
  }

  const submitEntry = async (e) => {
    e.preventDefault()
    setError('')

    if (clientMode === 'existing' && !selectedClient) {
      setError('Please select a client from the list, or switch to New Client.')
      return
    }

    setSaving(true)
    try {
      const payload = {
        entry_date: entryDate,
        items: lines.map((l) => ({
          service_id: l.service_id && l.service_id !== '__custom__' ? Number(l.service_id) : null,
          service_name: l.service_name,
          quantity: Number(l.quantity || 1),
          unit_charges: Number(l.unit_charges || 0),
          extra_charges: 0,
          reference_no: l.reference_no,
          status: 'completed',
          remarks: l.remarks,
        })),
        create_bill: true,
        discount_amount: Number(discountAmount || 0),
        tax_pct: Number(taxPct || 0),
        paid_amount: paidAmount,
        payment_method: paymentMode === 'unpaid' ? '' : paymentMode,
        bill_notes: billNotes,
      }

      if (clientMode === 'existing') {
        payload.client_id = selectedClient.id
      } else {
        payload.new_client = newClient
      }

      const res = await apiRequest('/api/data-entries/batch', {
        method: 'POST',
        body: payload,
      })

      setLastSaved(res)
      // Reset for next walk-in client
      setClientMode('new')
      setSelectedClient(null)
      setClientSearch('')
      setNewClient(emptyNewClient())
      setShowExtraKyc(false)
      setLines([emptyLine()])
      setDiscountAmount(0)
      setTaxPct(0)
      setPaidOverride('')
      setBillNotes('')
      setShowTaxDisc(false)
      setPaymentMode('upi')

      loadMasterData()
      loadEntries()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const openBillModal = async (billId) => {
    try {
      const b = await apiRequest(`/api/bills/${billId}`)
      setPreviewBill(b)
    } catch (err) {
      setError(err.message)
    }
  }

  const copyLastFeedback = () => {
    if (!lastSaved?.bill?.feedback_token) return
    const url = `${window.location.origin}/feedback/${lastSaved.bill.feedback_token}`
    if (navigator.clipboard) navigator.clipboard.writeText(url).catch(() => {})
    setCopiedFB(true)
    setTimeout(() => setCopiedFB(false), 1800)
  }

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Quick Data Entry</h1>
          <p className="page-sub">Enter client details, pick a service, and save to download the receipt.</p>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <label className="label" style={{ margin: 0 }}>Date</label>
          <input
            type="date"
            className="input input-sm"
            style={{ width: 138 }}
            value={entryDate}
            onChange={(e) => setEntryDate(e.target.value)}
          />
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      {/* SAVED SUCCESS BANNER */}
      {lastSaved && (
        <div className="alert-success" style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <CheckCircle2 size={20} />
              <div>
                <strong>Saved!</strong> {lastSaved.client?.name}
                {lastSaved.bill && (
                  <span> • Bill <span className="mono">{lastSaved.bill.bill_number}</span> ({formatINR(lastSaved.bill.total_amount)})</span>
                )}
              </div>
            </div>
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => setLastSaved(null)}>✕</button>
          </div>
          {lastSaved.bill && (
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => downloadBillPDF(lastSaved.bill.id, lastSaved.bill.bill_number)}
              >
                <Download size={14} /> Download PDF Receipt
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPreviewBill(lastSaved.bill)}>
                <Printer size={14} /> Print
              </button>
              <button type="button" className="btn btn-secondary btn-sm" onClick={copyLastFeedback}>
                {copiedFB ? <Check size={14} /> : <Link2 size={14} />}
                {copiedFB ? 'Copied!' : 'Feedback Link'}
              </button>
              {buildWhatsAppReceiptUrl(
                lastSaved.bill,
                center,
                `${window.location.origin}/feedback/${lastSaved.bill.feedback_token}`
              ) && (
                <a
                  href={buildWhatsAppReceiptUrl(
                    lastSaved.bill,
                    center,
                    `${window.location.origin}/feedback/${lastSaved.bill.feedback_token}`
                  )}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp btn-sm"
                >
                  <MessageCircle size={14} /> WhatsApp
                </a>
              )}
            </div>
          )}
        </div>
      )}

      {/* SIMPLE 3-STEP DATA ENTRY FORM */}
      <form onSubmit={submitEntry} style={{ display: 'flex', flexDirection: 'column', gap: 14, marginBottom: 22 }}>
        {/* STEP 1: CLIENT */}
        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">
              <span className="badge badge-blue">Step 1</span>
              <span>Client Details</span>
            </div>
            <div className="tabs" style={{ width: 'auto' }}>
              <button
                type="button"
                className={`tab-btn ${clientMode === 'new' ? 'active' : ''}`}
                onClick={() => {
                  setClientMode('new')
                  setSelectedClient(null)
                }}
              >
                <UserPlus size={13} style={{ marginRight: 4, verticalAlign: '-2px' }} /> New Client
              </button>
              <button
                type="button"
                className={`tab-btn ${clientMode === 'existing' ? 'active' : ''}`}
                onClick={() => setClientMode('existing')}
              >
                <UserCheck size={13} style={{ marginRight: 4, verticalAlign: '-2px' }} /> Existing
              </button>
            </div>
          </div>

          <div className="sheet-body">
            {clientMode === 'existing' ? (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {selectedClient ? (
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12, flexWrap: 'wrap', padding: '10px 12px', background: 'var(--sage-soft)', border: '1px solid #bbf7d0', borderRadius: 9 }}>
                    <div>
                      <div style={{ fontWeight: 700, fontSize: 15 }}>{selectedClient.name}</div>
                      <div className="mono" style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                        {selectedClient.mobile} {selectedClient.aadhar_number ? `• Aadhaar ${formatAadhaar(selectedClient.aadhar_number, true)}` : ''}
                      </div>
                      {selectedClient.address && (
                        <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 2 }}>{selectedClient.address}</div>
                      )}
                    </div>
                    <button type="button" className="btn btn-secondary btn-sm" onClick={() => setSelectedClient(null)}>
                      Change
                    </button>
                  </div>
                ) : (
                  <>
                    <div className="search-box">
                      <Search size={14} style={{ position: 'absolute', left: 10, top: 12, color: 'var(--ink-muted)' }} />
                      <input
                        className="input"
                        style={{ paddingLeft: 32 }}
                        placeholder="Type client name, mobile, or Aadhaar..."
                        value={clientSearch}
                        onChange={(e) => setClientSearch(e.target.value)}
                      />
                    </div>
                    <div style={{ display: 'grid', gap: 6, maxHeight: 210, overflowY: 'auto' }}>
                      {filteredClients.length === 0 ? (
                        <div style={{ fontSize: 13, color: 'var(--ink-muted)', padding: 6 }}>
                          No client found. Switch to <strong>New Client</strong> to add one.
                        </div>
                      ) : (
                        filteredClients.map((c) => (
                          <button
                            key={c.id}
                            type="button"
                            className="lookup-item"
                            style={{ border: '1px solid var(--border)', borderRadius: 8 }}
                            onClick={() => setSelectedClient(c)}
                          >
                            <div>
                              <div style={{ fontWeight: 600 }}>{c.name}</div>
                              <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                                {c.mobile} {c.aadhar_number ? `• ${formatAadhaar(c.aadhar_number, true)}` : ''}
                              </div>
                            </div>
                            <span className="badge badge-blue">Select</span>
                          </button>
                        ))
                      )}
                    </div>
                  </>
                )}
              </div>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                <div className="entry-grid">
                  <div className="field mobile-span-2 col-span-2">
                    <label className="label">Client Name <span className="req">*</span></label>
                    <input
                      className="input"
                      required
                      autoComplete="name"
                      placeholder="Enter full name"
                      value={newClient.name}
                      onChange={(e) => setNewClient({ ...newClient, name: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">Mobile Number <span className="req">*</span></label>
                    <input
                      type="tel"
                      inputMode="numeric"
                      className="input mono"
                      required
                      placeholder="10-digit mobile"
                      value={newClient.mobile}
                      onChange={(e) => setNewClient({ ...newClient, mobile: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">Aadhaar Number</label>
                    <input
                      inputMode="numeric"
                      className="input mono"
                      maxLength={14}
                      placeholder="12-digit Aadhaar"
                      value={newClient.aadhar_number}
                      onChange={(e) => setNewClient({ ...newClient, aadhar_number: e.target.value })}
                    />
                  </div>
                  <div className="field mobile-span-2 col-span-2">
                    <label className="label">Email</label>
                    <input
                      type="email"
                      inputMode="email"
                      className="input"
                      placeholder="client@example.com"
                      value={newClient.email}
                      onChange={(e) => setNewClient({ ...newClient, email: e.target.value })}
                    />
                  </div>
                  <div className="field mobile-span-2 col-span-2">
                    <label className="label">Address</label>
                    <input
                      className="input"
                      placeholder="House / Street / Locality"
                      value={newClient.address}
                      onChange={(e) => setNewClient({ ...newClient, address: e.target.value })}
                    />
                  </div>
                </div>

                <div>
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    style={{ paddingLeft: 4 }}
                    onClick={() => setShowExtraKyc((v) => !v)}
                  >
                    {showExtraKyc ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                    {showExtraKyc ? 'Hide Extra Details' : 'Add PAN, City, Pincode & Other Details (Optional)'}
                  </button>
                </div>

                {showExtraKyc && (
                  <div className="entry-grid" style={{ paddingTop: 4 }}>
                    <div className="field">
                      <label className="label">PAN Number</label>
                      <input
                        className="input input-sm mono"
                        maxLength={10}
                        placeholder="ABCDE1234F"
                        value={newClient.pan_number}
                        onChange={(e) => setNewClient({ ...newClient, pan_number: e.target.value.toUpperCase() })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">City</label>
                      <input
                        className="input input-sm"
                        placeholder="City"
                        value={newClient.city}
                        onChange={(e) => setNewClient({ ...newClient, city: e.target.value })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Pincode</label>
                      <input
                        inputMode="numeric"
                        className="input input-sm mono"
                        maxLength={6}
                        placeholder="411001"
                        value={newClient.pincode}
                        onChange={(e) => setNewClient({ ...newClient, pincode: e.target.value })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Alt Mobile</label>
                      <input
                        type="tel"
                        inputMode="numeric"
                        className="input input-sm mono"
                        placeholder="Optional"
                        value={newClient.alt_mobile}
                        onChange={(e) => setNewClient({ ...newClient, alt_mobile: e.target.value })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Date of Birth</label>
                      <input
                        type="date"
                        className="input input-sm"
                        value={newClient.dob}
                        onChange={(e) => setNewClient({ ...newClient, dob: e.target.value })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Gender</label>
                      <select
                        className="select select-sm"
                        value={newClient.gender}
                        onChange={(e) => setNewClient({ ...newClient, gender: e.target.value })}
                      >
                        <option value="">Select</option>
                        <option value="Female">Female</option>
                        <option value="Male">Male</option>
                        <option value="Other">Other</option>
                      </select>
                    </div>
                    <div className="field">
                      <label className="label">Guardian / C/o</label>
                      <input
                        className="input input-sm"
                        placeholder="Father / Spouse name"
                        value={newClient.guardian_name}
                        onChange={(e) => setNewClient({ ...newClient, guardian_name: e.target.value })}
                      />
                    </div>
                    <div className="field">
                      <label className="label">Notes</label>
                      <input
                        className="input input-sm"
                        placeholder="Optional notes"
                        value={newClient.notes}
                        onChange={(e) => setNewClient({ ...newClient, notes: e.target.value })}
                      />
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

        {/* STEP 2: SERVICE & CHARGES */}
        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">
              <span className="badge badge-blue">Step 2</span>
              <span>Select Service &amp; Charges</span>
            </div>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => setLines((prev) => [...prev, emptyLine()])}
            >
              <Plus size={14} /> Add Service
            </button>
          </div>

          <div className="sheet-body" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {lines.map((line, idx) => {
              const lineTotal = Number(line.quantity || 1) * Number(line.unit_charges || 0)
              return (
                <div
                  key={idx}
                  style={{
                    border: '1px solid var(--border)',
                    borderRadius: 10,
                    padding: 12,
                    background: 'var(--surface-warm)',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 10,
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                    <span style={{ fontWeight: 700, fontSize: 13, color: 'var(--ink-muted)' }}>
                      {lines.length > 1 ? `Service #${idx + 1}` : 'Service Item'}
                    </span>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span className="tabular" style={{ fontWeight: 700, fontSize: 15, color: 'var(--accent)' }}>
                        {formatINR(lineTotal)}
                      </span>
                      {lines.length > 1 && (
                        <button
                          type="button"
                          className="btn btn-ghost btn-sm"
                          style={{ padding: '4px 6px', minHeight: 28 }}
                          onClick={() => setLines((prev) => prev.filter((_, i) => i !== idx))}
                          aria-label="Remove service"
                        >
                          <Trash2 size={14} color="var(--danger)" />
                        </button>
                      )}
                    </div>
                  </div>

                  <div className="entry-grid">
                    <div className="field mobile-span-2 col-span-2">
                      <label className="label">Service <span className="req">*</span></label>
                      <select
                        className="select"
                        required={line.service_id !== '__custom__'}
                        value={line.service_id}
                        onChange={(e) => handleServiceSelect(idx, e.target.value)}
                      >
                        <option value="">-- Choose Service --</option>
                        {services.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.name} — {formatINR(s.charges)}
                          </option>
                        ))}
                        <option value="__custom__">Other (Type Custom Service)</option>
                      </select>
                      {line.service_id === '__custom__' && (
                        <input
                          className="input"
                          style={{ marginTop: 6 }}
                          required
                          placeholder="Enter service name..."
                          value={line.service_name}
                          onChange={(e) => updateLine(idx, { service_name: e.target.value })}
                        />
                      )}
                    </div>

                    <div className="field">
                      <label className="label">Charges (₹) <span className="req">*</span></label>
                      <input
                        type="number"
                        inputMode="decimal"
                        min={0}
                        step="0.01"
                        required
                        className="input tabular"
                        value={line.unit_charges}
                        onChange={(e) => updateLine(idx, { unit_charges: e.target.value })}
                      />
                    </div>

                    <div className="field">
                      <label className="label">Qty</label>
                      <input
                        type="number"
                        inputMode="numeric"
                        min={1}
                        className="input tabular"
                        value={line.quantity}
                        onChange={(e) => updateLine(idx, { quantity: e.target.value })}
                      />
                    </div>

                    <div className="field mobile-span-2 col-span-2">
                      <label className="label">Ref / Acknowledgement No. (Optional)</label>
                      <input
                        className="input input-sm mono"
                        placeholder="e.g. ACK-1024"
                        value={line.reference_no}
                        onChange={(e) => updateLine(idx, { reference_no: e.target.value })}
                      />
                    </div>

                    <div className="field mobile-span-2 col-span-2">
                      <label className="label">Remarks (Optional)</label>
                      <input
                        className="input input-sm"
                        placeholder="Any notes for receipt"
                        value={line.remarks}
                        onChange={(e) => updateLine(idx, { remarks: e.target.value })}
                      />
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
        </div>

        {/* STEP 3: PAYMENT & SAVE */}
        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">
              <span className="badge badge-blue">Step 3</span>
              <span>Payment &amp; Receipt</span>
            </div>
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              onClick={() => setShowTaxDisc((v) => !v)}
            >
              {showTaxDisc ? 'Hide Discount / GST' : '+ Discount / GST'}
            </button>
          </div>

          <div className="sheet-body" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div>
              <label className="label" style={{ display: 'block', marginBottom: 6 }}>How did the client pay?</label>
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
                    onClick={() => {
                      setPaymentMode(opt.id)
                      setPaidOverride('')
                    }}
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>

            {showTaxDisc && (
              <div className="entry-grid">
                <div className="field">
                  <label className="label">Discount (₹)</label>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    step="0.01"
                    className="input input-sm tabular"
                    value={discountAmount}
                    onChange={(e) => setDiscountAmount(e.target.value)}
                  />
                </div>
                <div className="field">
                  <label className="label">GST (%)</label>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    max={28}
                    step="0.5"
                    className="input input-sm tabular"
                    value={taxPct}
                    onChange={(e) => setTaxPct(e.target.value)}
                  />
                </div>
                {paymentMode !== 'unpaid' && (
                  <div className="field">
                    <label className="label">Paid Now (₹)</label>
                    <input
                      type="number"
                      inputMode="decimal"
                      min={0}
                      step="0.01"
                      placeholder={String(netTotal)}
                      className="input input-sm tabular"
                      value={paidOverride}
                      onChange={(e) => setPaidOverride(e.target.value)}
                    />
                  </div>
                )}
                <div className="field">
                  <label className="label">Receipt Note</label>
                  <input
                    className="input input-sm"
                    placeholder="Optional note"
                    value={billNotes}
                    onChange={(e) => setBillNotes(e.target.value)}
                  />
                </div>
              </div>
            )}

            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 12,
                flexWrap: 'wrap',
                paddingTop: 10,
                borderTop: '1px solid var(--border)',
              }}
            >
              <div>
                <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                  {paymentMode === 'unpaid' ? 'Balance Due' : `Paid via ${paymentMode.toUpperCase().replace('_', ' ')}`}
                </div>
                <div className="tabular" style={{ fontSize: 22, fontWeight: 700 }}>
                  Total: {formatINR(netTotal)}
                </div>
              </div>
              <button type="submit" className="btn btn-primary" style={{ minWidth: 210 }} disabled={saving}>
                <CheckCircle2 size={16} />
                {saving ? 'Saving...' : 'Save & Create Receipt'}
              </button>
            </div>
          </div>
        </div>
      </form>

      {/* SIMPLE RECENT ENTRIES LIST */}
      <div className="sheet-card">
        <div className="sheet-head">
          <div className="sheet-head-title">
            <span>Recent Entries</span>
            <span className="badge badge-slate">{entries.length}</span>
          </div>
          <div className="search-box" style={{ flex: '1 1 200px', maxWidth: 300 }}>
            <Search size={14} style={{ position: 'absolute', left: 9, top: 11, color: 'var(--ink-muted)' }} />
            <input
              className="input input-sm search-input"
              placeholder="Search name, mobile, bill #..."
              value={regQuery}
              onChange={(e) => setRegQuery(e.target.value)}
            />
          </div>
        </div>

        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Client</th>
                <th>Service</th>
                <th>Date / Bill #</th>
                <th style={{ textAlign: 'right' }}>Amount</th>
                <th style={{ textAlign: 'right' }}>Receipt</th>
              </tr>
            </thead>
            <tbody>
              {loadingList ? (
                <tr><td colSpan={5} style={{ textAlign: 'center', padding: 20, color: 'var(--ink-muted)' }}>Loading...</td></tr>
              ) : entries.length === 0 ? (
                <tr><td colSpan={5} style={{ textAlign: 'center', padding: 20, color: 'var(--ink-muted)' }}>No entries yet.</td></tr>
              ) : (
                entries.slice(0, 20).map((ent) => (
                  <tr key={ent.id}>
                    <td>
                      <div style={{ fontWeight: 600 }}>{ent.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.client_mobile}</div>
                    </td>
                    <td>
                      <div>{ent.service_name} {ent.quantity > 1 ? `×${ent.quantity}` : ''}</div>
                      {ent.reference_no && <div className="mono" style={{ fontSize: 11, color: 'var(--ink-muted)' }}>Ref: {ent.reference_no}</div>}
                    </td>
                    <td>
                      <div style={{ fontSize: 12 }}>{ent.entry_date}</div>
                      {ent.bill_number && (
                        <span className={`badge ${ent.payment_status === 'paid' ? 'badge-sage' : ent.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                          {ent.bill_number} • {ent.payment_status}
                        </span>
                      )}
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(ent.total_charges)}</td>
                    <td style={{ textAlign: 'right' }}>
                      {ent.bill_id && (
                        <div style={{ display: 'inline-flex', gap: 6 }}>
                          <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}>
                            <Download size={13} /> PDF
                          </button>
                          <button type="button" className="btn btn-secondary btn-sm" onClick={() => openBillModal(ent.bill_id)}>
                            <Printer size={13} />
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <div className="mobile-only">
          <div className="mobile-cards-list">
            {loadingList ? (
              <div style={{ textAlign: 'center', padding: 16, color: 'var(--ink-muted)' }}>Loading...</div>
            ) : entries.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 16, color: 'var(--ink-muted)' }}>No entries yet.</div>
            ) : (
              entries.slice(0, 20).map((ent) => (
                <div key={ent.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700 }}>{ent.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.client_mobile} • {ent.entry_date}</div>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                      <div className="tabular" style={{ fontWeight: 700 }}>{formatINR(ent.total_charges)}</div>
                      {ent.bill_number && (
                        <span className={`badge ${ent.payment_status === 'paid' ? 'badge-sage' : ent.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                          {ent.payment_status}
                        </span>
                      )}
                    </div>
                  </div>
                  <div style={{ fontSize: 13 }}>{ent.service_name} {ent.quantity > 1 ? `×${ent.quantity}` : ''}</div>
                  {ent.bill_id && (
                    <div className="mobile-record-actions">
                      <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}>
                        <Download size={13} /> Download PDF
                      </button>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => openBillModal(ent.bill_id)}>
                        <Printer size={13} /> Print / Edit
                      </button>
                    </div>
                  )}
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      <ReceiptModal
        bill={previewBill}
        center={center}
        clients={clients}
        onClose={() => setPreviewBill(null)}
        onUpdated={(updated) => {
          setPreviewBill(updated)
          setLastSaved((prev) => (prev && prev.bill?.id === updated.id ? { ...prev, bill: updated } : prev))
          loadEntries()
        }}
      />
    </div>
  )
}
