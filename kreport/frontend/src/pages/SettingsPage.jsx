import React, { useEffect, useState } from 'react'
import { Save } from 'lucide-react'
import { apiRequest } from '../api/client'
import { useAuth } from '../context/AuthContext'

export default function SettingsPage() {
  const { user, center, setCenter } = useAuth()
  const [form, setForm] = useState({
    name: '',
    tagline: '',
    owner_name: '',
    phone: '',
    email: '',
    address: '',
    city: '',
    state: '',
    pincode: '',
    gst_number: '',
    upi_id: '',
    receipt_footer: '',
  })
  const [users, setUsers] = useState([])
  const [saving, setSaving] = useState(false)
  const [savedMsg, setSavedMsg] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    if (center) {
      setForm({
        name: center.name || '',
        tagline: center.tagline || '',
        owner_name: center.owner_name || '',
        phone: center.phone || '',
        email: center.email || '',
        address: center.address || '',
        city: center.city || '',
        state: center.state || '',
        pincode: center.pincode || '',
        gst_number: center.gst_number || '',
        upi_id: center.upi_id || '',
        receipt_footer: center.receipt_footer || '',
      })
    }
  }, [center])

  useEffect(() => {
    if (user?.role === 'admin') {
      apiRequest('/api/users')
        .then((res) => setUsers(res.users || []))
        .catch(() => {})
    }
  }, [user?.role])

  const saveProfile = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    setSavedMsg('')
    try {
      const res = await apiRequest('/api/profile', { method: 'PUT', body: form })
      setCenter(res.center)
      setSavedMsg('Center profile & receipt settings saved.')
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const toggleUser = async (u) => {
    try {
      await apiRequest(`/api/users/${u.id}`, {
        method: 'PATCH',
        body: { is_active: !u.is_active },
      })
      setUsers((prev) => prev.map((x) => (x.id === u.id ? { ...x, is_active: !x.is_active } : x)))
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Center Settings</h1>
          <p className="page-sub">Details entered here appear on PDF receipts, printed bills, and feedback pages.</p>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}
      {savedMsg && <div className="alert-success">{savedMsg}</div>}

      <form onSubmit={saveProfile} style={{ display: 'flex', flexDirection: 'column', gap: 14, marginBottom: 18 }}>
        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">
              <span className="badge badge-blue">1</span>
              <span>Center Details</span>
            </div>
          </div>
          <div className="sheet-body">
            <div className="entry-grid">
              <div className="field mobile-span-2 col-span-2">
                <label className="label">Center / Business Name <span className="req">*</span></label>
                <input className="input" required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Phone</label>
                <input type="tel" inputMode="numeric" className="input mono" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Email</label>
                <input type="email" inputMode="email" className="input" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
              <div className="field mobile-span-2 col-span-2">
                <label className="label">Tagline</label>
                <input className="input" value={form.tagline} onChange={(e) => setForm({ ...form, tagline: e.target.value })} />
              </div>
              <div className="field mobile-span-2 col-span-2">
                <label className="label">Owner / Authorized Signatory</label>
                <input className="input" value={form.owner_name} onChange={(e) => setForm({ ...form, owner_name: e.target.value })} />
              </div>
              <div className="field mobile-span-2 col-span-2">
                <label className="label">Address</label>
                <input className="input" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">City</label>
                <input className="input" value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Pincode</label>
                <input inputMode="numeric" className="input mono" maxLength={6} value={form.pincode} onChange={(e) => setForm({ ...form, pincode: e.target.value })} />
              </div>
            </div>
          </div>
        </div>

        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">
              <span className="badge badge-blue">2</span>
              <span>Receipt &amp; Payment Branding</span>
            </div>
          </div>
          <div className="sheet-body" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="entry-grid">
              <div className="field mobile-span-2 col-span-2">
                <label className="label">UPI ID (Shows QR on unpaid bills)</label>
                <input className="input mono" placeholder="center@okaxis" value={form.upi_id} onChange={(e) => setForm({ ...form, upi_id: e.target.value })} />
              </div>
              <div className="field mobile-span-2 col-span-2">
                <label className="label">GSTIN (Optional)</label>
                <input className="input mono" value={form.gst_number} onChange={(e) => setForm({ ...form, gst_number: e.target.value.toUpperCase() })} />
              </div>
              <div className="field mobile-span-2 col-span-4">
                <label className="label">Receipt Footer Message</label>
                <input className="input" value={form.receipt_footer} onChange={(e) => setForm({ ...form, receipt_footer: e.target.value })} />
              </div>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                <Save size={15} /> {saving ? 'Saving...' : 'Save Settings'}
              </button>
            </div>
          </div>
        </div>
      </form>

      {user?.role === 'admin' && users.length > 0 && (
        <div className="sheet-card">
          <div className="sheet-head">
            <div className="sheet-head-title">Desk Operators</div>
          </div>
          <div className="table-wrap desktop-only">
            <table>
              <thead><tr><th>Name</th><th>Email</th><th>Role</th><th>Status</th><th style={{ textAlign: 'right' }}>Action</th></tr></thead>
              <tbody>
                {users.map((u) => (
                  <tr key={u.id}>
                    <td style={{ fontWeight: 600 }}>{u.name}</td>
                    <td className="mono">{u.email}</td>
                    <td><span className="badge badge-blue">{u.role}</span></td>
                    <td><span className={`badge ${u.is_active ? 'badge-sage' : 'badge-danger'}`}>{u.is_active ? 'Active' : 'Disabled'}</span></td>
                    <td style={{ textAlign: 'right' }}>
                      {u.id !== user.id && (
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => toggleUser(u)}>
                          {u.is_active ? 'Disable' : 'Activate'}
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="mobile-only">
            <div className="mobile-cards-list">
              {users.map((u) => (
                <div key={u.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700 }}>{u.name}</div>
                      <div className="mono" style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{u.email}</div>
                    </div>
                    <span className={`badge ${u.is_active ? 'badge-sage' : 'badge-danger'}`}>{u.is_active ? 'Active' : 'Disabled'}</span>
                  </div>
                  {u.id !== user.id && (
                    <div className="mobile-record-actions">
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => toggleUser(u)}>
                        {u.is_active ? 'Disable Account' : 'Activate Account'}
                      </button>
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
