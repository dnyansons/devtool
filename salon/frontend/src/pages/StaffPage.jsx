import React, { useEffect, useState } from 'react'
import { Plus, Pencil, IndianRupee, Users } from 'lucide-react'
import { apiRequest, formatINR, todayISO } from '../api/client'
import Modal from '../components/Modal'

function firstOfMonthISO() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-01`
}

export default function StaffPage() {
  const [tab, setTab] = useState('commissions')
  const [staff, setStaff] = useState([])
  const [commData, setCommData] = useState(null)
  const [from, setFrom] = useState(firstOfMonthISO())
  const [to, setTo] = useState(todayISO())
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showModal, setShowModal] = useState(false)
  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState({ name: '', phone: '', email: '', role: 'Hair Stylist', commission_pct: 20, is_active: true })
  const [saving, setSaving] = useState(false)

  const loadAll = async () => {
    setLoading(true)
    setError('')
    try {
      const [stRes, cRes] = await Promise.all([
        apiRequest('/api/staff'),
        apiRequest(`/api/staff/commissions?from=${from}&to=${to}`),
      ])
      setStaff(stRes.staff || [])
      setCommData(cRes)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadAll()
  }, [from, to])

  const openAdd = () => {
    setEditing(null)
    setForm({ name: '', phone: '', email: '', role: 'Hair Stylist', commission_pct: 20, is_active: true })
    setShowModal(true)
  }

  const openEdit = (st) => {
    setEditing(st)
    setForm({
      name: st.name,
      phone: st.phone,
      email: st.email || '',
      role: st.role,
      commission_pct: st.commission_pct,
      is_active: st.is_active,
    })
    setShowModal(true)
  }

  const save = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      const payload = { ...form, commission_pct: Number(form.commission_pct) }
      if (editing) {
        await apiRequest(`/api/staff/${editing.id}`, { method: 'PUT', body: payload })
      } else {
        await apiRequest('/api/staff', { method: 'POST', body: payload })
      }
      setShowModal(false)
      loadAll()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Staff & Commissions</h1>
          <p className="page-sub">Manage stylists, beauticians, and automatic service commission earnings (Premium).</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={openAdd}>
          <Plus size={16} /> Add Staff Member
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 18, flexWrap: 'wrap', gap: 12 }}>
        <div className="tabs">
          <button type="button" className={`tab-btn ${tab === 'commissions' ? 'active' : ''}`} onClick={() => setTab('commissions')}>
            <IndianRupee size={13} style={{ verticalAlign: -2 }} /> Commissions
          </button>
          <button type="button" className={`tab-btn ${tab === 'directory' ? 'active' : ''}`} onClick={() => setTab('directory')}>
            <Users size={13} style={{ verticalAlign: -2 }} /> Staff Directory ({staff.length})
          </button>
        </div>

        {tab === 'commissions' && (
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <input type="date" className="input" style={{ width: 'auto' }} value={from} onChange={(e) => setFrom(e.target.value)} />
            <span style={{ color: 'var(--ink-muted)' }}>to</span>
            <input type="date" className="input" style={{ width: 'auto' }} value={to} onChange={(e) => setTo(e.target.value)} />
          </div>
        )}
      </div>

      {loading ? (
        <div className="card">Loading staff details & commissions...</div>
      ) : tab === 'commissions' ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="grid-2">
            <div className="card">
              <div className="kpi-label">Attributed Paid Sales</div>
              <div className="kpi-value">{formatINR(commData?.total_sales_inr || 0)}</div>
              <div className="kpi-sub">From paid invoices ({from} to {to})</div>
            </div>
            <div className="card">
              <div className="kpi-label">Total Earned Commissions</div>
              <div className="kpi-value" style={{ color: 'var(--accent)' }}>{formatINR(commData?.total_commission || 0)}</div>
              <div className="kpi-sub">Calculated automatically per invoice item</div>
            </div>
          </div>

          <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
            <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
              Commission Summary by Staff
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Staff Member</th>
                    <th>Role</th>
                    <th style={{ textAlign: 'right' }}>Rate</th>
                    <th style={{ textAlign: 'right' }}>Paid Services</th>
                    <th style={{ textAlign: 'right' }}>Paid Sales</th>
                    <th style={{ textAlign: 'right' }}>Earned Commission</th>
                    <th style={{ textAlign: 'right' }}>Unpaid Sales</th>
                  </tr>
                </thead>
                <tbody>
                  {(commData?.summaries || []).map((s) => (
                    <tr key={s.staff_id}>
                      <td style={{ fontWeight: 700 }}>{s.staff_name}</td>
                      <td style={{ color: 'var(--ink-muted)' }}>{s.role}</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{s.commission_pct}%</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{s.services_count}</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(s.gross_sales_inr)}</td>
                      <td className="tabular" style={{ textAlign: 'right', fontWeight: 700, color: 'var(--sage)' }}>
                        {formatINR(s.earned_commission_inr)}
                      </td>
                      <td className="tabular" style={{ textAlign: 'right', color: 'var(--amber)' }}>
                        {formatINR(s.pending_sales_inr)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {(commData?.recent_entries || []).length > 0 && (
            <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
              <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
                Itemized Commission Ledger
              </div>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Date</th>
                      <th>Invoice #</th>
                      <th>Staff</th>
                      <th>Service</th>
                      <th>Bill Status</th>
                      <th style={{ textAlign: 'right' }}>Sale</th>
                      <th style={{ textAlign: 'right' }}>Commission</th>
                    </tr>
                  </thead>
                  <tbody>
                    {commData.recent_entries.map((e, i) => (
                      <tr key={i}>
                        <td className="tabular">{e.invoice_date}</td>
                        <td className="tabular">{e.invoice_number}</td>
                        <td style={{ fontWeight: 600 }}>{e.staff_name}</td>
                        <td>{e.service_name}</td>
                        <td><span className={`badge ${e.payment_status === 'paid' ? 'badge-sage' : 'badge-amber'}`}>{e.payment_status}</span></td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(e.line_total)}</td>
                        <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>
                          {formatINR(e.commission_amount)} ({e.commission_pct}%)
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
        </div>
      ) : (
        <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Role / Specialty</th>
                  <th>Contact</th>
                  <th style={{ textAlign: 'right' }}>Commission %</th>
                  <th>Status</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {staff.map((st) => (
                  <tr key={st.id}>
                    <td style={{ fontWeight: 700 }}>{st.name}</td>
                    <td>{st.role}</td>
                    <td>
                      <div>{st.phone}</div>
                      {st.email && <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{st.email}</div>}
                    </td>
                    <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{st.commission_pct}%</td>
                    <td>
                      <span className={`badge ${st.is_active ? 'badge-sage' : 'badge-neutral'}`}>
                        {st.is_active ? 'Active' : 'Inactive'}
                      </span>
                    </td>
                    <td>
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEdit(st)}>
                        <Pencil size={13} /> Edit
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {showModal && (
        <Modal title={editing ? 'Edit Staff Member' : 'Add Staff Member'} onClose={() => setShowModal(false)}>
          <form onSubmit={save}>
            <div className="field">
              <label>Full Name *</label>
              <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
            </div>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Phone *</label>
                <input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} required />
              </div>
              <div className="field">
                <label>Email</label>
                <input type="email" className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
            </div>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Role / Specialty *</label>
                <input className="input" placeholder="e.g. Senior Hair Stylist" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })} required />
              </div>
              <div className="field">
                <label>Commission Rate (%) *</label>
                <input
                  type="number"
                  min={0}
                  max={100}
                  step="0.5"
                  className="input"
                  value={form.commission_pct}
                  onChange={(e) => setForm({ ...form, commission_pct: e.target.value })}
                  required
                />
              </div>
            </div>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 18, fontSize: 13.5 }}>
              <input type="checkbox" checked={form.is_active} onChange={(e) => setForm({ ...form, is_active: e.target.checked })} />
              Available for booking & billing attribution
            </label>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowModal(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? 'Saving...' : 'Save Staff'}
              </button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}
