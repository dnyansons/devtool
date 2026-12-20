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
  Save,
  Receipt,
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

const emptyLine = (defaultService = null) => ({
  service_id: defaultService ? String(defaultService.id) : '',
  service_name: defaultService ? defaultService.name : '',
  quantity: 1,
  unit_charges: defaultService ? Number(defaultService.charges) : 0,
  extra_charges: 0,
  reference_no: '',
  status: 'completed',
  remarks: '',
})

const STATUS_BADGE = {
  pending: 'badge-amber',
  in_progress: 'badge-blue',
  completed: 'badge-sage',
  delivered: 'badge-sage',
  cancelled: 'badge-danger',
}

export default function DataEntryPage({ onNavigate }) {
  const { center } = useAuth()

  const [clients, setClients] = useState([])
  const [services, setServices] = useState([])
  const [entries, setEntries] = useState([])
  const [loadingList, setLoadingList] = useState(true)

  // Client entry state
  const [clientMode, setClientMode] = useState('new') // 'new' | 'existing'
  const [clientLookup, setClientLookup] = useState('')
  const [lookupOpen, setLookupOpen] = useState(false)
  const [selectedClient, setSelectedClient] = useState(null)
  const [newClient, setNewClient] = useState(emptyNewClient())
  const [showMoreClientFields, setShowMoreClientFields] = useState(false)

  // Service entry lines
  const [entryDate, setEntryDate] = useState(todayISO())
  const [lines, setLines] = useState([emptyLine()])

  // Billing strip
  const [createBill, setCreateBill] = useState(true)
  const [discountAmount, setDiscountAmount] = useState(0)
  const [taxPct, setTaxPct] = useState(0)
  const [paymentMethod, setPaymentMethod] = useState('upi')
  const [paidAmount, setPaidAmount] = useState('')
  const [billNotes, setBillNotes] = useState('')

  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [lastSaved, setLastSaved] = useState(null)
  const [copiedFB, setCopiedFB] = useState(false)

  // Register filters
  const [regQuery, setRegQuery] = useState('')
  const [regStatus, setRegStatus] = useState('')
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
      if (regStatus) qs.set('status', regStatus)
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
  }, [regQuery, regStatus])

  const filteredLookupClients = useMemo(() => {
    const q = clientLookup.trim().toLowerCase()
    const digits = clientLookup.replace(/\D/g, '')
    if (!q) return clients.slice(0, 8)
    return clients
      .filter((c) => {
        return (
          c.name.toLowerCase().includes(q) ||
          c.client_code.toLowerCase().includes(q) ||
          (digits && (c.mobile.includes(digits) || (c.aadhar_number || '').includes(digits)))
        )
      })
      .slice(0, 10)
  }, [clients, clientLookup])

  const subtotal = useMemo(() => {
    return lines.reduce((sum, l) => {
      return sum + Number(l.quantity || 1) * Number(l.unit_charges || 0) + Number(l.extra_charges || 0)
    }, 0)
  }, [lines])

  const netTotal = useMemo(() => {
    const afterDisc = Math.max(0, subtotal - Number(discountAmount || 0))
    const tax = afterDisc * (Number(taxPct || 0) / 100)
    return Math.round((afterDisc + tax) * 100) / 100
  }, [subtotal, discountAmount, taxPct])

  const effectivePaid = useMemo(() => {
    if (paidAmount === '') return netTotal
    return Math.min(netTotal, Math.max(0, Number(paidAmount || 0)))
  }, [paidAmount, netTotal])

  const handleSelectClient = (client) => {
    setSelectedClient(client)
    setClientMode('existing')
    setClientLookup('')
    setLookupOpen(false)
  }

  const switchToNewClient = () => {
    setClientMode('new')
    setSelectedClient(null)
    setLookupOpen(false)
  }

  const handleLineServiceChange = (idx, svcId) => {
    if (svcId === '__custom__') {
      setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, service_id: '__custom__' } : l)))
      return
    }
    const svc = services.find((s) => String(s.id) === String(svcId))
    setLines((prev) =>
      prev.map((l, i) => {
        if (i !== idx) return l
        if (!svc) {
          return { ...l, service_id: '', service_name: '', unit_charges: 0 }
        }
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
    }
  }

  const updateLine = (idx, patch) => {
    setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, ...patch } : l)))
  }

  const addLine = () => setLines((prev) => [...prev, emptyLine()])
  const removeLine = (idx) => {
    setLines((prev) => (prev.length === 1 ? [emptyLine()] : prev.filter((_, i) => i !== idx)))
  }

  const submitEntry = async (e) => {
    if (e) e.preventDefault()
    setError('')
    setSaving(true)
    try {
      const payload = {
        entry_date: entryDate,
        items: lines.map((l) => ({
          service_id: l.service_id && l.service_id !== '__custom__' ? Number(l.service_id) : null,
          service_name: l.service_name,
          quantity: Number(l.quantity || 1),
          unit_charges: Number(l.unit_charges || 0),
          extra_charges: Number(l.extra_charges || 0),
          reference_no: l.reference_no,
          status: l.status,
          remarks: l.remarks,
        })),
        create_bill: createBill,
        discount_amount: Number(discountAmount || 0),
        tax_pct: Number(taxPct || 0),
        paid_amount: effectivePaid,
        payment_method: effectivePaid > 0 ? paymentMethod : '',
        bill_notes: billNotes,
      }

      if (clientMode === 'existing' && selectedClient) {
        payload.client_id = selectedClient.id
      } else {
        payload.new_client = newClient
      }

      const res = await apiRequest('/api/data-entries/batch', {
        method: 'POST',
        body: payload,
      })

      setLastSaved(res)
      // Reset workbench ready for the next walk-in client
      setClientMode('new')
      setSelectedClient(null)
      setNewClient(emptyNewClient())
      setShowMoreClientFields(false)
      setLines([emptyLine()])
      setDiscountAmount(0)
      setTaxPct(0)
      setPaidAmount('')
      setBillNotes('')
      loadMasterData()
      loadEntries()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const handleKeyDown = (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
      e.preventDefault()
      if (!saving) submitEntry()
    }
  }

  const handleStatusChange = async (entryId, status) => {
    try {
      await apiRequest(`/api/data-entries/${entryId}/status`, {
        method: 'PATCH',
        body: { status },
      })
      setEntries((prev) => prev.map((it) => (it.id === entryId ? { ...it, status } : it)))
    } catch (err) {
      setError(err.message)
    }
  }

  const handleDeleteEntry = async (entryId) => {
    try {
      await apiRequest(`/api/data-entries/${entryId}`, { method: 'DELETE' })
      setEntries((prev) => prev.filter((it) => it.id !== entryId))
    } catch (err) {
      setError(err.message)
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

  const createBillFromEntry = async (entry) => {
    try {
      const res = await apiRequest('/api/bills', {
        method: 'POST',
        body: {
          client_id: entry.client_id,
          bill_date: todayISO(),
          paid_amount: entry.total_charges,
          payment_method: 'upi',
          items: [
            {
              entry_id: entry.id,
              service_id: entry.service_id,
              description: entry.service_name,
              reference_no: entry.reference_no,
              qty: entry.quantity,
              unit_price: entry.unit_charges,
              extra_charge: entry.extra_charges,
            },
          ],
        },
      })
      setPreviewBill(res.bill)
      loadEntries()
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
    <div onKeyDown={handleKeyDown}>
      <div className="page-header">
        <div>
          <h1 className="page-title">Desk Data Entry &amp; Quick Billing</h1>
          <p className="page-sub">
            Rapid entry sheet: lookup or create client KYC, assign services &amp; charges, generate bill, download PDF receipt &amp; request feedback.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => onNavigate('clients')}>
            Client Directory ({clients.length})
          </button>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => onNavigate('services')}>
            Services ({services.length})
          </button>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      {lastSaved && (
        <div className="alert-success" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 12 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <CheckCircle2 size={20} />
            <div>
              <strong>Saved!</strong> {lastSaved.client?.name} ({lastSaved.entries?.length || 1} service entry)
              {lastSaved.bill && (
                <span>
                  {' '}• Bill <span className="mono">{lastSaved.bill.bill_number}</span> ({formatINR(lastSaved.bill.total_amount)} • {lastSaved.bill.payment_status})
                </span>
              )}
            </div>
          </div>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            {lastSaved.bill && (
              <>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={() => downloadBillPDF(lastSaved.bill.id, lastSaved.bill.bill_number)}
                >
                  <Download size={14} /> Download PDF Receipt
                </button>
                <button type="button" className="btn btn-secondary btn-sm" onClick={() => setPreviewBill(lastSaved.bill)}>
                  <Printer size={14} /> Print / Preview
                </button>
                <button type="button" className="btn btn-secondary btn-sm" onClick={copyLastFeedback}>
                  {copiedFB ? <Check size={14} /> : <Link2 size={14} />}
                  {copiedFB ? 'Link Copied' : 'Copy Feedback Link'}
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
              </>
            )}
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => setLastSaved(null)}>
              Dismiss
            </button>
          </div>
        </div>
      )}

      {/* DATA ENTRY SHEET */}
      <form onSubmit={submitEntry} className="sheet-card" style={{ marginBottom: 22 }}>
        <div className="sheet-head">
          <div className="sheet-head-title">
            <span>1. Client Details</span>
            {clientMode === 'existing' && selectedClient ? (
              <span className="badge badge-sage">Selected: {selectedClient.client_code}</span>
            ) : (
              <span className="badge badge-blue">New Client Entry</span>
            )}
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap', flex: '1 1 280px', justifyContent: 'flex-end', width: '100%' }}>
            <div className="lookup-wrap" style={{ minWidth: 0, flex: '1 1 220px', maxWidth: 400, width: '100%' }}>
              <div className="search-box">
                <Search size={14} style={{ position: 'absolute', left: 10, top: 11, color: 'var(--ink-muted)' }} />
                <input
                  type="text"
                  className="input input-sm"
                  style={{ paddingLeft: 30 }}
                  placeholder="Lookup client (Name / Mobile / Aadhaar)..."
                  value={clientLookup}
                  onFocus={() => setLookupOpen(true)}
                  onChange={(e) => {
                    setClientLookup(e.target.value)
                    setLookupOpen(true)
                  }}
                />
              </div>
              {lookupOpen && (
                <div className="lookup-menu" onMouseLeave={() => setLookupOpen(false)}>
                  {filteredLookupClients.length === 0 ? (
                    <div style={{ padding: 10, fontSize: 12.5, color: 'var(--ink-muted)' }}>No matching clients found. Fill fields below to create new.</div>
                  ) : (
                    filteredLookupClients.map((c) => (
                      <button key={c.id} type="button" className="lookup-item" onClick={() => handleSelectClient(c)}>
                        <div>
                          <div style={{ fontWeight: 600 }}>{c.name}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                            {c.mobile} {c.aadhar_number ? `• Aadhaar ${formatAadhaar(c.aadhar_number, true)}` : ''}
                          </div>
                        </div>
                        <span className="badge badge-slate">{c.client_code}</span>
                      </button>
                    ))
                  )}
                </div>
              )}
            </div>

            {clientMode === 'existing' ? (
              <button type="button" className="btn btn-secondary btn-sm" onClick={switchToNewClient}>
                <UserPlus size={14} /> Switch to New Client
              </button>
            ) : (
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => setShowMoreClientFields((v) => !v)}
              >
                {showMoreClientFields ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                {showMoreClientFields ? 'Fewer Fields' : 'More KYC Fields'}
              </button>
            )}
          </div>
        </div>

        <div className="sheet-body">
          {clientMode === 'existing' && selectedClient ? (
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 16, flexWrap: 'wrap', padding: '10px 14px', background: 'var(--surface-warm)', border: '1px solid var(--border)', borderRadius: 10 }}>
              <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap', alignItems: 'center' }}>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Client Name</div>
                  <div style={{ fontWeight: 700, fontSize: 15, display: 'flex', alignItems: 'center', gap: 6 }}>
                    <UserCheck size={15} color="var(--sage)" /> {selectedClient.name}
                  </div>
                </div>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Mobile</div>
                  <div className="mono">{selectedClient.mobile}</div>
                </div>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Aadhaar</div>
                  <div className="mono">{formatAadhaar(selectedClient.aadhar_number, false)}</div>
                </div>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Email</div>
                  <div>{selectedClient.email || '—'}</div>
                </div>
                <div>
                  <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--ink-muted)', fontWeight: 700 }}>Address</div>
                  <div>{[selectedClient.address, selectedClient.city, selectedClient.pincode].filter(Boolean).join(', ') || '—'}</div>
                </div>
              </div>
              <button type="button" className="btn btn-secondary btn-sm" onClick={switchToNewClient}>
                Clear / Enter New
              </button>
            </div>
          ) : (
            <div className="entry-grid">
              <div className="field mobile-span-2">
                <label className="label">Full Name <span className="req">*</span></label>
                <input
                  className="input input-sm"
                  required
                  autoComplete="name"
                  placeholder="Client full name"
                  value={newClient.name}
                  onChange={(e) => setNewClient({ ...newClient, name: e.target.value })}
                />
              </div>
              <div className="field">
                <label className="label">Mobile <span className="req">*</span></label>
                <input
                  type="tel"
                  inputMode="numeric"
                  className="input input-sm mono"
                  required
                  placeholder="10-digit mobile"
                  value={newClient.mobile}
                  onChange={(e) => setNewClient({ ...newClient, mobile: e.target.value })}
                />
              </div>
              <div className="field">
                <label className="label">Aadhaar (12 digits)</label>
                <input
                  inputMode="numeric"
                  className="input input-sm mono"
                  maxLength={14}
                  placeholder="XXXX XXXX XXXX"
                  value={newClient.aadhar_number}
                  onChange={(e) => setNewClient({ ...newClient, aadhar_number: e.target.value })}
                />
              </div>
              <div className="field mobile-span-2">
                <label className="label">Email Address</label>
                <input
                  type="email"
                  inputMode="email"
                  className="input input-sm"
                  placeholder="client@example.com"
                  value={newClient.email}
                  onChange={(e) => setNewClient({ ...newClient, email: e.target.value })}
                />
              </div>

              <div className="field col-span-2 mobile-span-2">
                <label className="label">Full Address</label>
                <input
                  className="input input-sm"
                  placeholder="House/Flat no., Street, Locality"
                  value={newClient.address}
                  onChange={(e) => setNewClient({ ...newClient, address: e.target.value })}
                />
              </div>
              <div className="field">
                <label className="label">City / Taluka</label>
                <input
                  className="input input-sm"
                  placeholder="e.g. Pune"
                  value={newClient.city}
                  onChange={(e) => setNewClient({ ...newClient, city: e.target.value })}
                />
              </div>
              <div className="field">
                <label className="label">Pincode / PAN</label>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                  <input
                    inputMode="numeric"
                    className="input input-sm mono"
                    maxLength={6}
                    placeholder="PIN"
                    value={newClient.pincode}
                    onChange={(e) => setNewClient({ ...newClient, pincode: e.target.value })}
                  />
                  <input
                    className="input input-sm mono"
                    maxLength={10}
                    placeholder="PAN"
                    value={newClient.pan_number}
                    onChange={(e) => setNewClient({ ...newClient, pan_number: e.target.value.toUpperCase() })}
                  />
                </div>
              </div>

              {showMoreClientFields && (
                <>
                  <div className="field">
                    <label className="label">Alternate / WhatsApp Mobile</label>
                    <input
                      type="tel"
                      inputMode="numeric"
                      className="input input-sm mono"
                      placeholder="Optional alt mobile"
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
                    <label className="label">Guardian / Father / Spouse Name</label>
                    <input
                      className="input input-sm"
                      placeholder="C/o name"
                      value={newClient.guardian_name}
                      onChange={(e) => setNewClient({ ...newClient, guardian_name: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">Occupation</label>
                    <input
                      className="input input-sm"
                      placeholder="e.g. Student, Business"
                      value={newClient.occupation}
                      onChange={(e) => setNewClient({ ...newClient, occupation: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">State</label>
                    <input
                      className="input input-sm"
                      placeholder="e.g. Maharashtra"
                      value={newClient.state}
                      onChange={(e) => setNewClient({ ...newClient, state: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">Reference / Source</label>
                    <input
                      className="input input-sm"
                      placeholder="Walk-in, Referral..."
                      value={newClient.reference_by}
                      onChange={(e) => setNewClient({ ...newClient, reference_by: e.target.value })}
                    />
                  </div>
                  <div className="field">
                    <label className="label">Client Notes</label>
                    <input
                      className="input input-sm"
                      placeholder="Document checklist / notes"
                      value={newClient.notes}
                      onChange={(e) => setNewClient({ ...newClient, notes: e.target.value })}
                    />
                  </div>
                </>
              )}
            </div>
          )}
        </div>

        {/* SECTION 2: SERVICE LINES */}
        <div className="sheet-head" style={{ borderTop: '1px solid var(--border)' }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', width: '100%', gap: 8, flexWrap: 'wrap' }}>
            <div className="sheet-head-title">
              <span>2. Services &amp; Charges</span>
              <span className="badge badge-slate">{lines.length} {lines.length === 1 ? 'item' : 'items'}</span>
            </div>
            <div className="section-2-actions" style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <input
                type="date"
                aria-label="Entry Date"
                className="input input-sm"
                style={{ width: 138 }}
                value={entryDate}
                onChange={(e) => setEntryDate(e.target.value)}
              />
              <button type="button" className="btn btn-secondary btn-sm" onClick={addLine}>
                <Plus size={14} /> Add Service
              </button>
            </div>
          </div>
        </div>

        {/* Desktop spreadsheet table */}
        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th style={{ width: 34 }}>#</th>
                <th style={{ minWidth: 220 }}>Service Catalog / Name <span className="req">*</span></th>
                <th style={{ minWidth: 120 }}>Ref / Ack No.</th>
                <th style={{ width: 68 }}>Qty</th>
                <th style={{ width: 105 }}>Charges (₹)</th>
                <th style={{ width: 95 }}>Extra Fee (₹)</th>
                <th style={{ width: 125 }}>Work Status</th>
                <th style={{ minWidth: 140 }}>Remarks</th>
                <th style={{ width: 100, textAlign: 'right' }}>Total</th>
                <th style={{ width: 42 }}></th>
              </tr>
            </thead>
            <tbody>
              {lines.map((line, idx) => {
                const lineTotal = Number(line.quantity || 1) * Number(line.unit_charges || 0) + Number(line.extra_charges || 0)
                return (
                  <tr key={idx}>
                    <td className="mono" style={{ color: 'var(--ink-muted)' }}>{idx + 1}</td>
                    <td>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                        <select
                          className="select select-sm"
                          required={line.service_id !== '__custom__'}
                          value={line.service_id}
                          onChange={(e) => handleLineServiceChange(idx, e.target.value)}
                        >
                          <option value="">Select service...</option>
                          {services.map((s) => (
                            <option key={s.id} value={s.id}>
                              {s.name} ({formatINR(s.charges)})
                            </option>
                          ))}
                          <option value="__custom__">Custom / Manual Service...</option>
                        </select>
                        {line.service_id === '__custom__' && (
                          <input
                            className="input input-sm"
                            required
                            placeholder="Enter custom service name..."
                            value={line.service_name}
                            onChange={(e) => updateLine(idx, { service_name: e.target.value })}
                          />
                        )}
                      </div>
                    </td>
                    <td>
                      <input
                        className="input input-sm mono"
                        placeholder="Ack / File #"
                        value={line.reference_no}
                        onChange={(e) => updateLine(idx, { reference_no: e.target.value })}
                      />
                    </td>
                    <td>
                      <input
                        type="number"
                        min={1}
                        className="input input-sm tabular"
                        value={line.quantity}
                        onChange={(e) => updateLine(idx, { quantity: e.target.value })}
                      />
                    </td>
                    <td>
                      <input
                        type="number"
                        min={0}
                        step="0.01"
                        className="input input-sm tabular"
                        value={line.unit_charges}
                        onChange={(e) => updateLine(idx, { unit_charges: e.target.value })}
                      />
                    </td>
                    <td>
                      <input
                        type="number"
                        min={0}
                        step="0.01"
                        className="input input-sm tabular"
                        value={line.extra_charges}
                        onChange={(e) => updateLine(idx, { extra_charges: e.target.value })}
                      />
                    </td>
                    <td>
                      <select
                        className="select select-sm"
                        value={line.status}
                        onChange={(e) => updateLine(idx, { status: e.target.value })}
                      >
                        <option value="pending">Pending</option>
                        <option value="in_progress">In Progress</option>
                        <option value="completed">Completed</option>
                        <option value="delivered">Delivered</option>
                      </select>
                    </td>
                    <td>
                      <input
                        className="input input-sm"
                        placeholder="Optional remarks"
                        value={line.remarks}
                        onChange={(e) => updateLine(idx, { remarks: e.target.value })}
                      />
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>
                      {formatINR(lineTotal)}
                    </td>
                    <td>
                      <button type="button" className="btn btn-ghost btn-sm" onClick={() => removeLine(idx)} title="Remove row">
                        <Trash2 size={14} color="var(--danger)" />
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>

        {/* Mobile stacked service line cards */}
        <div className="mobile-only">
          <div className="mobile-cards-list">
            {lines.map((line, idx) => {
              const lineTotal = Number(line.quantity || 1) * Number(line.unit_charges || 0) + Number(line.extra_charges || 0)
              return (
                <div key={idx} className="mobile-line-card">
                  <div className="mobile-line-head">
                    <span style={{ fontWeight: 700, fontSize: 13 }}>Service #{idx + 1}</span>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      <span className="badge badge-blue tabular" style={{ fontSize: 12 }}>{formatINR(lineTotal)}</span>
                      {lines.length > 1 && (
                        <button type="button" className="btn btn-ghost btn-sm" style={{ padding: '4px 6px', minHeight: 28 }} onClick={() => removeLine(idx)} aria-label="Remove service row">
                          <Trash2 size={14} color="var(--danger)" />
                        </button>
                      )}
                    </div>
                  </div>

                  <div className="mobile-line-body">
                    <div className="field">
                      <label className="label">Service <span className="req">*</span></label>
                      <select
                        className="select select-sm"
                        required={line.service_id !== '__custom__'}
                        value={line.service_id}
                        onChange={(e) => handleLineServiceChange(idx, e.target.value)}
                      >
                        <option value="">Select service...</option>
                        {services.map((s) => (
                          <option key={s.id} value={s.id}>
                            {s.name} ({formatINR(s.charges)})
                          </option>
                        ))}
                        <option value="__custom__">Custom / Manual Service...</option>
                      </select>
                      {line.service_id === '__custom__' && (
                        <input
                          className="input input-sm"
                          style={{ marginTop: 6 }}
                          required
                          placeholder="Type service name..."
                          value={line.service_name}
                          onChange={(e) => updateLine(idx, { service_name: e.target.value })}
                        />
                      )}
                    </div>

                    <div style={{ display: 'grid', gridTemplateColumns: '0.65fr 1.15fr 1.15fr', gap: 8 }}>
                      <div className="field">
                        <label className="label">Qty</label>
                        <input
                          type="number"
                          inputMode="numeric"
                          min={1}
                          className="input input-sm tabular"
                          value={line.quantity}
                          onChange={(e) => updateLine(idx, { quantity: e.target.value })}
                        />
                      </div>
                      <div className="field">
                        <label className="label">Charges ₹</label>
                        <input
                          type="number"
                          inputMode="decimal"
                          min={0}
                          step="0.01"
                          className="input input-sm tabular"
                          value={line.unit_charges}
                          onChange={(e) => updateLine(idx, { unit_charges: e.target.value })}
                        />
                      </div>
                      <div className="field">
                        <label className="label">Extra ₹</label>
                        <input
                          type="number"
                          inputMode="decimal"
                          min={0}
                          step="0.01"
                          className="input input-sm tabular"
                          value={line.extra_charges}
                          onChange={(e) => updateLine(idx, { extra_charges: e.target.value })}
                        />
                      </div>
                    </div>

                    <div className="mobile-record-grid">
                      <div className="field">
                        <label className="label">Ref / Ack No.</label>
                        <input
                          className="input input-sm mono"
                          placeholder="Ack #"
                          value={line.reference_no}
                          onChange={(e) => updateLine(idx, { reference_no: e.target.value })}
                        />
                      </div>
                      <div className="field">
                        <label className="label">Status</label>
                        <select
                          className="select select-sm"
                          value={line.status}
                          onChange={(e) => updateLine(idx, { status: e.target.value })}
                        >
                          <option value="pending">Pending</option>
                          <option value="in_progress">In Progress</option>
                          <option value="completed">Completed</option>
                          <option value="delivered">Delivered</option>
                        </select>
                      </div>
                    </div>

                    <div className="field">
                      <input
                        className="input input-sm"
                        placeholder="Remarks (optional)"
                        value={line.remarks}
                        onChange={(e) => updateLine(idx, { remarks: e.target.value })}
                      />
                    </div>
                  </div>
                </div>
              )
            })}
            <button type="button" className="btn btn-secondary btn-sm" style={{ width: '100%' }} onClick={addLine}>
              <Plus size={14} /> Add Another Service
            </button>
          </div>
        </div>

        {/* SECTION 3: BILLING & SUBMIT */}
        <div className="summary-strip">
          <div className="billing-strip-controls">
            <label className="col-span-full" style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontWeight: 700, fontSize: 13.5, cursor: 'pointer' }}>
              <input
                type="checkbox"
                checked={createBill}
                onChange={(e) => setCreateBill(e.target.checked)}
              />
              Generate Bill &amp; PDF Receipt Now
            </label>

            {createBill && (
              <>
                <div className="field" style={{ minWidth: 80 }}>
                  <span className="label">Discount ₹</span>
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
                <div className="field" style={{ minWidth: 74 }}>
                  <span className="label">GST %</span>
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
                <div className="field" style={{ minWidth: 112 }}>
                  <span className="label">Payment Mode</span>
                  <select
                    className="select select-sm"
                    value={paymentMethod}
                    onChange={(e) => setPaymentMethod(e.target.value)}
                  >
                    <option value="upi">UPI</option>
                    <option value="cash">Cash</option>
                    <option value="card">Card</option>
                    <option value="bank_transfer">Bank Transfer</option>
                  </select>
                </div>
                <div className="field" style={{ minWidth: 170 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span className="label">Paid ₹</span>
                    <span style={{ display: 'inline-flex', gap: 4 }}>
                      <button type="button" className="btn btn-ghost" style={{ padding: '1px 5px', minHeight: 18, fontSize: 10.5 }} onClick={() => setPaidAmount(String(netTotal))}>Full</button>
                      <button type="button" className="btn btn-ghost" style={{ padding: '1px 5px', minHeight: 18, fontSize: 10.5 }} onClick={() => setPaidAmount('0')}>Unpaid</button>
                    </span>
                  </div>
                  <input
                    type="number"
                    inputMode="decimal"
                    min={0}
                    step="0.01"
                    placeholder={String(netTotal)}
                    className="input input-sm tabular"
                    value={paidAmount}
                    onChange={(e) => setPaidAmount(e.target.value)}
                  />
                </div>
                <div className="field col-span-full" style={{ flex: '1 1 170px' }}>
                  <span className="label">Receipt Note</span>
                  <input
                    className="input input-sm"
                    placeholder="Optional receipt note..."
                    value={billNotes}
                    onChange={(e) => setBillNotes(e.target.value)}
                  />
                </div>
              </>
            )}
          </div>

          <div className="billing-strip-submit">
            <div style={{ textAlign: 'left' }}>
              <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                Subtotal {formatINR(subtotal)}
                {createBill && ` • Paid ${formatINR(effectivePaid)}`}
              </div>
              <div className="tabular" style={{ fontSize: 18, fontWeight: 700, color: 'var(--ink)' }}>
                Net: {formatINR(createBill ? netTotal : subtotal)}
              </div>
            </div>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              <Save size={16} />
              {saving ? 'Saving...' : createBill ? 'Save Entry & Bill' : 'Save Entry Only'}
            </button>
          </div>
        </div>
      </form>

      {/* LIVE REGISTER */}
      <div className="sheet-card">
        <div className="sheet-head">
          <div className="sheet-head-title">
            <span>Recent Data Entry Register</span>
            <span className="badge badge-slate">{entries.length} records</span>
          </div>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', flex: '1 1 260px', justifyContent: 'flex-end' }}>
            <div className="search-box" style={{ flex: '1 1 200px', maxWidth: 320 }}>
              <Search size={14} style={{ position: 'absolute', left: 9, top: 11, color: 'var(--ink-muted)' }} />
              <input
                className="input input-sm search-input"
                placeholder="Search client, mobile, Aadhaar, ref..."
                value={regQuery}
                onChange={(e) => setRegQuery(e.target.value)}
              />
            </div>
            <select
              className="select select-sm"
              style={{ width: 'auto', minWidth: 140 }}
              value={regStatus}
              onChange={(e) => setRegStatus(e.target.value)}
            >
              <option value="">All Statuses</option>
              <option value="pending">Pending</option>
              <option value="in_progress">In Progress</option>
              <option value="completed">Completed</option>
              <option value="delivered">Delivered</option>
            </select>
          </div>
        </div>

        {/* Desktop Register Table */}
        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Entry # / Date</th>
                <th>Client Details</th>
                <th>Service &amp; Ref No.</th>
                <th style={{ textAlign: 'right' }}>Charges</th>
                <th>Work Status</th>
                <th>Bill / Payment</th>
                <th style={{ textAlign: 'right' }}>Receipt &amp; Actions</th>
              </tr>
            </thead>
            <tbody>
              {loadingList ? (
                <tr><td colSpan={7} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>Loading data entries...</td></tr>
              ) : entries.length === 0 ? (
                <tr><td colSpan={7} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No data entries match your filter.</td></tr>
              ) : (
                entries.map((ent) => (
                  <tr key={ent.id}>
                    <td>
                      <div className="mono" style={{ fontWeight: 700, fontSize: 12.5 }}>{ent.entry_number}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.entry_date}</div>
                    </td>
                    <td>
                      <div style={{ fontWeight: 600 }}>{ent.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {ent.client_mobile}
                        {ent.client_aadhar ? ` • ${formatAadhaar(ent.client_aadhar, true)}` : ''}
                      </div>
                    </td>
                    <td>
                      <div style={{ fontWeight: 500 }}>{ent.service_name} {ent.quantity > 1 ? `×${ent.quantity}` : ''}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {ent.reference_no ? <span className="mono">Ref: {ent.reference_no}</span> : 'No ref'}
                        {ent.remarks ? ` • ${ent.remarks}` : ''}
                      </div>
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>
                      {formatINR(ent.total_charges)}
                    </td>
                    <td>
                      <select
                        className="select select-sm"
                        style={{ width: 128 }}
                        value={ent.status}
                        onChange={(e) => handleStatusChange(ent.id, e.target.value)}
                      >
                        <option value="pending">Pending</option>
                        <option value="in_progress">In Progress</option>
                        <option value="completed">Completed</option>
                        <option value="delivered">Delivered</option>
                        <option value="cancelled">Cancelled</option>
                      </select>
                    </td>
                    <td>
                      {ent.bill_id ? (
                        <div>
                          <div className="mono" style={{ fontSize: 12, fontWeight: 600 }}>{ent.bill_number}</div>
                          <span className={`badge ${ent.payment_status === 'paid' ? 'badge-sage' : ent.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                            {ent.payment_status}
                          </span>
                        </div>
                      ) : (
                        <span className="badge badge-slate">Unbilled</span>
                      )}
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <div style={{ display: 'inline-flex', gap: 6, flexWrap: 'wrap', justifyContent: 'flex-end' }}>
                        {ent.bill_id ? (
                          <>
                            <button
                              type="button"
                              className="btn btn-primary btn-sm"
                              onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}
                              title="Download PDF Receipt"
                            >
                              <Download size={13} /> PDF
                            </button>
                            <button
                              type="button"
                              className="btn btn-secondary btn-sm"
                              onClick={() => openBillModal(ent.bill_id)}
                              title="Preview / Print Receipt"
                            >
                              <Printer size={13} />
                            </button>
                          </>
                        ) : (
                          <>
                            <button
                              type="button"
                              className="btn btn-emerald btn-sm"
                              onClick={() => createBillFromEntry(ent)}
                            >
                              <Receipt size={13} /> Bill Now
                            </button>
                            <button
                              type="button"
                              className="btn btn-ghost btn-sm"
                              onClick={() => handleDeleteEntry(ent.id)}
                              title="Delete unbilled entry"
                            >
                              <Trash2 size={13} color="var(--danger)" />
                            </button>
                          </>
                        )}
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Mobile Register Cards */}
        <div className="mobile-only">
          <div className="mobile-cards-list">
            {loadingList ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>Loading data entries...</div>
            ) : entries.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No data entries match your filter.</div>
            ) : (
              entries.map((ent) => (
                <div key={ent.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700, fontSize: 14.5 }}>{ent.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {ent.client_mobile} {ent.client_aadhar ? `• ${formatAadhaar(ent.client_aadhar, true)}` : ''}
                      </div>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                      <div className="tabular" style={{ fontWeight: 700, fontSize: 15 }}>{formatINR(ent.total_charges)}</div>
                      <div className="mono" style={{ fontSize: 11, color: 'var(--ink-muted)' }}>{ent.entry_number}</div>
                    </div>
                  </div>

                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>{ent.service_name} {ent.quantity > 1 ? `×${ent.quantity}` : ''}</div>
                    <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 2 }}>
                      {ent.entry_date} {ent.reference_no ? `• Ref: ${ent.reference_no}` : ''}
                    </div>
                  </div>

                  <div className="mobile-record-grid" style={{ alignItems: 'center' }}>
                    <div className="field">
                      <label className="label">Work Status</label>
                      <select
                        className="select select-sm"
                        value={ent.status}
                        onChange={(e) => handleStatusChange(ent.id, e.target.value)}
                      >
                        <option value="pending">Pending</option>
                        <option value="in_progress">In Progress</option>
                        <option value="completed">Completed</option>
                        <option value="delivered">Delivered</option>
                        <option value="cancelled">Cancelled</option>
                      </select>
                    </div>
                    <div className="field">
                      <label className="label">Billing</label>
                      {ent.bill_id ? (
                        <div>
                          <div className="mono" style={{ fontSize: 11.5, fontWeight: 600 }}>{ent.bill_number}</div>
                          <span className={`badge ${ent.payment_status === 'paid' ? 'badge-sage' : ent.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                            {ent.payment_status}
                          </span>
                        </div>
                      ) : (
                        <span className="badge badge-slate">Unbilled</span>
                      )}
                    </div>
                  </div>

                  <div className="mobile-record-actions">
                    {ent.bill_id ? (
                      <>
                        <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}>
                          <Download size={14} /> Download PDF
                        </button>
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => openBillModal(ent.bill_id)}>
                          <Printer size={14} /> Preview
                        </button>
                      </>
                    ) : (
                      <>
                        <button type="button" className="btn btn-emerald btn-sm" onClick={() => createBillFromEntry(ent)}>
                          <Receipt size={14} /> Bill Now
                        </button>
                        <button type="button" className="btn btn-danger btn-sm" onClick={() => handleDeleteEntry(ent.id)}>
                          <Trash2 size={14} /> Delete
                        </button>
                      </>
                    )}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      <ReceiptModal bill={previewBill} center={center} onClose={() => setPreviewBill(null)} />
    </div>
  )
}
