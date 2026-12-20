import React, { useEffect, useMemo, useState } from 'react'
import {
  Users,
  FileSpreadsheet,
  IndianRupee,
  Clock,
  Briefcase,
  Star,
  Plus,
  Download,
  ArrowRight,
} from 'lucide-react'
import { apiRequest, downloadBillPDF, formatINR } from '../api/client'

const DONUT_COLORS = ['#2563eb', '#0f766e', '#d97706', '#7c3aed', '#64748b']

function PaymentDonutChart({ methods }) {
  const total = methods.reduce((s, m) => s + Number(m.amount_inr || 0), 0)
  const radius = 52
  const circumference = 2 * Math.PI * radius

  let offset = 0
  const segments = methods
    .filter((m) => Number(m.amount_inr || 0) > 0)
    .map((m, idx) => {
      const val = Number(m.amount_inr || 0)
      const ratio = total > 0 ? val / total : 0
      const dash = ratio * circumference
      const seg = {
        method: m.method,
        bills: m.bills,
        amount: val,
        pct: Math.round(ratio * 100),
        color: DONUT_COLORS[idx % DONUT_COLORS.length],
        dashArray: `${dash} ${circumference - dash}`,
        dashOffset: -offset,
      }
      offset += dash
      return seg
    })

  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 18, flexWrap: 'wrap' }}>
      <div style={{ position: 'relative', width: 136, height: 136, flexShrink: 0, margin: '0 auto' }}>
        <svg viewBox="0 0 136 136" width="136" height="136">
          <circle cx="68" cy="68" r={radius} fill="none" stroke="#e2e8f0" strokeWidth="18" />
          {segments.map((seg) => (
            <circle
              key={seg.method}
              cx="68"
              cy="68"
              r={radius}
              fill="none"
              stroke={seg.color}
              strokeWidth="18"
              strokeDasharray={seg.dashArray}
              strokeDashoffset={seg.dashOffset}
              transform="rotate(-90 68 68)"
            />
          ))}
        </svg>
        <div
          style={{
            position: 'absolute',
            inset: 0,
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            textAlign: 'center',
            pointerEvents: 'none',
          }}
        >
          <div style={{ fontSize: 10, fontWeight: 700, color: 'var(--ink-muted)', textTransform: 'uppercase' }}>Collected</div>
          <div className="tabular" style={{ fontSize: 13.5, fontWeight: 700 }}>{formatINR(total)}</div>
        </div>
      </div>

      <div style={{ flex: '1 1 180px', display: 'flex', flexDirection: 'column', gap: 8 }}>
        {segments.length === 0 ? (
          <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>No payments collected yet.</div>
        ) : (
          segments.map((seg) => (
            <div key={seg.method} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, fontSize: 13 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <span style={{ width: 10, height: 10, borderRadius: 3, background: seg.color, flexShrink: 0 }} />
                <span style={{ textTransform: 'uppercase', fontWeight: 600 }}>{seg.method.replace('_', ' ')}</span>
                <span style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>({seg.pct}%)</span>
              </div>
              <span className="tabular" style={{ fontWeight: 700 }}>{formatINR(seg.amount)}</span>
            </div>
          ))
        )}
      </div>
    </div>
  )
}

