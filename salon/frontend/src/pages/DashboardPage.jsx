import React, { useEffect, useState } from 'react'
import { Calendar, IndianRupee, Users, Scissors, ArrowRight, Lock, Receipt, MessageCircle } from 'lucide-react'
import { apiRequest, formatINR, todayISO } from '../api/client'
import { buildAppointmentReminderUrl } from '../contact'
import { useAuth } from '../context/AuthContext'

export default function DashboardPage({ onNavigate, onBillAppointment }) {
  const { salon, isExpired } = useAuth()
  const [data, setData] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await apiRequest(`/api/dashboard?date=${todayISO()}`)
      setData(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (!isExpired) load()
  }, [isExpired])

  const changeStatus = async (apptId, status) => {
    try {
      await apiRequest(`/api/appointments/${apptId}/status`, {
        method: 'PATCH',
        body: { status },
      })
      load()
    } catch (err) {
      setError(err.message)
    }
  }

  if (loading) {
    return <div className="card">Loading salon dashboard...</div>
  }

  if (error) {
    return <div className="alert-error">{error}</div>
  }

  const appts = data?.appointments || []
  const todayStats = data?.today_appointments || { total: 0, upcoming: 0, completed: 0, cancelled: 0 }
  const needsProfileSetup = !salon?.logo_url || !salon?.address || !salon?.opening_hours

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Salon Dashboard</h1>
          <p className="page-sub">Today&apos;s snapshot for {data?.date} — appointments &amp; daily sales.</p>
        </div>
        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <button type="button" className="btn btn-secondary" onClick={() => onNavigate('customers')}>
            <Users size={16} /> Customers
          </button>
          <button type="button" className="btn btn-primary" onClick={() => onNavigate('booking')}>
            <Calendar size={16} /> Open Calendar
          </button>
        </div>
      </div>

      {needsProfileSetup && (
        <div
          className="card"
          style={{
            marginBottom: 18,
            padding: '14px 18px',
            background: 'linear-gradient(90deg, #fffaf6 0%, #ffffff 100%)',
            borderColor: '#e9cfc6',
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 12,
            flexWrap: 'wrap',
          }}
        >
          <div style={{ fontSize: 13.5 }}>
            <strong>Personalize your salon workspace:</strong> Upload your salon logo and add address, GSTIN, or opening hours for receipts and your login portal.
          </div>
          <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('profile')}>
            Update Profile &amp; Logo
          </button>
        </div>
      )}

      <div className="grid-4" style={{ marginBottom: 22 }}>
        <div className="card kpi-card card-hover">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span className="kpi-label">Today&apos;s Sales</span>
            <span className="kpi-icon-badge sage"><IndianRupee size={16} /></span>
          </div>
          {data?.sales_unlocked ? (
            <>
              <div className="kpi-value">{formatINR(data.daily_paid_sales)}</div>
              <div className="kpi-sub">
                {data.daily_invoices} bill{data.daily_invoices === 1 ? '' : 's'} • Pending: {formatINR(data.daily_pending_sales)}
              </div>
            </>
          ) : (
            <>
              <div className="kpi-value" style={{ fontSize: 18, color: 'var(--ink-muted)', display: 'flex', alignItems: 'center', gap: 6 }}>
                <Lock size={16} /> Standard+
              </div>
              <div className="kpi-sub">
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ padding: 0, minHeight: 'auto', color: 'var(--accent)' }}
                  onClick={() => onNavigate('subscription')}
                >
                  Upgrade (₹749/mo)
                </button>
              </div>
            </>
          )}
        </div>

        <div className="card kpi-card card-hover">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span className="kpi-label">Appointments</span>
            <span className="kpi-icon-badge"><Calendar size={16} /></span>
          </div>
          <div className="kpi-value">{todayStats.total}</div>
          <div className="kpi-sub">
            {todayStats.upcoming} upcoming • {todayStats.completed} done
          </div>
        </div>

        <div className="card kpi-card card-hover">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span className="kpi-label">Customers</span>
            <span className="kpi-icon-badge gold"><Users size={16} /></span>
          </div>
          <div className="kpi-value">{data?.total_customers || 0}</div>
          <div className="kpi-sub">Salon client base</div>
        </div>

        <div className="card kpi-card card-hover">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span className="kpi-label">Services</span>
            <span className="kpi-icon-badge"><Scissors size={16} /></span>
          </div>
          <div className="kpi-value">{data?.active_services || 0}</div>
          <div className="kpi-sub">Haircut, facial &amp; grooming</div>
        </div>
      </div>

      <div className="grid-2">
        <div className="card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14 }}>
            <h3 style={{ margin: 0, fontSize: 17 }}>Today&apos;s Appointments</h3>
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => onNavigate('booking')}>
              Full Calendar <ArrowRight size={14} />
            </button>
          </div>

          {appts.length === 0 ? (
            <div style={{ padding: '24px 0', textAlign: 'center', color: 'var(--ink-muted)', fontSize: 14 }}>
              No appointments scheduled for today yet.
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {appts.map((a) => (
                <div
                  key={a.id}
                  style={{
                    border: '1px solid var(--border)',
                    borderRadius: 10,
                    padding: 12,
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    gap: 10,
                    flexWrap: 'wrap',
                  }}
                >
                  <div>
                    <div style={{ fontWeight: 700, fontSize: 14 }}>
                      <span className="tabular">{a.start_time} – {a.end_time}</span> • {a.customer_name}
                    </div>
                    <div style={{ fontSize: 12.5, color: 'var(--ink-muted)', marginTop: 3 }}>
                      {(a.services || []).map((s) => s.service_name).join(', ')}
                      {a.staff_name ? ` • Staff: ${a.staff_name}` : ''} • {formatINR(a.estimated_amount)}
                    </div>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                    <span
                      className={`badge ${
                        a.status === 'completed'
                          ? 'badge-sage'
                          : a.status === 'in_progress'
                          ? 'badge-amber'
                          : a.status === 'cancelled' || a.status === 'no_show'
                          ? 'badge-neutral'
                          : 'badge-rose'
                      }`}
                    >
                      {a.status.replace('_', ' ')}
                    </span>
                    {a.status !== 'cancelled' && a.status !== 'completed' && a.status !== 'no_show' && buildAppointmentReminderUrl(a, salon) && (
                      <a
                        href={buildAppointmentReminderUrl(a, salon)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="btn btn-whatsapp btn-sm"
                        title="Send Reminder on WhatsApp"
                        aria-label={`Send WhatsApp reminder to ${a.customer_name}`}
                      >
                        <MessageCircle size={13} />
                      </a>
                    )}
                    {a.status === 'scheduled' && (
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => changeStatus(a.id, 'in_progress')}>
                        Start
                      </button>
                    )}
                    {(a.status === 'scheduled' || a.status === 'in_progress') && (
                      <button type="button" className="btn btn-secondary btn-sm" onClick={() => changeStatus(a.id, 'completed')}>
                        Complete
                      </button>
                    )}
                    {data?.sales_unlocked && !a.invoice_id && a.status !== 'cancelled' && (
                      <button type="button" className="btn btn-primary btn-sm" onClick={() => onBillAppointment(a)}>
                        <Receipt size={13} /> Bill
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="card">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 14 }}>
            <h3 style={{ margin: 0, fontSize: 17 }}>Recent Invoices</h3>
            {data?.sales_unlocked && (
              <button type="button" className="btn btn-ghost btn-sm" onClick={() => onNavigate('billing')}>
                All Billing <ArrowRight size={14} />
              </button>
            )}
          </div>

          {!data?.sales_unlocked ? (
            <div style={{ padding: '26px 14px', textAlign: 'center', background: 'var(--surface-alt)', borderRadius: 10 }}>
              <Lock size={22} color="var(--accent)" />
              <div style={{ fontWeight: 700, marginTop: 8 }}>Billing & Daily Sales Locked on Basic</div>
              <p style={{ fontSize: 13, color: 'var(--ink-muted)', margin: '6px auto 14px', maxWidth: 320 }}>
                Upgrade to Standard (₹749/mo) to create invoices, track UPI/Cash/Card payments, and view daily & monthly sales reports.
              </p>
              <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('subscription')}>
                View Plans
              </button>
            </div>
          ) : (data?.recent_invoices || []).length === 0 ? (
            <div style={{ padding: '24px 0', textAlign: 'center', color: 'var(--ink-muted)', fontSize: 14 }}>
              No invoices created yet.
            </div>
          ) : (
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Invoice</th>
                    <th>Customer</th>
                    <th>Status</th>
                    <th style={{ textAlign: 'right' }}>Total</th>
                  </tr>
                </thead>
                <tbody>
                  {data.recent_invoices.map((inv) => (
                    <tr key={inv.id}>
                      <td className="tabular" style={{ fontWeight: 600 }}>{inv.invoice_number}</td>
                      <td>
                        <div>{inv.customer_name}</div>
                        <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{inv.invoice_date}</div>
                      </td>
                      <td>
                        <span className={`badge ${inv.payment_status === 'paid' ? 'badge-sage' : inv.payment_status === 'void' ? 'badge-danger' : 'badge-amber'}`}>
                          {inv.payment_status}
                        </span>
                      </td>
                      <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>
                        {formatINR(inv.total_amount)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
