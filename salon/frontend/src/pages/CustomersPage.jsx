import React, { useEffect, useState } from 'react'
import { Plus, Search, Phone, Mail, History, Pencil } from 'lucide-react'
import { apiRequest, formatINR } from '../api/client'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'

export default function CustomersPage() {
  const { hasModule } = useAuth()
  const billingEnabled = hasModule('billing')

  const [customers, setCustomers] = useState([])
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState(null)
  const [form, setForm] = useState({ name: '', phone: '', email: '', gender: '', notes: '' })
  const [saving, setSaving] = useState(false)

  const [historyData, setHistoryData] = useState(null)
  const [historyLoading, setHistoryLoading] = useState(false)

  const load = async (q = query) => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest(`/api/customers?q=${encodeURIComponent(q)}`)
      setCustomers(res.customers || [])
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
    setForm({ name: '', phone: '', email: '', gender: '', notes: '' })
    setShowForm(true)
  }

  const openEdit = (c) => {
    setEditing(c)
    setForm({
      name: c.name,
      phone: c.phone,
      email: c.email || '',
      gender: c.gender || '',
      notes: c.notes || '',
    })
    setShowForm(true)
  }

  const saveCustomer = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      if (editing) {
        await apiRequest(`/api/customers/${editing.id}`, { method: 'PUT', body: form })
      } else {
        await apiRequest('/api/customers', { method: 'POST', body: form })
      }
      setShowForm(false)
      load(query)
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const openHistory = async (id) => {
    setHistoryLoading(true)
    try {
      const res = await apiRequest(`/api/customers/${id}`)
      setHistoryData(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setHistoryLoading(false)
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Customers</h1>
          <p className="page-sub">Contact directory, preferences, and complete visit history.</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={openAdd}>
          <Plus size={16} /> Add Customer
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="card" style={{ marginBottom: 18, padding: 14 }}>
        <div style={{ position: 'relative', maxWidth: 400 }}>
          <Search size={16} style={{ position: 'absolute', left: 12, top: 11, color: 'var(--ink-muted)' }} />
          <input
            className="input"
            style={{ paddingLeft: 36 }}
            placeholder="Search by name, phone, or email..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </div>
      </div>

      <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
        {loading ? (
          <div style={{ padding: 24 }}>Loading customers...</div>
        ) : customers.length === 0 ? (
          <div style={{ padding: 36, textAlign: 'center', color: 'var(--ink-muted)' }}>
            No customers found. Add your first customer to start booking.
          </div>
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Customer</th>
                  <th>Contact</th>
                  <th>Visits</th>
                  {billingEnabled && <th>Total Spend</th>}
                  <th>Last Visit</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {customers.map((c) => (
                  <tr key={c.id}>
                    <td>
                      <div style={{ fontWeight: 700 }}>{c.name}</div>
                      {c.notes && <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{c.notes}</div>}
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontSize: 13 }}>
                        <Phone size={13} color="var(--ink-muted)" /> {c.phone}
                      </div>
                      {c.email && (
                        <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontSize: 12, color: 'var(--ink-muted)' }}>
                          <Mail size={12} /> {c.email}
                        </div>
                      )}
                    </td>
                    <td className="tabular" style={{ fontWeight: 600 }}>{c.total_visits}</td>
                    {billingEnabled && <td className="tabular" style={{ fontWeight: 600 }}>{formatINR(c.total_spent)}</td>}
                    <td className="tabular" style={{ color: 'var(--ink-muted)' }}>{c.last_visit || '—'}</td>
                    <td>
                      <div style={{ display: 'flex', gap: 6 }}>
                        <button type="button" className="btn btn-secondary btn-sm" onClick={() => openHistory(c.id)}>
                          <History size={13} /> History
                        </button>
                        <button type="button" className="btn btn-ghost btn-sm" onClick={() => openEdit(c)}>
                          <Pencil size={13} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {showForm && (
        <Modal title={editing ? 'Edit Customer' : 'Add Customer'} onClose={() => setShowForm(false)}>
          <form onSubmit={saveCustomer}>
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
            <div className="field">
              <label>Gender</label>
              <select className="select" value={form.gender} onChange={(e) => setForm({ ...form, gender: e.target.value })}>
                <option value="">Prefer not to specify</option>
                <option value="Female">Female</option>
                <option value="Male">Male</option>
                <option value="Other">Other</option>
              </select>
            </div>
            <div className="field">
              <label>Service Preferences / Notes</label>
              <textarea className="textarea" rows={3} value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowForm(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? 'Saving...' : 'Save Customer'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {(historyLoading || historyData) && (
        <Modal
          title={historyData ? `${historyData.customer.name} — History` : 'Loading History...'}
          subtitle={historyData ? `${historyData.customer.phone} ${historyData.customer.email ? '• ' + historyData.customer.email : ''}` : ''}
          wide
          onClose={() => setHistoryData(null)}
        >
          {historyLoading ? (
            <div>Loading customer visit history...</div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
              {historyData.customer.notes && (
                <div style={{ background: 'var(--surface-alt)', padding: 12, borderRadius: 9, fontSize: 13.5 }}>
                  <strong>Notes:</strong> {historyData.customer.notes}
                </div>
              )}

              <div>
                <h4 style={{ margin: '0 0 8px' }}>Appointment History ({historyData.appointments.length})</h4>
                {historyData.appointments.length === 0 ? (
                  <div style={{ fontSize: 13.5, color: 'var(--ink-muted)' }}>No appointments yet.</div>
                ) : (
                  <div className="table-wrap">
                    <table>
                      <thead>
                        <tr>
                          <th>Date &amp; Time</th>
                          <th>Services</th>
                          <th>Staff</th>
                          <th>Status</th>
                          <th style={{ textAlign: 'right' }}>Amount</th>
                        </tr>
                      </thead>
                      <tbody>
                        {historyData.appointments.map((a) => (
                          <tr key={a.id}>
                            <td className="tabular">{a.appointment_date} • {a.start_time}</td>
                            <td>{(a.services || []).map((s) => s.service_name).join(', ')}</td>
                            <td>{a.staff_name || '—'}</td>
                            <td><span className="badge badge-neutral">{a.status.replace('_', ' ')}</span></td>
                            <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(a.estimated_amount)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>

              {billingEnabled && (
                <div>
                  <h4 style={{ margin: '0 0 8px' }}>Billing History ({historyData.invoices.length})</h4>
                  {historyData.invoices.length === 0 ? (
                    <div style={{ fontSize: 13.5, color: 'var(--ink-muted)' }}>No invoices yet.</div>
                  ) : (
                    <div className="table-wrap">
                      <table>
                        <thead>
                          <tr>
                            <th>Invoice #</th>
                            <th>Date</th>
                            <th>Payment</th>
                            <th style={{ textAlign: 'right' }}>Total</th>
                            <th style={{ textAlign: 'right' }}>Paid</th>
                          </tr>
                        </thead>
                        <tbody>
                          {historyData.invoices.map((inv) => (
                            <tr key={inv.id}>
                              <td className="tabular" style={{ fontWeight: 600 }}>{inv.invoice_number}</td>
                              <td className="tabular">{inv.invoice_date}</td>
                              <td><span className={`badge ${inv.payment_status === 'paid' ? 'badge-sage' : 'badge-amber'}`}>{inv.payment_status}</span></td>
                              <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(inv.total_amount)}</td>
                              <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(inv.paid_amount)}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              )}
            </div>
          )}
        </Modal>
      )}
    </div>
  )
}
