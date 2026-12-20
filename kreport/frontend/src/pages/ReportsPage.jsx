import React, { useEffect, useState } from 'react'
import { Download, Printer, Search } from 'lucide-react'
import { apiRequest, daysAgoISO, formatAadhaar, formatINR, getToken, todayISO } from '../api/client'

export default function ReportsPage() {
  const [tab, setTab] = useState('entries') // entries | daily | monthly
  const [from, setFrom] = useState(daysAgoISO(29))
  const [to, setTo] = useState(todayISO())
  const [year, setYear] = useState(new Date().getFullYear())
  const [status, setStatus] = useState('')
  const [query, setQuery] = useState('')

  const [entryRep, setEntryRep] = useState(null)
  const [summaryRep, setSummaryRep] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      if (tab === 'entries') {
        const qs = new URLSearchParams({ from, to })
        if (status) qs.set('status', status)
        if (query.trim()) qs.set('q', query.trim())
        const res = await apiRequest(`/api/reports/entries?${qs.toString()}`)
        setEntryRep(res)
      } else {
        const url =
          tab === 'daily'
            ? `/api/reports/summary?mode=daily&from=${from}&to=${to}`
            : `/api/reports/summary?mode=monthly&year=${year}`
        const res = await apiRequest(url)
        setSummaryRep(res)
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(load, 150)
    return () => clearTimeout(t)
  }, [tab, from, to, year, status, query])

  const exportCSV = async () => {
    let url = ''
    let filename = ''
    if (tab === 'entries') {
      const qs = new URLSearchParams({ from, to, format: 'csv' })
      if (status) qs.set('status', status)
      if (query.trim()) qs.set('q', query.trim())
      url = `/api/reports/entries?${qs.toString()}`
      filename = `kreport-entries-${from}-to-${to}.csv`
    } else if (tab === 'daily') {
      url = `/api/reports/summary?mode=daily&from=${from}&to=${to}&format=csv`
      filename = `kreport-daily-${from}-to-${to}.csv`
    } else {
      url = `/api/reports/summary?mode=monthly&year=${year}&format=csv`
      filename = `kreport-monthly-${year}.csv`
    }

    const res = await fetch(url, { headers: { Authorization: `Bearer ${getToken()}` } })
    if (!res.ok) return
    const blob = await res.blob()
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = filename
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }

  const series = summaryRep?.series || []
  const maxBilled = Math.max(1, ...series.map((s) => s.billed_inr || 0))
  const finSum = summaryRep?.summary || {}
  const entSum = entryRep?.summary || {}

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Reports</h1>
          <p className="page-sub">Client entry register, daily &amp; monthly revenue, and CSV exports.</p>
        </div>
        <div className="no-print" style={{ display: 'flex', gap: 8 }}>
          <button type="button" className="btn btn-secondary btn-sm" onClick={() => window.print()}>
            <Printer size={14} /> Print
          </button>
          <button type="button" className="btn btn-primary btn-sm" onClick={exportCSV}>
            <Download size={14} /> Export CSV
          </button>
        </div>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="sheet-card no-print" style={{ marginBottom: 14 }}>
        <div className="sheet-head">
          <div className="tabs">
            <button type="button" className={`tab-btn ${tab === 'entries' ? 'active' : ''}`} onClick={() => setTab('entries')}>
              Entries
            </button>
            <button type="button" className={`tab-btn ${tab === 'daily' ? 'active' : ''}`} onClick={() => setTab('daily')}>
              Daily Revenue
            </button>
            <button type="button" className={`tab-btn ${tab === 'monthly' ? 'active' : ''}`} onClick={() => setTab('monthly')}>
              Monthly Revenue
            </button>
          </div>
        </div>
        <div className="sheet-body" style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'center' }}>
          {tab === 'entries' && (
            <>
              <div className="search-box" style={{ flex: '1 1 200px', maxWidth: 300 }}>
                <Search size={14} style={{ position: 'absolute', left: 10, top: 11, color: 'var(--ink-muted)' }} />
                <input
                  className="input input-sm search-input"
                  placeholder="Client, mobile, Aadhaar, ref..."
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                />
              </div>
              <select className="select select-sm" style={{ width: 'auto', minWidth: 130 }} value={status} onChange={(e) => setStatus(e.target.value)}>
                <option value="">All Statuses</option>
                <option value="pending">Pending</option>
                <option value="in_progress">In Progress</option>
                <option value="completed">Completed</option>
                <option value="delivered">Delivered</option>
              </select>
            </>
          )}

          {tab === 'monthly' ? (
            <select className="select select-sm" style={{ width: 'auto', minWidth: 110 }} value={year} onChange={(e) => setYear(Number(e.target.value))}>
              {[year - 1, year, year + 1].map((y) => (
                <option key={y} value={y}>{y}</option>
              ))}
            </select>
          ) : (
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
              <input type="date" className="input input-sm" style={{ width: 'auto', flex: '1 1 130px' }} value={from} onChange={(e) => setFrom(e.target.value)} />
              <span style={{ color: 'var(--ink-muted)', fontSize: 12 }}>to</span>
              <input type="date" className="input input-sm" style={{ width: 'auto', flex: '1 1 130px' }} value={to} onChange={(e) => setTo(e.target.value)} />
            </div>
          )}
        </div>
      </div>

      {loading ? (
        <div className="card">Loading report...</div>
      ) : tab === 'entries' ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div className="grid-4">
            <div className="stat-card">
              <div className="stat-label">Entries</div>
              <div className="stat-value">{entSum.total_entries || 0}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Completed</div>
              <div className="stat-value" style={{ color: 'var(--sage)' }}>{entSum.completed || 0}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Pending</div>
              <div className="stat-value" style={{ color: 'var(--amber)' }}>{entSum.pending || 0}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Total Value</div>
              <div className="stat-value">{formatINR(entSum.total_value || 0)}</div>
            </div>
          </div>

          <div className="sheet-card">
            <div className="sheet-head">
              <div className="sheet-head-title">Entry Register ({entryRep?.from} to {entryRep?.to})</div>
            </div>
            <div className="table-wrap desktop-only">
              <table>
                <thead>
                  <tr>
                    <th>Date / Entry #</th>
                    <th>Client</th>
                    <th>Aadhaar</th>
                    <th>Service</th>
                    <th>Bill #</th>
                    <th style={{ textAlign: 'right' }}>Total</th>
                  </tr>
                </thead>
                <tbody>
                  {(entryRep?.entries || []).length === 0 ? (
                    <tr><td colSpan={6} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No entries in this range.</td></tr>
                  ) : (
                    entryRep.entries.map((e) => (
                      <tr key={e.id}>
                        <td>
                          <div>{e.entry_date}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{e.entry_number}</div>
                        </td>
                        <td>
                          <div style={{ fontWeight: 600 }}>{e.client_name}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{e.client_mobile}</div>
                        </td>
                        <td className="mono">{formatAadhaar(e.client_aadhar, true)}</td>
                        <td>{e.service_name}</td>
                        <td className="mono">{e.bill_number || 'Unbilled'}</td>
                        <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(e.total_charges)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>

            <div className="mobile-only">
              <div className="mobile-cards-list">
                {(entryRep?.entries || []).length === 0 ? (
                  <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No entries in this range.</div>
                ) : (
                  entryRep.entries.map((e) => (
                    <div key={e.id} className="mobile-record-card">
                      <div className="mobile-record-head">
                        <div>
                          <div style={{ fontWeight: 700 }}>{e.client_name}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{e.client_mobile} • {e.entry_date}</div>
                        </div>
                        <div style={{ textAlign: 'right' }}>
                          <div className="tabular" style={{ fontWeight: 700 }}>{formatINR(e.total_charges)}</div>
                          <span className="badge badge-slate badge-cap">{e.status}</span>
                        </div>
                      </div>
                      <div style={{ fontSize: 13, fontWeight: 600 }}>{e.service_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {e.entry_number} • {e.bill_number || 'Unbilled'}
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div className="grid-4">
            <div className="stat-card">
              <div className="stat-label">Clients Served</div>
              <div className="stat-value">{finSum.clients_served || 0}</div>
              <div className="stat-hint">{finSum.entries || 0} entries</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Billed ({finSum.bills || 0})</div>
              <div className="stat-value">{formatINR(finSum.billed_inr || 0)}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Collected</div>
              <div className="stat-value" style={{ color: 'var(--sage)' }}>{formatINR(finSum.paid_inr || 0)}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Pending</div>
              <div className="stat-value" style={{ color: (finSum.pending_inr || 0) > 0 ? 'var(--danger)' : 'var(--ink)' }}>
                {formatINR(finSum.pending_inr || 0)}
              </div>
            </div>
          </div>

          <div className="sheet-card">
            <div className="sheet-head">
              <div className="sheet-head-title">
                {tab === 'daily' ? `Daily Trend (${summaryRep?.from} to ${summaryRep?.to})` : `Monthly Trend (${year})`}
              </div>
            </div>
            <div className="sheet-body">
              <div className="chart-bars" style={{ overflowX: 'auto' }}>
                {series.map((row) => {
                  const hPct = Math.max(3, Math.round(((row.billed_inr || 0) / maxBilled) * 100))
                  return (
                    <div key={row.label} className="chart-col" title={`${row.label}: Billed ${formatINR(row.billed_inr)} | Paid ${formatINR(row.paid_inr)}`}>
                      <div className="chart-bar" style={{ height: `${hPct}%` }} />
                      <div className="chart-lbl">{tab === 'daily' ? row.label.slice(5) : row.label}</div>
                    </div>
                  )
                })}
              </div>
            </div>
          </div>

          <div className="grid-2">
            <div className="sheet-card">
              <div className="sheet-head"><div className="sheet-head-title">Top Services</div></div>
              <div className="table-wrap">
                <table>
                  <thead><tr><th>Service</th><th style={{ textAlign: 'right' }}>Count</th><th style={{ textAlign: 'right' }}>Value</th></tr></thead>
                  <tbody>
                    {(summaryRep?.top_services || []).length === 0 ? (
                      <tr><td colSpan={3} style={{ color: 'var(--ink-muted)' }}>No service data in period.</td></tr>
                    ) : (
                      summaryRep.top_services.map((s) => (
                        <tr key={s.service_name}>
                          <td>{s.service_name}</td>
                          <td className="tabular" style={{ textAlign: 'right' }}>{s.count}</td>
                          <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(s.revenue_inr)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="sheet-card">
              <div className="sheet-head"><div className="sheet-head-title">Payment Modes</div></div>
              <div className="table-wrap">
                <table>
                  <thead><tr><th>Mode</th><th style={{ textAlign: 'right' }}>Bills</th><th style={{ textAlign: 'right' }}>Collected</th></tr></thead>
                  <tbody>
                    {(summaryRep?.payment_methods || []).length === 0 ? (
                      <tr><td colSpan={3} style={{ color: 'var(--ink-muted)' }}>No payments recorded in period.</td></tr>
                    ) : (
                      summaryRep.payment_methods.map((pm) => (
                        <tr key={pm.method}>
                          <td style={{ textTransform: 'uppercase', fontWeight: 600 }}>{pm.method.replace('_', ' ')}</td>
                          <td className="tabular" style={{ textAlign: 'right' }}>{pm.bills}</td>
                          <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(pm.amount_inr)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div className="sheet-card">
            <div className="sheet-head"><div className="sheet-head-title">Top Clients</div></div>
            <div className="table-wrap">
              <table>
                <thead><tr><th>Client</th><th>Mobile</th><th style={{ textAlign: 'right' }}>Entries</th><th style={{ textAlign: 'right' }}>Billed</th><th style={{ textAlign: 'right' }}>Paid</th></tr></thead>
                <tbody>
                  {(summaryRep?.top_clients || []).length === 0 ? (
                    <tr><td colSpan={5} style={{ color: 'var(--ink-muted)' }}>No client billing in period.</td></tr>
                  ) : (
                    summaryRep.top_clients.map((c) => (
                      <tr key={c.client_id}>
                        <td style={{ fontWeight: 600 }}>{c.client_name}</td>
                        <td className="mono">{c.mobile}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{c.entries}</td>
                        <td className="tabular" style={{ textAlign: 'right' }}>{formatINR(c.billed_inr)}</td>
                        <td className="tabular" style={{ textAlign: 'right', color: 'var(--sage)', fontWeight: 700 }}>{formatINR(c.paid_inr)}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
