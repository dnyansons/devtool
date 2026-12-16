import React, { useEffect, useState } from 'react'
import { Download } from 'lucide-react'
import { apiRequest, formatINR, getToken, todayISO } from '../api/client'

function daysAgoISO(n) {
  const d = new Date()
  d.setDate(d.getDate() - n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export default function ReportsPage() {
  const [tab, setTab] = useState('daily')
  const [from, setFrom] = useState(daysAgoISO(13))
  const [to, setTo] = useState(todayISO())
  const [year, setYear] = useState(new Date().getFullYear())

  const [daily, setDaily] = useState(null)
  const [monthly, setMonthly] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    setLoading(true)
    setError('')
    const url = tab === 'daily' ? `/api/reports/daily?from=${from}&to=${to}` : `/api/reports/monthly?year=${year}`
    apiRequest(url)
      .then((res) => {
        if (tab === 'daily') setDaily(res)
        else setMonthly(res)
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [tab, from, to, year])

  const exportCSV = async () => {
    const url =
      tab === 'daily'
        ? `/api/reports/daily?from=${from}&to=${to}&format=csv`
        : `/api/reports/monthly?year=${year}&format=csv`
    const res = await fetch(url, {
      headers: { Authorization: `Bearer ${getToken()}` },
    })
    if (!res.ok) return
    const blob = await res.blob()
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = tab === 'daily' ? `daily-sales-${from}-to-${to}.csv` : `monthly-sales-${year}.csv`
    a.click()
    URL.revokeObjectURL(a.href)
  }

  const activeData = tab === 'daily' ? daily : monthly
  const summary = activeData?.summary || { appointments: 0, invoices: 0, billed_inr: 0, paid_inr: 0, pending_inr: 0 }
  const series = tab === 'daily' ? activeData?.days || [] : activeData?.months || []
  const maxPaid = Math.max(1, ...series.map((r) => r.paid_inr || 0))

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Sales Reports</h1>
          <p className="page-sub">Daily and monthly revenue trends, top services, and payment breakdown.</p>
        </div>
        <button type="button" className="btn btn-secondary" onClick={exportCSV}>
          <Download size={15} /> Export CSV
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 18, flexWrap: 'wrap', gap: 12 }}>
        <div className="tabs">
          <button type="button" className={`tab-btn ${tab === 'daily' ? 'active' : ''}`} onClick={() => setTab('daily')}>
            Daily Sales
          </button>
          <button type="button" className={`tab-btn ${tab === 'monthly' ? 'active' : ''}`} onClick={() => setTab('monthly')}>
            Monthly Sales
          </button>
        </div>

        {tab === 'daily' ? (
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <input type="date" className="input" style={{ width: 'auto' }} value={from} onChange={(e) => setFrom(e.target.value)} />
            <span style={{ color: 'var(--ink-muted)' }}>to</span>
            <input type="date" className="input" style={{ width: 'auto' }} value={to} onChange={(e) => setTo(e.target.value)} />
          </div>
        ) : (
          <select className="select" style={{ width: 130 }} value={year} onChange={(e) => setYear(Number(e.target.value))}>
            {[year - 1, year, year + 1].map((y) => (
              <option key={y} value={y}>{y}</option>
            ))}
          </select>
        )}
      </div>

      {loading ? (
        <div className="card">Loading report...</div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <div className="grid-4">
            <div className="card">
              <div className="kpi-label">Paid Revenue</div>
              <div className="kpi-value" style={{ color: 'var(--sage)' }}>{formatINR(summary.paid_inr)}</div>
            </div>
            <div className="card">
              <div className="kpi-label">Total Billed</div>
              <div className="kpi-value">{formatINR(summary.billed_inr)}</div>
            </div>
            <div className="card">
              <div className="kpi-label">Pending Due</div>
              <div className="kpi-value" style={{ color: 'var(--amber)' }}>{formatINR(summary.pending_inr)}</div>
            </div>
            <div className="card">
              <div className="kpi-label">Bookings / Bills</div>
              <div className="kpi-value">{summary.appointments} / {summary.invoices}</div>
            </div>
          </div>

          <div className="card">
            <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>
              {tab === 'daily' ? 'Daily Paid Sales Trend' : `Monthly Paid Sales (${year})`}
            </h3>
            <div className="chart-scroll">
              <div className="chart-bars">
                {series.map((row, idx) => {
                  const pct = Math.round(((row.paid_inr || 0) / maxPaid) * 100)
                  const label = tab === 'daily' ? row.date.slice(5) : row.month_label.slice(0, 3)
                  return (
                    <div key={idx} className="chart-bar-col" title={`${label}: ${formatINR(row.paid_inr)}`}>
                      <div className="chart-bar" style={{ height: `${Math.max(pct, row.paid_inr > 0 ? 6 : 2)}%`, opacity: row.paid_inr > 0 ? 1 : 0.18 }} />
                      <span className="chart-bar-label">{label}</span>
                    </div>
                  )
                })}
              </div>
            </div>
          </div>

          <div className="grid-2">
            <div className="card">
              <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Top Services</h3>
              {(activeData?.top_services || []).length === 0 ? (
                <div style={{ color: 'var(--ink-muted)', fontSize: 13.5 }}>No service revenue in this period.</div>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Service</th>
                        <th style={{ textAlign: 'right' }}>Qty</th>
                        <th style={{ textAlign: 'right' }}>Revenue</th>
                      </tr>
                    </thead>
                    <tbody>
                      {activeData.top_services.map((s, i) => (
                        <tr key={i}>
                          <td style={{ fontWeight: 600 }}>{s.name}</td>
                          <td className="tabular" style={{ textAlign: 'right' }}>{s.qty}</td>
                          <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>{formatINR(s.revenue_inr)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>

            <div className="card">
              <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Payment Method Split</h3>
              {(activeData?.payment_methods || []).length === 0 ? (
                <div style={{ color: 'var(--ink-muted)', fontSize: 13.5 }}>No payments recorded in this period.</div>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Method</th>
                        <th style={{ textAlign: 'right' }}>Invoices</th>
                        <th style={{ textAlign: 'right' }}>Paid</th>
                      </tr>
                    </thead>
                    <tbody>
                      {activeData.payment_methods.map((pm, i) => (
                        <tr key={i}>
                          <td style={{ textTransform: 'uppercase', fontWeight: 700 }}>{pm.method}</td>
                          <td className="tabular" style={{ textAlign: 'right' }}>{pm.invoices}</td>
                          <td className="tabular" style={{ textAlign: 'right', fontWeight: 600 }}>{formatINR(pm.paid_inr)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>

          {tab === 'monthly' && activeData?.staff_unlocked && (activeData?.staff_summary || []).length > 0 && (
            <div className="card">
              <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Staff Revenue &amp; Commissions ({year})</h3>
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Staff</th>
                      <th style={{ textAlign: 'right' }}>Paid Sales</th>
                      <th style={{ textAlign: 'right' }}>Commission Earned</th>
                    </tr>
                  </thead>
                  <tbody>
                    {activeData.staff_summary.map((st, i) => (
                      <tr key={i}>
                        <td style={{ fontWeight: 600 }}>{st.staff_name}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(st.sales_inr)}</td>
                        <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(st.commission_inr)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}

          <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
            <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
              {tab === 'daily' ? 'Daily Breakdown' : 'Monthly Breakdown'}
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>{tab === 'daily' ? 'Date' : 'Month'}</th>
                    <th style={{ textAlign: 'right' }}>Appointments</th>
                    <th style={{ textAlign: 'right' }}>Invoices</th>
                    <th style={{ textAlign: 'right' }}>Billed</th>
                    <th style={{ textAlign: 'right' }}>Paid</th>
                    <th style={{ textAlign: 'right' }}>Pending</th>
                    {tab === 'monthly' && <th style={{ textAlign: 'right' }}>Avg Ticket</th>}
                  </tr>
                </thead>
                <tbody>
                  {series.map((r, i) => (
                    <tr key={i}>
                      <td className="tabular" style={{ fontWeight: 600 }}>{tab === 'daily' ? r.date : r.month_label}</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{r.appointments}</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{r.invoices}</td>
                      <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(r.billed_inr)}</td>
                      <td className="tabular" style={{ textAlign: 'right', fontWeight: 600, color: 'var(--sage)' }}>{formatINR(r.paid_inr)}</td>
                      <td className="tabular" style={{ textAlign: 'right', color: r.pending_inr > 0 ? 'var(--amber)' : 'var(--ink-muted)' }}>{formatINR(r.pending_inr)}</td>
                      {tab === 'monthly' && <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(r.avg_ticket_inr)}</td>}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
