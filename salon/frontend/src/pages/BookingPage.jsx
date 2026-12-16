import React, { useEffect, useMemo, useState } from 'react'
import { Calendar, Plus, ChevronLeft, ChevronRight, Clock, Receipt, Trash2, UserPlus, MessageCircle } from 'lucide-react'
import { apiRequest, formatINR, todayISO } from '../api/client'
import { buildAppointmentReminderUrl } from '../contact'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'

function addDays(iso, delta) {
  const [y, m, d] = iso.split('-').map(Number)
  const dt = new Date(y, m - 1, d + delta)
  return `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
}

function startOfWeekISO(iso) {
  const [y, m, d] = iso.split('-').map(Number)
  const dt = new Date(y, m - 1, d)
  const day = dt.getDay()
  const diff = day === 0 ? -6 : 1 - day // Monday start
  dt.setDate(dt.getDate() + diff)
  return `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
}

function buildMonthCells(anchorISO) {
  const [y, m] = anchorISO.split('-').map(Number)
  const first = new Date(y, m - 1, 1)
  const startDow = first.getDay() === 0 ? 6 : first.getDay() - 1
  const startDate = new Date(y, m - 1, 1 - startDow)
  const cells = []
  for (let i = 0; i < 42; i++) {
    const dt = new Date(startDate.getFullYear(), startDate.getMonth(), startDate.getDate() + i)
    const iso = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
    cells.push({
      iso,
      dayNum: dt.getDate(),
      inMonth: dt.getMonth() === m - 1,
    })
  }
  return cells
}

function formatDayShort(iso) {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y, m - 1, d).toLocaleDateString('en-IN', { weekday: 'short', day: 'numeric', month: 'short' })
}