export default function DashboardPage({ onNavigate }) {
  const [days, setDays] = useState(14)
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [activeDay, setActiveDay] = useState(null)

  useEffect(() => {
    setLoading(true)
    setError('')
    apiRequest(`/api/dashboard?days=${days}`)
      .then((res) => {
        setData(res)
        const list = res.trend || []
        if (list.length > 0) setActiveDay(list[list.length - 1])
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [days])

  const c = data?.counters || {}
  const trend = data?.trend || []
  const maxMoney = useMemo(() => {
    return Math.max(1, ...trend.map((t) => Math.max(Number(t.billed_inr || 0), Number(t.paid_inr || 0))))
  }, [trend])

  const topServices = data?.top_services || []
  const maxSvcRev = Math.max(1, ...topServices.map((s) => Number(s.revenue_inr || 0)))

  const counterCards = [
    {
      label: 'Total Clients',
      value: c.total_clients || 0,
      hint: 'Registered KYC profiles',
      icon: Users,
      color: '#2563eb',
      bg: '#eff6ff',
      target: 'clients',
    },
    {
      label: 'Total Entries',
      value: c.total_entries || 0,
      hint: `${c.today_entries || 0} today • ${c.pending_entries || 0} pending`,
      icon: FileSpreadsheet,
      color: '#0284c7',
      bg: '#f0f9ff',
      target: 'entry',
    },
    {
      label: 'Total Collected',
      value: formatINR(c.total_collected || 0),
      hint: `${formatINR(c.today_collected || 0)} collected today`,
      icon: IndianRupee,
      color: '#15803d',
      bg: '#e8f8ee',
      target: 'billing',
    },
    {
      label: 'Pending Dues',
      value: formatINR(c.pending_due || 0),
      hint: `${c.unpaid_bills || 0} unpaid / partial bills`,
      icon: Clock,
      color: (c.pending_due || 0) > 0 ? '#be123c' : '#526077',
      bg: (c.pending_due || 0) > 0 ? '#ffe4e6' : '#eef3fa',
      target: 'billing',
    },
    {
      label: 'Active Services',
      value: c.active_services || 0,
      hint: 'In service rate card',
      icon: Briefcase,
      color: '#4338ca',
      bg: '#eef2ff',
      target: 'services',
    },
    {
      label: 'Client Rating',
      value: `${c.average_rating || 0} / 5`,
      hint: `${c.feedback_count || 0} client reviews`,
      icon: Star,
      color: '#b45309',
      bg: '#fef3c7',
      target: 'feedback',
    },
  ]

  return (
    <div className="page-shell">
      <div className="page-header">
        <div>
          <h1 className="page-title">Dashboard</h1>
          <p className="page-sub">Live counters, daily collections graph, and recent client activity.</p>
        </div>
        <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('entry')}>
          <Plus size={15} /> New Data Entry
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      {loading && !data ? (
        <div className="card">Loading dashboard...</div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {/* COUNTERS GRID */}
          <div className="grid-3 dash-counters-grid">
            {counterCards.map((item) => {
              const Icon = item.icon
              return (
                <button
                  key={item.label}
                  type="button"
                  onClick={() => onNavigate(item.target)}
                  className="stat-card"
                  style={{ textAlign: 'left', cursor: 'pointer', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 10 }}
                >
                  <div style={{ minWidth: 0 }}>
                    <div className="stat-label">{item.label}</div>
                    <div className="stat-value" style={{ color: item.color }}>{item.value}</div>
                    <div className="stat-hint">{item.hint}</div>
                  </div>
                  <div style={{ width: 34, height: 34, borderRadius: 9, background: item.bg, color: item.color, display: 'grid', placeItems: 'center', flexShrink: 0 }}>
                    <Icon size={17} />
                  </div>
                </button>
              )
            })}
          </div>

          {/* REVENUE & ENTRIES BAR GRAPH */}
          <div className="sheet-card">
            <div className="sheet-head">
              <div className="sheet-head-title">
                <span className="badge badge-blue">Graph</span>
                <span>Revenue &amp; Entries Trend</span>
              </div>
              <div className="tabs" style={{ width: 'auto' }}>
                {[7, 14, 30].map((d) => (
                  <button
                    key={d}
                    type="button"
                    className={`tab-btn ${days === d ? 'active' : ''}`}
                    onClick={() => setDays(d)}
                  >
                    {d}D
                  </button>
                ))}
              </div>
            </div>

            <div className="sheet-body">
              {activeDay && (
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8, padding: '8px 10px', marginBottom: 10, borderRadius: 8, background: 'var(--surface-warm)', border: '1px solid var(--border)', fontSize: 12.5 }}>
                  <strong>{activeDay.label} ({activeDay.date})</strong>
                  <div style={{ display: 'flex', gap: 14, flexWrap: 'wrap' }}>
                    <span>Entries: <strong>{activeDay.entries}</strong></span>
                    <span>Billed: <strong className="tabular">{formatINR(activeDay.billed_inr)}</strong></span>
                    <span style={{ color: 'var(--sage)' }}>Collected: <strong className="tabular">{formatINR(activeDay.paid_inr)}</strong></span>
                  </div>
                </div>
              )}

              <div className="chart-bars" style={{ overflowX: 'auto', paddingBottom: 4 }}>
                {trend.map((row) => {
                  const billedH = Math.max(4, Math.round((Number(row.billed_inr || 0) / maxMoney) * 100))
                  const paidH = Math.max(row.paid_inr > 0 ? 4 : 0, Math.round((Number(row.paid_inr || 0) / maxMoney) * 100))
                  const isSelected = activeDay?.date === row.date
                  return (
                    <button
                      key={row.date}
                      type="button"
                      className="chart-col"
                      onMouseEnter={() => setActiveDay(row)}
                      onClick={() => setActiveDay(row)}
                      style={{
                        border: 'none',
                        background: isSelected ? 'var(--accent-soft)' : 'transparent',
                        borderRadius: 6,
                        padding: '4px 2px 0',
                        cursor: 'pointer',
                      }}
                    >
                      <div style={{ position: 'relative', width: '100%', maxWidth: 28, height: '100%', display: 'flex', alignItems: 'flex-end', justifyContent: 'center' }}>
                        <div
                          style={{
                            width: '100%',
                            height: `${billedH}%`,
                            background: '#dbeafe',
                            borderRadius: '5px 5px 0 0',
                            position: 'relative',
                            display: 'flex',
                            alignItems: 'flex-end',
                          }}
                        >
                          <div
                            style={{
                              width: '100%',
                              height: `${billedH > 0 ? Math.min(100, Math.round((paidH / billedH) * 100)) : 0}%`,
                              background: 'linear-gradient(180deg, #2563eb 0%, #0284c7 100%)',
                              borderRadius: '5px 5px 0 0',
                            }}
                          />
                        </div>
                      </div>
                      <div className="chart-lbl">{row.date.slice(8)}</div>
                    </button>
                  )
                })}
              </div>
              <div style={{ display: 'flex', gap: 14, fontSize: 11.5, color: 'var(--ink-muted)', marginTop: 8 }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                  <span style={{ width: 10, height: 10, borderRadius: 2, background: '#2563eb' }} /> Collected
                </span>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                  <span style={{ width: 10, height: 10, borderRadius: 2, background: '#dbeafe', border: '1px solid #bfdbfe' }} /> Total Billed
                </span>
                <span style={{ marginLeft: 'auto' }}>Tap/hover a bar for details</span>
              </div>
            </div>
          </div>

          {/* PAYMENT SPLIT & TOP SERVICES */}
          <div className="grid-2">
            <div className="sheet-card">
              <div className="sheet-head">
                <div className="sheet-head-title">Payment Split</div>
              </div>
              <div className="sheet-body">
                <PaymentDonutChart methods={data?.payment_methods || []} />
              </div>
            </div>

            <div className="sheet-card">
              <div className="sheet-head">
                <div className="sheet-head-title">Top Services</div>
                <button type="button" className="btn btn-ghost btn-sm" onClick={() => onNavigate('reports')}>
                  Reports <ArrowRight size={13} />
                </button>
              </div>
              <div className="sheet-body" style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {topServices.length === 0 ? (
                  <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>No service entries recorded yet.</div>
                ) : (
                  topServices.map((s) => {
                    const pct = Math.max(6, Math.round((Number(s.revenue_inr || 0) / maxSvcRev) * 100))
                    return (
                      <div key={s.service_name}>
                        <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8, fontSize: 12.5, marginBottom: 4 }}>
                          <span style={{ fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{s.service_name}</span>
                          <span className="tabular" style={{ flexShrink: 0, fontWeight: 700 }}>{formatINR(s.revenue_inr)} ({s.count})</span>
                        </div>
                        <div style={{ height: 7, background: '#e2e8f0', borderRadius: 999, overflow: 'hidden' }}>
                          <div style={{ width: `${pct}%`, height: '100%', background: 'linear-gradient(90deg, #2563eb, #0284c7)', borderRadius: 999 }} />
                        </div>
                      </div>
                    )
                  })
                )}
              </div>
            </div>
          </div>

          {/* RECENT ENTRIES */}
          <div className="sheet-card">
            <div className="sheet-head">
              <div className="sheet-head-title">Recent Entries</div>
              <button type="button" className="btn btn-ghost btn-sm" onClick={() => onNavigate('entry')}>
                Open Data Entry <ArrowRight size={13} />
              </button>
            </div>
            <div className="table-wrap desktop-only">
              <table>
                <thead>
                  <tr>
                    <th>Client</th>
                    <th>Service</th>
                    <th>Date / Bill</th>
                    <th style={{ textAlign: 'right' }}>Amount</th>
                    <th style={{ textAlign: 'right' }}>Receipt</th>
                  </tr>
                </thead>
                <tbody>
                  {(data?.recent_entries || []).length === 0 ? (
                    <tr><td colSpan={5} style={{ textAlign: 'center', padding: 20, color: 'var(--ink-muted)' }}>No entries yet.</td></tr>
                  ) : (
                    data.recent_entries.map((ent) => (
                      <tr key={ent.id}>
                        <td>
                          <div style={{ fontWeight: 600 }}>{ent.client_name}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.client_mobile}</div>
                        </td>
                        <td>{ent.service_name}</td>
                        <td>
                          <div style={{ fontSize: 12 }}>{ent.entry_date}</div>
                          {ent.bill_number && <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.bill_number}</div>}
                        </td>
                        <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(ent.total_charges)}</td>
                        <td style={{ textAlign: 'right' }}>
                          {ent.bill_id ? (
                            <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}>
                              <Download size={13} /> PDF
                            </button>
                          ) : (
                            <span className="badge badge-slate">Unbilled</span>
                          )}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>

            <div className="mobile-only">
              <div className="mobile-cards-list">
                {(data?.recent_entries || []).length === 0 ? (
                  <div style={{ textAlign: 'center', padding: 16, color: 'var(--ink-muted)' }}>No entries yet.</div>
                ) : (
                  data.recent_entries.map((ent) => (
                    <div key={ent.id} className="mobile-record-card">
                      <div className="mobile-record-head">
                        <div>
                          <div style={{ fontWeight: 700 }}>{ent.client_name}</div>
                          <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{ent.client_mobile} • {ent.entry_date}</div>
                        </div>
                        <div className="tabular" style={{ fontWeight: 700 }}>{formatINR(ent.total_charges)}</div>
                      </div>
                      <div style={{ fontSize: 13 }}>{ent.service_name}</div>
                      {ent.bill_id && (
                        <div className="mobile-record-actions">
                          <button type="button" className="btn btn-primary btn-sm" onClick={() => downloadBillPDF(ent.bill_id, ent.bill_number)}>
                            <Download size={13} /> PDF Receipt
                          </button>
                        </div>
                      )}
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
