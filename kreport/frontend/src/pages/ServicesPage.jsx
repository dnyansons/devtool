import React, { useEffect, useState } from 'react'
import { Plus, Pencil, Trash2, Search } from 'lucide-react'
import { apiRequest, formatINR } from '../api/client'
import Modal from '../components/Modal'

const emptyServiceForm = () => ({
  service_code: '',
  name: '',
  category: 'Identity & KYC',
  charges: '',
  gst_pct: 0,
  turnaround_days: 'Same Day',
  description: '',
  is_active: true,
})

export default function ServicesPage() {
  const [services, setServices] = useState([])
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  // Quick inline add row for fast data-entry style service creation
  const [quick, setQuick] = useState({ name: '', charges: '', category: 'General', gst_pct: 0 })
  const [quickSaving, setQuickSaving] = useState(false)

  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState(emptyServiceForm())
  const [showModal, setShowModal] = useState(false)
  const [saving, setSaving] = useState(false)

  const load = async (q = query) => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest(`/api/services?q=${encodeURIComponent(q)}`)
      setServices(res.services || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(() => load(query), 150)
    return () => clearTimeout(t)
  }, [query])

  const quickAdd = async (e) => {
    e.preventDefault()
    if (!quick.name.trim()) return
    setQuickSaving(true)
    setError('')
    try {
      await apiRequest('/api/services', {
        method: 'POST',
        body: {
          name: quick.name,
          charges: Number(quick.charges || 0),
          category: quick.category || 'General',
          gst_pct: Number(quick.gst_pct || 0),
        },
      })
      setQuick({ name: '', charges: '', category: quick.category, gst_pct: 0 })
      load(query)
    } catch (err) {
      setError(err.message)
    } finally {
      setQuickSaving(false)
    }
  }

  const openEdit = (s) => {
    setEditing(s)
    setForm({
      service_code: s.service_code || '',
      name: s.name || '',
      category: s.category || 'General',
      charges: s.charges,
      gst_pct: s.gst_pct || 0,
      turnaround_days: s.turnaround_days || '',
      description: s.description || '',
      is_active: Boolean(s.is_active),
    })
    setShowModal(true)
  }

  const openNewModal = () => {
    setEditing(null)
    setForm(emptyServiceForm())
    setShowModal(true)
  }

  const saveModal = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      const body = {
        ...form,
        charges: Number(form.charges || 0),
        gst_pct: Number(form.gst_pct || 0),
      }
      if (editing) {
        await apiRequest(`/api/services/${editing.id}`, { method: 'PUT', body })
      } else {
        await apiRequest('/api/services', { method: 'POST', body })
      }
      setShowModal(false)
      load(query)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const removeService = async (s) => {
    if (!window.confirm(`Remove or archive "${s.name}"?`)) return
    setError('')
    try {
      await apiRequest(`/api/services/${s.id}`, { method: 'DELETE' })
      load(query)
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Services &amp; Charges</h1>
          <p className="page-sub">Manage your service catalog with standard charges, GST rates, and turnaround notes.</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={openNewModal}>
          <Plus size={16} /> Add Detailed Service
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      {/* Quick Inline Data-Entry Service Add */}
      <form onSubmit={quickAdd} className="sheet-card" style={{ marginBottom: 18 }}>
        <div className="sheet-head">
          <div className="sheet-head-title">Quick Service Entry (Name &amp; Charges)</div>
        </div>
        <div className="sheet-body" style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'flex-end' }}>
          <div className="field" style={{ flex: '2 1 220px' }}>
            <label className="label">Service Name <span className="req">*</span></label>
            <input
              className="input input-sm"
              required
              placeholder="e.g. Cast Certificate Application"
              value={quick.name}
              onChange={(e) => setQuick({ ...quick, name: e.target.value })}
            />
          </div>
          <div className="field" style={{ flex: '1 1 120px' }}>
            <label className="label">Charges (₹) <span className="req">*</span></label>
            <input
              type="number"
              inputMode="decimal"
              min={0}
              step="0.01"
              required
              className="input input-sm tabular"
              placeholder="250"
              value={quick.charges}
              onChange={(e) => setQuick({ ...quick, charges: e.target.value })}
            />
          </div>
          <div className="field" style={{ flex: '1 1 150px' }}>
            <label className="label">Category</label>
            <input
              className="input input-sm"
              placeholder="Certificates, KYC, Tax..."
              value={quick.category}
              onChange={(e) => setQuick({ ...quick, category: e.target.value })}
            />
          </div>
          <div className="field" style={{ flex: '0 1 90px', minWidth: 80 }}>
            <label className="label">GST %</label>
            <input
              type="number"
              inputMode="decimal"
              min={0}
              max={28}
              step="0.5"
              className="input input-sm tabular"
              value={quick.gst_pct}
              onChange={(e) => setQuick({ ...quick, gst_pct: e.target.value })}
            />
          </div>
          <button type="submit" className="btn btn-primary btn-sm" style={{ flex: '0 0 auto' }} disabled={quickSaving}>
            <Plus size={14} /> {quickSaving ? 'Adding...' : 'Add Service'}
          </button>
        </div>
      </form>

      <div className="sheet-card">
        <div className="sheet-head">
          <div className="sheet-head-title">
            <span>Service Rate Card</span>
            <span className="badge badge-slate">{services.length} services</span>
          </div>
          <div className="search-box" style={{ flex: '1 1 200px', maxWidth: 300 }}>
            <Search size={14} style={{ position: 'absolute', left: 10, top: 11, color: 'var(--ink-muted)' }} />
            <input
              className="input input-sm search-input"
              placeholder="Search service name or code..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
        </div>

        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Code</th>
                <th>Service Name</th>
                <th>Category</th>
                <th style={{ textAlign: 'right' }}>Charges</th>
                <th style={{ textAlign: 'right' }}>GST %</th>
                <th>Turnaround</th>
                <th>Status</th>
                <th style={{ textAlign: 'right' }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={8} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>Loading services...</td></tr>
              ) : services.length === 0 ? (
                <tr><td colSpan={8} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No services found.</td></tr>
              ) : (
                services.map((s) => (
                  <tr key={s.id}>
                    <td className="mono" style={{ fontSize: 12 }}>{s.service_code || '—'}</td>
                    <td>
                      <div style={{ fontWeight: 600 }}>{s.name}</div>
                      {s.description && <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{s.description}</div>}
                    </td>
                    <td><span className="badge badge-blue">{s.category}</span></td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(s.charges)}</td>
                    <td className="tabular" style={{ textAlign: 'right' }}>{s.gst_pct}%</td>
                    <td style={{ color: 'var(--ink-muted)' }}>{s.turnaround_days || '—'}</td>
                    <td>
                      <span className={`badge ${s.is_active ? 'badge-sage' : 'badge-slate'}`}>
                        {s.is_active ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <div style={{ display: 'inline-flex', gap: 6 }}>
                        <button type="button" className="btn btn-ghost btn-sm" onClick={() => openEdit(s)}>
                          <Pencil size={13} />
                        </button>
                        <button type="button" className="btn btn-ghost btn-sm" onClick={() => removeService(s)}>
                          <Trash2 size={13} color="var(--danger)" />
                        </button>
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
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>Loading services...</div>
            ) : services.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No services found.</div>
            ) : (
              services.map((s) => (
                <div key={s.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700 }}>{s.name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{s.service_code || '—'} • {s.category}</div>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                      <div className="tabular" style={{ fontWeight: 700, fontSize: 15.5 }}>{formatINR(s.charges)}</div>
                      <span className={`badge ${s.is_active ? 'badge-sage' : 'badge-slate'}`}>{s.is_active ? 'Active' : 'Inactive'}</span>
                    </div>
                  </div>
                  {s.description && <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>{s.description}</div>}
                  <div className="mobile-record-actions">
                    <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEdit(s)}>
                      <Pencil size={13} /> Edit
                    </button>
                    <button type="button" className="btn btn-danger btn-sm" onClick={() => removeService(s)}>
                      <Trash2 size={13} /> Remove
                    </button>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {showModal && (
        <Modal title={editing ? `Edit Service — ${editing.name}` : 'Add Service'} onClose={() => setShowModal(false)}>
          <form onSubmit={saveModal} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="grid-2">
              <div className="field">
                <label className="label">Service Code</label>
                <input className="input mono" placeholder="Auto e.g. SRV-09" value={form.service_code} onChange={(e) => setForm({ ...form, service_code: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Category</label>
                <input className="input" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })} />
              </div>
            </div>
            <div className="field">
              <label className="label">Service Name <span className="req">*</span></label>
              <input className="input" required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            </div>
            <div className="grid-3">
              <div className="field">
                <label className="label">Charges (₹) <span className="req">*</span></label>
                <input type="number" min={0} step="0.01" required className="input tabular" value={form.charges} onChange={(e) => setForm({ ...form, charges: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Default GST %</label>
                <input type="number" min={0} max={28} step="0.5" className="input tabular" value={form.gst_pct} onChange={(e) => setForm({ ...form, gst_pct: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Turnaround Time</label>
                <input className="input" placeholder="e.g. Same Day" value={form.turnaround_days} onChange={(e) => setForm({ ...form, turnaround_days: e.target.value })} />
              </div>
            </div>
            <div className="field">
              <label className="label">Description / Required Documents</label>
              <textarea className="textarea" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
            </div>
            <label style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontSize: 13.5, fontWeight: 600 }}>
              <input type="checkbox" checked={form.is_active} onChange={(e) => setForm({ ...form, is_active: e.target.checked })} />
              Active in Data Entry &amp; Billing dropdowns
            </label>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 6 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowModal(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>{saving ? 'Saving...' : 'Save Service'}</button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}