export default function BookingPage({ onBillAppointment }) {
  const { salon, hasModule } = useAuth()
  const staffEnabled = hasModule('staff')
  const billingEnabled = hasModule('billing')

  const [view, setView] = useState('week')
  const [anchorDate, setAnchorDate] = useState(todayISO())
  const [appointments, setAppointments] = useState([])
  const [customers, setCustomers] = useState([])
  const [services, setServices] = useState([])
  const [staffList, setStaffList] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [showBookModal, setShowBookModal] = useState(false)
  const [editingAppt, setEditingAppt] = useState(null)
  const [selectedAppt, setSelectedAppt] = useState(null)
  const [modalError, setModalError] = useState('')
  const [saving, setSaving] = useState(false)

  const [quickCustMode, setQuickCustMode] = useState(false)
  const [quickCust, setQuickCust] = useState({ name: '', phone: '' })

  const [form, setForm] = useState({
    customer_id: '',
    staff_id: '',
    service_ids: [],
    appointment_date: todayISO(),
    start_time: '11:00',
    notes: '',
  })

  const range = useMemo(() => {
    if (view === 'day') {
      return { from: anchorDate, to: anchorDate }
    }
    if (view === 'week') {
      const start = startOfWeekISO(anchorDate)
      return { from: start, to: addDays(start, 6) }
    }
    const cells = buildMonthCells(anchorDate)
    return { from: cells[0].iso, to: cells[cells.length - 1].iso }
  }, [view, anchorDate])

  const loadMeta = async () => {
    try {
      const [cRes, sRes] = await Promise.all([
        apiRequest('/api/customers'),
        apiRequest('/api/services?active=1'),
      ])
      setCustomers(cRes.customers || [])
      setServices(sRes.services || [])
      if (staffEnabled) {
        const stRes = await apiRequest('/api/staff?active=1')
        setStaffList(stRes.staff || [])
      }
    } catch (err) {
      setError(err.message)
    }
  }

  const loadAppointments = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest(`/api/appointments?from=${range.from}&to=${range.to}`)
      setAppointments(res.appointments || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadMeta()
  }, [staffEnabled])

  useEffect(() => {
    loadAppointments()
  }, [range.from, range.to])

  const openNewBooking = (dateOverride) => {
    setEditingAppt(null)
    setModalError('')
    setQuickCustMode(false)
    setQuickCust({ name: '', phone: '' })
    setForm({
      customer_id: customers[0] ? String(customers[0].id) : '',
      staff_id: '',
      service_ids: services[0] ? [services[0].id] : [],
      appointment_date: dateOverride || anchorDate,
      start_time: '11:00',
      notes: '',
    })
    setShowBookModal(true)
  }

  const openEditBooking = (appt) => {
    setSelectedAppt(null)
    setEditingAppt(appt)
    setModalError('')
    setQuickCustMode(false)
    setForm({
      customer_id: String(appt.customer_id),
      staff_id: appt.staff_id ? String(appt.staff_id) : '',
      service_ids: (appt.services || []).map((s) => s.service_id),
      appointment_date: appt.appointment_date,
      start_time: appt.start_time,
      notes: appt.notes || '',
    })
    setShowBookModal(true)
  }

  const toggleService = (sid) => {
    setForm((prev) => {
      const exists = prev.service_ids.includes(sid)
      return {
        ...prev,
        service_ids: exists ? prev.service_ids.filter((id) => id !== sid) : [...prev.service_ids, sid],
      }
    })
  }

  const selectedTotals = useMemo(() => {
    const picked = services.filter((s) => form.service_ids.includes(s.id))
    return {
      duration: picked.reduce((sum, s) => sum + s.duration_min, 0),
      amount: picked.reduce((sum, s) => sum + s.price_inr, 0),
    }
  }, [services, form.service_ids])

  const saveBooking = async (e) => {
    e.preventDefault()
    setModalError('')
    setSaving(true)
    try {
      let custID = Number(form.customer_id)
      if (quickCustMode) {
        if (!quickCust.name.trim() || !quickCust.phone.trim()) {
          throw new Error('Customer name and phone are required')
        }
        const createdCust = await apiRequest('/api/customers', {
          method: 'POST',
          body: { name: quickCust.name.trim(), phone: quickCust.phone.trim() },
        })
        custID = createdCust.id
        setCustomers((prev) => [...prev, createdCust])
      }
      if (!custID) throw new Error('Please select or add a customer')
      if (form.service_ids.length === 0) throw new Error('Select at least one service')

      const payload = {
        customer_id: custID,
        staff_id: form.staff_id ? Number(form.staff_id) : null,
        service_ids: form.service_ids,
        appointment_date: form.appointment_date,
        start_time: form.start_time,
        notes: form.notes,
      }

      if (editingAppt) {
        await apiRequest(`/api/appointments/${editingAppt.id}`, { method: 'PUT', body: payload })
      } else {
        await apiRequest('/api/appointments', { method: 'POST', body: payload })
      }

      setShowBookModal(false)
      loadAppointments()
    } catch (err) {
      setModalError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const updateApptStatus = async (id, status) => {
    try {
      const updated = await apiRequest(`/api/appointments/${id}/status`, {
        method: 'PATCH',
        body: { status },
      })
      setSelectedAppt(updated)
      loadAppointments()
    } catch (err) {
      setError(err.message)
    }
  }

  const deleteAppt = async (id) => {
    try {
      await apiRequest(`/api/appointments/${id}`, { method: 'DELETE' })
      setSelectedAppt(null)
      loadAppointments()
    } catch (err) {
      setModalError(err.message)
    }
  }

  const shiftAnchor = (dir) => {
    if (view === 'day') setAnchorDate(addDays(anchorDate, dir))
    else if (view === 'week') setAnchorDate(addDays(anchorDate, dir * 7))
    else {
      const [y, m] = anchorDate.split('-').map(Number)
      const dt = new Date(y, m - 1 + dir, 1)
      setAnchorDate(`${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-01`)
    }
  }

  const apptsByDate = useMemo(() => {
    const map = {}
    for (const a of appointments) {
      if (!map[a.appointment_date]) map[a.appointment_date] = []
      map[a.appointment_date].push(a)
    }
    return map
  }, [appointments])

  const weekDays = useMemo(() => {
    const start = startOfWeekISO(anchorDate)
    return Array.from({ length: 7 }, (_, i) => addDays(start, i))
  }, [anchorDate])

  const monthCells = useMemo(() => buildMonthCells(anchorDate), [anchorDate])
  const today = todayISO()

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Appointment Calendar</h1>
          <p className="page-sub">Schedule Haircut, Facial & Grooming visits and track chair status.</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={() => openNewBooking()}>
          <Plus size={16} /> Book Appointment
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="card" style={{ marginBottom: 18, padding: 14, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => shiftAnchor(-1)}>
            <ChevronLeft size={16} />
          </button>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => setAnchorDate(today)}>
            Today
          </button>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => shiftAnchor(1)}>
            <ChevronRight size={16} />
          </button>
          <span style={{ fontWeight: 700, marginLeft: 8, fontSize: 15 }}>
            {view === 'month'
              ? new Date(Number(anchorDate.slice(0, 4)), Number(anchorDate.slice(5, 7)) - 1, 1).toLocaleDateString('en-IN', {
                  month: 'long',
                  year: 'numeric',
                })
              : view === 'week'
              ? `${formatDayShort(weekDays[0])} – ${formatDayShort(weekDays[6])}`
              : formatDayShort(anchorDate)}
          </span>
        </div>

        <div className="tabs">
          <button type="button" className={`tab-btn ${view === 'day' ? 'active' : ''}`} onClick={() => setView('day')}>
            Day
          </button>
          <button type="button" className={`tab-btn ${view === 'week' ? 'active' : ''}`} onClick={() => setView('week')}>
            Week
          </button>
          <button type="button" className={`tab-btn ${view === 'month' ? 'active' : ''}`} onClick={() => setView('month')}>
            Month
          </button>
        </div>
      </div>

      {loading ? (
        <div className="card">Loading calendar...</div>
      ) : view === 'week' ? (
        <div className="week-grid">
          {weekDays.map((iso) => {
            const list = apptsByDate[iso] || []
            return (
              <div key={iso} className={`day-col ${iso === today ? 'today' : ''}`}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', borderBottom: '1px solid var(--border)', paddingBottom: 6 }}>
                  <strong style={{ fontSize: 12.5, color: iso === today ? 'var(--accent)' : 'var(--ink)' }}>
                    {formatDayShort(iso)}
                  </strong>
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    style={{ padding: '2px 6px' }}
                    title="Book on this date"
                    onClick={() => openNewBooking(iso)}
                  >
                    <Plus size={14} />
                  </button>
                </div>
                {list.length === 0 ? (
                  <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 8 }}>No bookings</div>
                ) : (
                  list.map((a) => (
                    <div key={a.id} className={`appt-chip ${a.status}`} onClick={() => setSelectedAppt(a)}>
                      <div className="tabular" style={{ fontWeight: 700, fontSize: 12 }}>
                        {a.start_time} – {a.end_time}
                      </div>
                      <div style={{ fontWeight: 600, marginTop: 2 }}>{a.customer_name}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--ink-muted)', marginTop: 2 }}>
                        {(a.services || []).map((s) => s.service_name).join(', ')}
                      </div>
                      {a.staff_name && <div style={{ fontSize: 11, color: 'var(--ink-muted)', marginTop: 2 }}>Stylist: {a.staff_name}</div>}
                    </div>
                  ))
                )}
              </div>
            )
          })}
        </div>
      ) : view === 'month' ? (
        <div className="card" style={{ padding: 14 }}>
          <div className="month-scroll">
            <div className="month-grid" style={{ marginBottom: 6 }}>
              {['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((d) => (
                <div key={d} style={{ fontSize: 12, fontWeight: 700, color: 'var(--ink-muted)', textAlign: 'center', paddingBottom: 4 }}>
                  {d}
                </div>
              ))}
            </div>
            <div className="month-grid">
              {monthCells.map((cell) => {
                const list = apptsByDate[cell.iso] || []
                return (
                  <div
                    key={cell.iso}
                    className={`month-cell ${!cell.inMonth ? 'muted' : ''} ${cell.iso === today ? 'today' : ''}`}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <span className="tabular" style={{ fontSize: 12, fontWeight: 700 }}>{cell.dayNum}</span>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ padding: 2, minHeight: 'auto' }}
                        onClick={() => openNewBooking(cell.iso)}
                      >
                        <Plus size={12} />
                      </button>
                    </div>
                    {list.slice(0, 3).map((a) => (
                      <div
                        key={a.id}
                        className={`appt-chip ${a.status}`}
                        style={{ padding: '3px 6px', fontSize: 11 }}
                        onClick={() => setSelectedAppt(a)}
                      >
                        <span className="tabular">{a.start_time}</span> {a.customer_name}
                      </div>
                    ))}
                    {list.length > 3 && (
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ fontSize: 11, padding: 2, minHeight: 'auto' }}
                        onClick={() => {
                          setAnchorDate(cell.iso)
                          setView('day')
                        }}
                      >
                        +{list.length - 3} more
                      </button>
                    )}
                  </div>
                )
              })}
            </div>
          </div>
        </div>
      ) : (
        <div className="card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14 }}>
            <h3 style={{ margin: 0 }}>{formatDayShort(anchorDate)}</h3>
            <button type="button" className="btn btn-secondary btn-sm" onClick={() => openNewBooking(anchorDate)}>
              <Plus size={14} /> Add Slot
            </button>
          </div>
          {(apptsByDate[anchorDate] || []).length === 0 ? (
            <div style={{ padding: '28px 0', textAlign: 'center', color: 'var(--ink-muted)' }}>
              No appointments booked on {anchorDate}.
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Time</th>
                    <th>Customer</th>
                    <th>Services</th>
                    <th>Staff</th>
                    <th>Amount</th>
                    <th>Status</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {(apptsByDate[anchorDate] || []).map((a) => (
                    <tr key={a.id}>
                      <td className="tabular" style={{ fontWeight: 700 }}>{a.start_time} – {a.end_time}</td>
                      <td>
                        <div style={{ fontWeight: 600 }}>{a.customer_name}</div>
                        <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{a.customer_phone}</div>
                      </td>
                      <td>{(a.services || []).map((s) => s.service_name).join(', ')}</td>
                      <td>{a.staff_name || '—'}</td>
                      <td className="tabular" style={{ fontWeight: 600 }}>{formatINR(a.estimated_amount)}</td>
                      <td>
                        <span className={`badge ${a.status === 'completed' ? 'badge-sage' : a.status === 'in_progress' ? 'badge-amber' : 'badge-rose'}`}>
                          {a.status.replace('_', ' ')}
                        </span>
                      </td>
                      <td>
                        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                          {a.status !== 'cancelled' && buildAppointmentReminderUrl(a, salon) && (
                            <a
                              href={buildAppointmentReminderUrl(a, salon)}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="btn btn-whatsapp btn-sm"
                              title="Send Reminder on WhatsApp"
                            >
                              <MessageCircle size={13} /> Remind
                            </a>
                          )}
                          <button type="button" className="btn btn-secondary btn-sm" onClick={() => setSelectedAppt(a)}>
                            Manage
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
      )}

      {showBookModal && (
        <Modal
          title={editingAppt ? 'Edit Appointment' : 'Book Appointment'}
          subtitle="Select customer, services, date & time slot."
          wide
          onClose={() => setShowBookModal(false)}
        >
          {modalError && <div className="alert-error">{modalError}</div>}
          <form onSubmit={saveBooking}>
            <div className="field">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <label>Customer *</label>
                {!editingAppt && (
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() => setQuickCustMode((v) => !v)}
                  >
                    <UserPlus size={14} /> {quickCustMode ? 'Pick Existing Customer' : 'Quick Add Walk-In'}
                  </button>
                )}
              </div>

              {quickCustMode ? (
                <div className="grid-2" style={{ gap: 10 }}>
                  <input
                    className="input"
                    placeholder="Customer full name"
                    value={quickCust.name}
                    onChange={(e) => setQuickCust({ ...quickCust, name: e.target.value })}
                    required
                  />
                  <input
                    className="input"
                    placeholder="Phone (+91...)"
                    value={quickCust.phone}
                    onChange={(e) => setQuickCust({ ...quickCust, phone: e.target.value })}
                    required
                  />
                </div>
              ) : (
                <select
                  className="select"
                  value={form.customer_id}
                  onChange={(e) => setForm({ ...form, customer_id: e.target.value })}
                  required
                >
                  <option value="">Select customer...</option>
                  {customers.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} ({c.phone})
                    </option>
                  ))}
                </select>
              )}
            </div>

            <div className="grid-3" style={{ gap: 12 }}>
              <div className="field">
                <label>Date *</label>
                <input
                  type="date"
                  className="input"
                  value={form.appointment_date}
                  onChange={(e) => setForm({ ...form, appointment_date: e.target.value })}
                  required
                />
              </div>
              <div className="field">
                <label>Start Time *</label>
                <input
                  type="time"
                  className="input"
                  value={form.start_time}
                  onChange={(e) => setForm({ ...form, start_time: e.target.value })}
                  required
                />
              </div>
              <div className="field">
                <label>Staff {staffEnabled ? '(Optional)' : '(Premium)'}</label>
                {staffEnabled ? (
                  <select
                    className="select"
                    value={form.staff_id}
                    onChange={(e) => setForm({ ...form, staff_id: e.target.value })}
                  >
                    <option value="">Any available stylist</option>
                    {staffList.map((st) => (
                      <option key={st.id} value={st.id}>
                        {st.name} ({st.role})
                      </option>
                    ))}
                  </select>
                ) : (
                  <div className="input" style={{ background: 'var(--surface-alt)', color: 'var(--ink-muted)', fontSize: 12.5 }}>
                    Premium plan feature
                  </div>
                )}
              </div>
            </div>

            <div className="field">
              <label>Services (Haircut / Facial / Grooming) *</label>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))', gap: 8, maxHeight: 200, overflowY: 'auto', padding: 4 }}>
                {services.map((s) => {
                  const checked = form.service_ids.includes(s.id)
                  return (
                    <label
                      key={s.id}
                      style={{
                        display: 'flex',
                        alignItems: 'flex-start',
                        gap: 8,
                        border: `1px solid ${checked ? 'var(--accent)' : 'var(--border)'}`,
                        background: checked ? 'var(--accent-soft)' : '#fff',
                        borderRadius: 9,
                        padding: '8px 10px',
                        cursor: 'pointer',
                        fontWeight: 500,
                      }}
                    >
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={() => toggleService(s.id)}
                        style={{ marginTop: 3 }}
                      />
                      <div style={{ fontSize: 13 }}>
                        <div style={{ fontWeight: 700 }}>{s.name}</div>
                        <div style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                          {s.category} • {s.duration_min}m • {formatINR(s.price_inr)}
                        </div>
                      </div>
                    </label>
                  )
                })}
              </div>
            </div>

            <div className="field">
              <label>Notes</label>
              <input
                className="input"
                placeholder="Style preferences, allergy notes..."
                value={form.notes}
                onChange={(e) => setForm({ ...form, notes: e.target.value })}
              />
            </div>

            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', background: 'var(--surface-alt)', padding: '10px 14px', borderRadius: 9, marginBottom: 16 }}>
              <span style={{ fontSize: 13.5, display: 'flex', alignItems: 'center', gap: 6 }}>
                <Clock size={15} /> Total Duration: <strong>{selectedTotals.duration} mins</strong>
              </span>
              <span className="tabular" style={{ fontSize: 15, fontWeight: 700 }}>
                Estimated: {formatINR(selectedTotals.amount)}
              </span>
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowBookModal(false)}>
                Cancel
              </button>
              <button type="submit" className="btn btn-primary" disabled={saving}>
                {saving ? 'Saving...' : editingAppt ? 'Save Changes' : 'Confirm Booking'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {selectedAppt && (
        <Modal
          title={`${selectedAppt.customer_name} • ${selectedAppt.appointment_date}`}
          subtitle={`${selectedAppt.start_time} – ${selectedAppt.end_time} (${selectedAppt.total_duration_min} mins)`}
          onClose={() => setSelectedAppt(null)}
        >
          {modalError && <div className="alert-error">{modalError}</div>}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginBottom: 16 }}>
            <div>
              <strong>Phone:</strong> {selectedAppt.customer_phone}
            </div>
            {selectedAppt.staff_name && (
              <div>
                <strong>Assigned Staff:</strong> {selectedAppt.staff_name}
              </div>
            )}
            <div>
              <strong>Services:</strong>{' '}
              {(selectedAppt.services || []).map((s) => `${s.service_name} (${formatINR(s.price_inr)})`).join(', ')}
            </div>
            <div>
              <strong>Estimated Total:</strong> <span className="tabular">{formatINR(selectedAppt.estimated_amount)}</span>
            </div>
            {selectedAppt.notes && (
              <div>
                <strong>Notes:</strong> {selectedAppt.notes}
              </div>
            )}
          </div>

          <div className="field">
            <label>Update Appointment Status</label>
            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
              {['scheduled', 'in_progress', 'completed', 'cancelled', 'no_show'].map((st) => (
                <button
                  key={st}
                  type="button"
                  className={`btn btn-sm ${selectedAppt.status === st ? 'btn-primary' : 'btn-secondary'}`}
                  onClick={() => updateApptStatus(selectedAppt.id, st)}
                >
                  {st.replace('_', ' ')}
                </button>
              ))}
            </div>
          </div>

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 18, paddingTop: 14, borderTop: '1px solid var(--border)', flexWrap: 'wrap', gap: 10 }}>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <button type="button" className="btn btn-secondary btn-sm" onClick={() => openEditBooking(selectedAppt)}>
                Edit Slot
              </button>
              {!selectedAppt.invoice_id && (
                <button type="button" className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} onClick={() => deleteAppt(selectedAppt.id)}>
                  <Trash2 size={14} /> Delete
                </button>
              )}
            </div>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
              {selectedAppt.status !== 'cancelled' && buildAppointmentReminderUrl(selectedAppt, salon) && (
                <a
                  href={buildAppointmentReminderUrl(selectedAppt, salon)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp btn-sm"
                >
                  <MessageCircle size={14} /> Send Reminder on WhatsApp
                </a>
              )}
              {billingEnabled && !selectedAppt.invoice_id && selectedAppt.status !== 'cancelled' && (
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={() => {
                    const a = selectedAppt
                    setSelectedAppt(null)
                    onBillAppointment(a)
                  }}
                >
                  <Receipt size={14} /> Create Invoice
                </button>
              )}
              {selectedAppt.invoice_id && (
                <span className="badge badge-sage">Invoice #{selectedAppt.invoice_id} ({selectedAppt.invoice_status})</span>
              )}
            </div>
          </div>
        </Modal>
      )}
    </div>
  )
}
