import React, { useEffect, useState } from 'react'
import { Plus, Search, Pencil, Eye, EyeOff, History, Download, Trash2 } from 'lucide-react'
import { apiRequest, downloadBillPDF, formatAadhaar, formatINR } from '../api/client'
import Modal from '../components/Modal'

const emptyClientForm = () => ({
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

export default function ClientsPage() {
  const [clients, setClients] = useState([])
  const [query, setQuery] = useState('')
  const [showFullAadhaar, setShowFullAadhaar] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState(emptyClientForm())
  const [saving, setSaving] = useState(false)

  const [detailData, setDetailData] = useState(null)
  const [detailLoading, setDetailLoading] = useState(false)

  const load = async (q = query) => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest(`/api/clients?q=${encodeURIComponent(q)}`)
      setClients(res.clients || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(() => load(query), 180)
    return () => clearTimeout(t)
  }, [query])

  const openAdd = () => {
    setEditing(null)
    setForm(emptyClientForm())
    setShowForm(true)
  }

  const openEdit = (c) => {
    setEditing(c)
    setForm({
      name: c.name || '',
      mobile: c.mobile || '',
      alt_mobile: c.alt_mobile || '',
      email: c.email || '',
      aadhar_number: c.aadhar_number || '',
      pan_number: c.pan_number || '',
      dob: c.dob || '',
      gender: c.gender || '',
      guardian_name: c.guardian_name || '',
      occupation: c.occupation || '',
      address: c.address || '',
      city: c.city || '',
      state: c.state || '',
      pincode: c.pincode || '',
      reference_by: c.reference_by || '',
      notes: c.notes || '',
    })
    setShowForm(true)
  }

  const saveClient = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      if (editing) {
        await apiRequest(`/api/clients/${editing.id}`, { method: 'PUT', body: form })
      } else {
        await apiRequest('/api/clients', { method: 'POST', body: form })
      }
      setShowForm(false)
      load(query)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const deleteClient = async (c) => {
    if (!window.confirm(`Delete client "${c.name}"?`)) return
    setError('')
    try {
      await apiRequest(`/api/clients/${c.id}`, { method: 'DELETE' })
      load(query)
    } catch (err) {
      setError(err.message)
    }
  }

  const openDetail = async (id) => {
    setDetailLoading(true)
    try {
      const res = await apiRequest(`/api/clients/${id}`)
      setDetailData(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setDetailLoading(false)
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Clients &amp; KYC Details</h1>
          <p className="page-sub">Create and manage client profiles with Name, Mobile, Email, Aadhaar, PAN, Address, and full history.</p>
        </div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => setShowFullAadhaar((v) => !v)}
          >
            {showFullAadhaar ? <EyeOff size={14} /> : <Eye size={14} />}
            {showFullAadhaar ? 'Mask Aadhaar' : 'Show Full Aadhaar'}
          </button>
          <button type="button" className="btn btn-primary" onClick={openAdd}>
            <Plus size={16} /> Create Client Detail
          </button>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="sheet-card">
        <div className="sheet-head">
          <div className="sheet-head-title">
            <span>Client Directory</span>
            <span className="badge badge-slate">{clients.length} clients</span>
          </div>
          <div className="search-box" style={{ flex: '1 1 220px', maxWidth: 340 }}>
            <Search size={14} style={{ position: 'absolute', left: 10, top: 11, color: 'var(--ink-muted)' }} />
            <input
              className="input input-sm search-input"
              placeholder="Search name, mobile, Aadhaar, PAN, city..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
        </div>

        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Code &amp; Name</th>
                <th>Mobile &amp; Email</th>
                <th>Aadhaar &amp; PAN</th>
                <th>Address</th>
                <th style={{ textAlign: 'right' }}>Entries / Billed</th>
                <th style={{ textAlign: 'right' }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>Loading clients...</td></tr>
              ) : clients.length === 0 ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No clients found. Click Create Client Detail to add one.</td></tr>
              ) : (
                clients.map((c) => (
                  <tr key={c.id}>
                    <td>
                      <div style={{ fontWeight: 700 }}>{c.name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {c.client_code} {c.guardian_name ? `• C/o ${c.guardian_name}` : ''}
                      </div>
                    </td>
                    <td>
                      <div className="mono" style={{ fontWeight: 600 }}>{c.mobile}</div>
                      <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{c.email || c.alt_mobile || '—'}</div>
                    </td>
                    <td>
                      <div className="mono">{formatAadhaar(c.aadhar_number, !showFullAadhaar)}</div>
                      {c.pan_number && <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>PAN: {c.pan_number}</div>}
                    </td>
                    <td style={{ maxWidth: 260 }}>
                      <div>{c.address || '—'}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {[c.city, c.state, c.pincode].filter(Boolean).join(', ')}
                      </div>
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <div className="tabular" style={{ fontWeight: 700 }}>{formatINR(c.total_billed || 0)}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{c.entry_count || 0} entries • {c.bill_count || 0} bills</div>
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <div style={{ display: 'inline-flex', gap: 6 }}>
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => openDetail(c.id)}>
                          <History size={13} /> History
                        </button>
                        <button type="button" className="btn btn-ghost btn-sm" onClick={() => openEdit(c)} title="Edit client">
                          <Pencil size={13} />
                        </button>
                        {(c.entry_count || 0) === 0 && (c.bill_count || 0) === 0 && (
                          <button type="button" className="btn btn-ghost btn-sm" onClick={() => deleteClient(c)} title="Delete client">
                            <Trash2 size={13} color="var(--danger)" />
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <div className="mobile-only">
          <div className="mobile-cards-list">
            {loading ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>Loading clients...</div>
            ) : clients.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No clients found.</div>
            ) : (
              clients.map((c) => (
                <div key={c.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700, fontSize: 14.5 }}>{c.name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {c.client_code} • {c.mobile}
                      </div>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                      <div className="tabular" style={{ fontWeight: 700 }}>{formatINR(c.total_billed || 0)}</div>
                      <div style={{ fontSize: 11, color: 'var(--ink-muted)' }}>{c.entry_count || 0} entries</div>
                    </div>
                  </div>
                  <div className="mobile-record-grid" style={{ fontSize: 12.5 }}>
                    <div><span className="label">Aadhaar</span><div className="mono">{formatAadhaar(c.aadhar_number, !showFullAadhaar)}</div></div>
                    <div><span className="label">PAN</span><div className="mono">{c.pan_number || '—'}</div></div>
                    <div className="col-span-full"><span className="label">Email</span><div>{c.email || '—'}</div></div>
                    <div className="col-span-full"><span className="label">Address</span><div>{[c.address, c.city, c.state, c.pincode].filter(Boolean).join(', ') || '—'}</div></div>
                  </div>
                  <div className="mobile-record-actions">
                    <button type="button" className="btn btn-secondary btn-sm" onClick={() => openDetail(c.id)}>
                      <History size={13} /> History
                    </button>
                    <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEdit(c)}>
                      <Pencil size={13} /> Edit
                    </button>
                    {(c.entry_count || 0) === 0 && (c.bill_count || 0) === 0 && (
                      <button type="button" className="btn btn-danger btn-sm" onClick={() => deleteClient(c)}>
                        <Trash2 size={13} /> Delete
                      </button>
                    )}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {showForm && (
        <Modal title={editing ? `Edit Client — ${editing.name}` : 'Create Client Detail'} wide onClose={() => setShowForm(false)}>
          <form onSubmit={saveClient} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="grid-3">
              <div className="field">
                <label className="label">Full Name <span className="req">*</span></label>
                <input className="input" required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Mobile Number <span className="req">*</span></label>
                <input type="tel" inputMode="numeric" className="input mono" required placeholder="10-digit mobile" value={form.mobile} onChange={(e) => setForm({ ...form, mobile: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Alternate / WhatsApp Mobile</label>
                <input type="tel" inputMode="numeric" className="input mono" value={form.alt_mobile} onChange={(e) => setForm({ ...form, alt_mobile: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Email Address</label>
                <input type="email" inputMode="email" className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Aadhaar Number (12 digits)</label>
                <input inputMode="numeric" className="input mono" maxLength={14} placeholder="4512 8934 1201" value={form.aadhar_number} onChange={(e) => setForm({ ...form, aadhar_number: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">PAN Number</label>
                <input className="input mono" maxLength={10} placeholder="ABCDE1234F" value={form.pan_number} onChange={(e) => setForm({ ...form, pan_number: e.target.value.toUpperCase() })} />
              </div>
              <div className="field">
                <label className="label">Date of Birth</label>
                <input type="date" className="input" value={form.dob} onChange={(e) => setForm({ ...form, dob: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Gender</label>
                <select className="select" value={form.gender} onChange={(e) => setForm({ ...form, gender: e.target.value })}>
                  <option value="">Select</option>
                  <option value="Female">Female</option>
                  <option value="Male">Male</option>
                  <option value="Other">Other</option>
                </select>
              </div>
              <div className="field">
                <label className="label">Guardian / Father / Spouse Name</label>
                <input className="input" value={form.guardian_name} onChange={(e) => setForm({ ...form, guardian_name: e.target.value })} />
              </div>
            </div>

            <div className="field">
              <label className="label">Full Street Address</label>
              <input className="input" placeholder="House / Flat, Building, Road, Landmark" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
            </div>

            <div className="grid-4">
              <div className="field">
                <label className="label">City / Village</label>
                <input className="input" value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">State</label>
                <input className="input" value={form.state} onChange={(e) => setForm({ ...form, state: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Pincode</label>
                <input inputMode="numeric" className="input mono" maxLength={6} value={form.pincode} onChange={(e) => setForm({ ...form, pincode: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Occupation</label>
                <input className="input" value={form.occupation} onChange={(e) => setForm({ ...form, occupation: e.target.value })} />
              </div>
            </div>

            <div className="grid-2">
              <div className="field">
                <label className="label">Reference / Source</label>
                <input className="input" value={form.reference_by} onChange={(e) => setForm({ ...form, reference_by: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Remarks / Document Notes</label>
                <input className="input" value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 6, flexWrap: 'wrap' }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowForm(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? 'Saving...' : editing ? 'Update Client' : 'Save Client'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {(detailLoading || detailData) && (
        <Modal
          title={detailData ? `${detailData.client.name} (${detailData.client.client_code})` : 'Loading Client...'}
          wide
          onClose={() => setDetailData(null)}
        >
          {detailLoading ? (
            <div>Loading client record...</div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div className="grid-3" style={{ background: 'var(--surface-warm)', padding: 14, borderRadius: 10, border: '1px solid var(--border)' }}>
                <div><span className="label">Mobile</span><div className="mono">{detailData.client.mobile}</div></div>
                <div><span className="label">Aadhaar</span><div className="mono">{formatAadhaar(detailData.client.aadhar_number, false)}</div></div>
                <div><span className="label">PAN</span><div className="mono">{detailData.client.pan_number || '—'}</div></div>
                <div><span className="label">Email</span><div>{detailData.client.email || '—'}</div></div>
                <div><span className="label">DOB / Gender</span><div>{[detailData.client.dob, detailData.client.gender].filter(Boolean).join(' • ') || '—'}</div></div>
                <div><span className="label">Guardian / Occupation</span><div>{[detailData.client.guardian_name, detailData.client.occupation].filter(Boolean).join(' • ') || '—'}</div></div>
                <div className="col-span-full">
                  <span className="label">Address</span>
                  <div>{[detailData.client.address, detailData.client.city, detailData.client.state, detailData.client.pincode].filter(Boolean).join(', ') || '—'}</div>
                </div>
              </div>

              <div>
                <h4 style={{ margin: '0 0 8px' }}>Service Entries ({detailData.entries?.length || 0})</h4>
                <div className="table-wrap" style={{ border: '1px solid var(--border)', borderRadius: 8 }}>
                  <table>
                    <thead>
                      <tr><th>Entry #</th><th>Date</th><th>Service</th><th>Ref #</th><th>Status</th><th style={{ textAlign: 'right' }}>Total</th></tr>
                    </thead>
                    <tbody>
                      {(detailData.entries || []).length === 0 ? (
                        <tr><td colSpan={6} style={{ color: 'var(--ink-muted)' }}>No service entries yet.</td></tr>
                      ) : (
                        detailData.entries.map((e) => (
                          <tr key={e.id}>
                            <td className="mono">{e.entry_number}</td>
                            <td>{e.entry_date}</td>
                            <td>{e.service_name}</td>
                            <td className="mono">{e.reference_no || '—'}</td>
                            <td><span className="badge badge-slate">{e.status}</span></td>
                            <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>{formatINR(e.total_charges)}</td>
                          </tr>
                        ))
                      )}
                    </tbody>
                  </table>
                </div>
              </div>

              <div>
                <h4 style={{ margin: '0 0 8px' }}>Bills &amp; Receipts ({detailData.bills?.length || 0})</h4>
                <div className="table-wrap" style={{ border: '1px solid var(--border)', borderRadius: 8 }}>
                  <table>
                    <thead>
                      <tr><th>Bill #</th><th>Date</th><th>Status</th><th style={{ textAlign: 'right' }}>Total</th><th style={{ textAlign: 'right' }}>Paid</th><th style={{ textAlign: 'right' }}>Receipt</th></tr>
                    </thead>
                    <tbody>
                      {(detailData.bills || []).length === 0 ? (
                        <tr><td colSpan={6} style={{ color: 'var(--ink-muted)' }}>No bills yet.</td></tr>
                      ) : (
                        detailData.bills.map((b) => (
                          <tr key={b.id}>
                            <td className="mono">{b.bill_number}</td>
                            <td>{b.bill_date}</td>
                            <td><span className={`badge ${b.payment_status === 'paid' ? 'badge-sage' : 'badge-amber'}`}>{b.payment_status}</span></td>
                            <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(b.total_amount)}</td>
                            <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(b.paid_amount)}</td>
                            <td style={{ textAlign: 'right' }}>
                              <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(b.id, b.bill_number)}>
                                <Download size={12} /> PDF
                              </button>
                            </td>
                          </tr>
                        ))
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          )}
        </Modal>
      )}
    </div>
  )
}
