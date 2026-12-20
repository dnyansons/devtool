import React, { useEffect, useState } from 'react'
import { Star, Plus, Link2, Check, MessageCircle, Search, Trash2, ExternalLink } from 'lucide-react'
import { apiRequest, buildWhatsAppFeedbackUrl } from '../api/client'
import { useAuth } from '../context/AuthContext'
import Modal from '../components/Modal'

function StarDisplay({ value, size = 15 }) {
  return (
    <span style={{ display: 'inline-flex', gap: 2, verticalAlign: 'middle' }}>
      {[1, 2, 3, 4, 5].map((n) => (
        <Star
          key={n}
          size={size}
          fill={n <= value ? '#f59e0b' : 'none'}
          color={n <= value ? '#d97706' : '#cbd5e1'}
        />
      ))}
    </span>
  )
}

function StarPicker({ label, value, onChange }) {
  return (
    <div className="field">
      <label className="label">{label}</label>
      <div className="star-row">
        {[1, 2, 3, 4, 5].map((n) => (
          <button key={n} type="button" className="star-btn" onClick={() => onChange(n)} aria-label={`${n} stars`}>
            <Star size={22} fill={n <= value ? '#f59e0b' : 'none'} color={n <= value ? '#d97706' : '#cbd5e1'} />
          </button>
        ))}
        <span style={{ marginLeft: 6, fontWeight: 700, fontSize: 13 }}>{value}/5</span>
      </div>
    </div>
  )
}

export default function FeedbackPage() {
  const { center } = useAuth()

  const [feedbacks, setFeedbacks] = useState([])
  const [stats, setStats] = useState({ total: 0, average_rating: 0, avg_speed: 0, avg_staff: 0, recommend_pct: 0, distribution: {} })
  const [clients, setClients] = useState([])
  const [bills, setBills] = useState([])
  const [services, setServices] = useState([])

  const [ratingFilter, setRatingFilter] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  // Share Feedback Link builder
  const [shareClientId, setShareClientId] = useState('')
  const [shareBillId, setShareBillId] = useState('')
  const [generatedLink, setGeneratedLink] = useState('')
  const [copiedLink, setCopiedLink] = useState(false)

  // Counter feedback modal
  const [showAdd, setShowAdd] = useState(false)
  const [saving, setSaving] = useState(false)
  const [form, setForm] = useState({
    client_id: '',
    bill_id: '',
    client_name: '',
    client_mobile: '',
    service_name: '',
    rating: 5,
    speed_rating: 5,
    staff_rating: 5,
    would_recommend: true,
    comments: '',
  })

  const loadAll = async () => {
    setLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams()
      if (ratingFilter) qs.set('rating', ratingFilter)
      if (query.trim()) qs.set('q', query.trim())
      const [fbRes, cRes, bRes, sRes] = await Promise.all([
        apiRequest(`/api/feedback?${qs.toString()}`),
        apiRequest('/api/clients'),
        apiRequest('/api/bills'),
        apiRequest('/api/services'),
      ])
      setFeedbacks(fbRes.feedbacks || [])
      setStats(fbRes.stats || {})
      setClients(cRes.clients || [])
      setBills(bRes.bills || [])
      setServices(sRes.services || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const t = setTimeout(loadAll, 150)
    return () => clearTimeout(t)
  }, [ratingFilter, query])

  const generateClientFeedbackLink = async () => {
    setError('')
    try {
      const res = await apiRequest('/api/feedback/request-link', {
        method: 'POST',
        body: {
          client_id: shareClientId ? Number(shareClientId) : null,
          bill_id: shareBillId ? Number(shareBillId) : null,
        },
      })
      const full = `${window.location.origin}${res.path}`
      setGeneratedLink(full)
      if (navigator.clipboard) navigator.clipboard.writeText(full).catch(() => {})
      setCopiedLink(true)
      setTimeout(() => setCopiedLink(false), 1800)
    } catch (err) {
      setError(err.message)
    }
  }

  const copyGeneralLink = () => {
    const full = `${window.location.origin}/feedback/center`
    setGeneratedLink(full)
    if (navigator.clipboard) navigator.clipboard.writeText(full).catch(() => {})
    setCopiedLink(true)
    setTimeout(() => setCopiedLink(false), 1800)
  }

  const selectedShareClient = clients.find((c) => String(c.id) === String(shareClientId))
  const waFeedbackUrl = generatedLink
    ? buildWhatsAppFeedbackUrl(selectedShareClient?.mobile || '', selectedShareClient?.name || '', center?.name, generatedLink)
    : ''

  const submitCounterFeedback = async (e) => {
    e.preventDefault()
    setSaving(true)
    setError('')
    try {
      await apiRequest('/api/feedback', {
        method: 'POST',
        body: {
          client_id: form.client_id ? Number(form.client_id) : null,
          bill_id: form.bill_id ? Number(form.bill_id) : null,
          client_name: form.client_name,
          client_mobile: form.client_mobile,
          service_name: form.service_name,
          rating: Number(form.rating),
          speed_rating: Number(form.speed_rating),
          staff_rating: Number(form.staff_rating),
          would_recommend: form.would_recommend,
          comments: form.comments,
        },
      })
      setShowAdd(false)
      setForm({
        client_id: '',
        bill_id: '',
        client_name: '',
        client_mobile: '',
        service_name: '',
        rating: 5,
        speed_rating: 5,
        staff_rating: 5,
        would_recommend: true,
        comments: '',
      })
      loadAll()
    } catch (err) {
      setError(err.message)
    } finally {
      setSaving(false)
    }
  }

  const updateStatus = async (id, status) => {
    try {
      await apiRequest(`/api/feedback/${id}`, { method: 'PATCH', body: { status } })
      setFeedbacks((prev) => prev.map((f) => (f.id === id ? { ...f, status } : f)))
    } catch (err) {
      setError(err.message)
    }
  }

  const deleteFeedback = async (id) => {
    if (!window.confirm('Delete this feedback record?')) return
    try {
      await apiRequest(`/api/feedback/${id}`, { method: 'DELETE' })
      loadAll()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1 className="page-title">Get Client Feedback</h1>
          <p className="page-sub">Share public feedback links via WhatsApp/QR or collect desk feedback directly from clients.</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={() => setShowAdd(true)}>
          <Plus size={16} /> Record Counter Feedback
        </button>
      </div>

      {error && <div className="alert-error">{error}</div>}

      <div className="grid-4" style={{ marginBottom: 18 }}>
        <div className="stat-card">
          <div className="stat-label">Average Rating</div>
          <div className="stat-value" style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span>{stats.average_rating || '0'}</span>
            <Star size={20} fill="#f59e0b" color="#d97706" />
          </div>
          <div className="stat-hint">{stats.total || 0} total responses</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Would Recommend</div>
          <div className="stat-value" style={{ color: 'var(--sage)' }}>{stats.recommend_pct || 0}%</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Service Speed</div>
          <div className="stat-value">{stats.avg_speed || 0} / 5</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Staff Assistance</div>
          <div className="stat-value">{stats.avg_staff || 0} / 5</div>
        </div>
      </div>

      {/* Shareable Feedback Link Generator */}
      <div className="sheet-card" style={{ marginBottom: 18 }}>
        <div className="sheet-head">
          <div className="sheet-head-title">Request Feedback Link (Send to Client)</div>
          <button type="button" className="btn btn-secondary btn-sm" onClick={copyGeneralLink}>
            <Link2 size={14} /> Copy General Center Feedback Link
          </button>
        </div>
        <div className="sheet-body" style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'flex-end' }}>
          <div className="field" style={{ flex: '1 1 220px' }}>
            <label className="label">Client (Optional)</label>
            <select
              className="select select-sm"
              value={shareClientId}
              onChange={(e) => setShareClientId(e.target.value)}
            >
              <option value="">Any / Walk-in Client</option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>{c.name} ({c.mobile})</option>
              ))}
            </select>
          </div>
          <div className="field" style={{ flex: '1 1 220px' }}>
            <label className="label">Linked Bill / Receipt (Optional)</label>
            <select
              className="select select-sm"
              value={shareBillId}
              onChange={(e) => {
                setShareBillId(e.target.value)
                const b = bills.find((x) => String(x.id) === e.target.value)
                if (b) setShareClientId(String(b.client_id))
              }}
            >
              <option value="">No specific bill</option>
              {bills.map((b) => (
                <option key={b.id} value={b.id}>{b.bill_number} — {b.client_name}</option>
              ))}
            </select>
          </div>
          <button type="button" className="btn btn-primary btn-sm" onClick={generateClientFeedbackLink}>
            {copiedLink ? <Check size={14} /> : <Link2 size={14} />}
            {copiedLink ? 'Link Copied!' : 'Generate & Copy Link'}
          </button>
          {generatedLink && (
            <>
              <a href={generatedLink} target="_blank" rel="noopener noreferrer" className="btn btn-secondary btn-sm">
                <ExternalLink size={14} /> Open Form
              </a>
              {waFeedbackUrl && (
                <a href={waFeedbackUrl} target="_blank" rel="noopener noreferrer" className="btn btn-whatsapp btn-sm">
                  <MessageCircle size={14} /> Send on WhatsApp
                </a>
              )}
            </>
          )}
        </div>
        {generatedLink && (
          <div style={{ padding: '0 16px 14px', fontSize: 12.5 }}>
            <span style={{ color: 'var(--ink-muted)' }}>Shareable URL: </span>
            <code style={{ color: 'var(--accent)' }}>{generatedLink}</code>
          </div>
        )}
      </div>

      {/* Feedback List */}
      <div className="sheet-card">
        <div className="sheet-head">
          <div className="sheet-head-title">Client Reviews &amp; Ratings ({feedbacks.length})</div>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', flex: '1 1 240px', justifyContent: 'flex-end' }}>
            <div className="search-box" style={{ flex: '1 1 180px', maxWidth: 280 }}>
              <Search size={14} style={{ position: 'absolute', left: 9, top: 11, color: 'var(--ink-muted)' }} />
              <input
                className="input input-sm search-input"
                placeholder="Search client, service, comment..."
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
            </div>
            <select className="select select-sm" style={{ width: 'auto', minWidth: 130 }} value={ratingFilter} onChange={(e) => setRatingFilter(e.target.value)}>
              <option value="">All Ratings</option>
              <option value="5">5 Stars</option>
              <option value="4">4 Stars</option>
              <option value="3">3 Stars</option>
              <option value="2">2 Stars</option>
              <option value="1">1 Star</option>
            </select>
          </div>
        </div>

        <div className="table-wrap desktop-only">
          <table>
            <thead>
              <tr>
                <th>Client &amp; Bill</th>
                <th>Service</th>
                <th>Overall Rating</th>
                <th>Speed / Staff</th>
                <th>Comments</th>
                <th>Source / Status</th>
                <th style={{ textAlign: 'right' }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td colSpan={7} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>Loading feedback...</td></tr>
              ) : feedbacks.length === 0 ? (
                <tr><td colSpan={7} style={{ textAlign: 'center', padding: 24, color: 'var(--ink-muted)' }}>No feedback recorded yet.</td></tr>
              ) : (
                feedbacks.map((f) => (
                  <tr key={f.id}>
                    <td>
                      <div style={{ fontWeight: 700 }}>{f.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                        {f.client_mobile || '—'} {f.bill_number ? `• ${f.bill_number}` : ''}
                      </div>
                    </td>
                    <td>{f.service_name || '—'}</td>
                    <td>
                      <StarDisplay value={f.rating} />
                      <div style={{ fontSize: 11.5, color: f.would_recommend ? 'var(--sage)' : 'var(--ink-muted)', marginTop: 2 }}>
                        {f.would_recommend ? 'Recommends' : 'Neutral'}
                      </div>
                    </td>
                    <td className="tabular" style={{ fontSize: 12.5 }}>
                      Speed: <strong>{f.speed_rating}/5</strong><br />
                      Staff: <strong>{f.staff_rating}/5</strong>
                    </td>
                    <td style={{ maxWidth: 320 }}>{f.comments || <span style={{ color: 'var(--ink-muted)' }}>No written comments</span>}</td>
                    <td>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                        <span className="badge badge-blue">{f.source}</span>
                        <select
                          className="select select-sm"
                          style={{ width: 110 }}
                          value={f.status}
                          onChange={(e) => updateStatus(f.id, e.target.value)}
                        >
                          <option value="published">Published</option>
                          <option value="reviewed">Reviewed</option>
                          <option value="flagged">Flagged</option>
                        </select>
                      </div>
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <button type="button" className="btn btn-ghost btn-sm" onClick={() => deleteFeedback(f.id)}>
                        <Trash2 size={14} color="var(--danger)" />
                      </button>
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
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>Loading feedback...</div>
            ) : feedbacks.length === 0 ? (
              <div style={{ textAlign: 'center', padding: 18, color: 'var(--ink-muted)' }}>No feedback recorded yet.</div>
            ) : (
              feedbacks.map((f) => (
                <div key={f.id} className="mobile-record-card">
                  <div className="mobile-record-head">
                    <div>
                      <div style={{ fontWeight: 700 }}>{f.client_name}</div>
                      <div className="mono" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>{f.client_mobile || '—'} {f.bill_number ? `• ${f.bill_number}` : ''}</div>
                    </div>
                    <StarDisplay value={f.rating} size={14} />
                  </div>
                  {f.service_name && <div style={{ fontSize: 12.5, fontWeight: 600 }}>{f.service_name}</div>}
                  <div style={{ fontSize: 13 }}>{f.comments || <span style={{ color: 'var(--ink-muted)' }}>No written comments</span>}</div>
                  <div className="mobile-record-grid" style={{ alignItems: 'center' }}>
                    <div className="field">
                      <label className="label">Status</label>
                      <select className="select select-sm" value={f.status} onChange={(e) => updateStatus(f.id, e.target.value)}>
                        <option value="published">Published</option>
                        <option value="reviewed">Reviewed</option>
                        <option value="flagged">Flagged</option>
                      </select>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                      <button type="button" className="btn btn-danger btn-sm" onClick={() => deleteFeedback(f.id)}>
                        <Trash2 size={13} /> Delete
                      </button>
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {showAdd && (
        <Modal title="Record Counter Feedback" onClose={() => setShowAdd(false)}>
          <form onSubmit={submitCounterFeedback} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="grid-2">
              <div className="field">
                <label className="label">Existing Client (Optional)</label>
                <select
                  className="select"
                  value={form.client_id}
                  onChange={(e) => {
                    const c = clients.find((x) => String(x.id) === e.target.value)
                    setForm({
                      ...form,
                      client_id: e.target.value,
                      client_name: c ? c.name : form.client_name,
                      client_mobile: c ? c.mobile : form.client_mobile,
                    })
                  }}
                >
                  <option value="">-- Enter Manually --</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>{c.name} ({c.mobile})</option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label className="label">Service Availed</label>
                <select
                  className="select"
                  value={form.service_name}
                  onChange={(e) => setForm({ ...form, service_name: e.target.value })}
                >
                  <option value="">-- Select Service --</option>
                  {services.map((s) => (
                    <option key={s.id} value={s.name}>{s.name}</option>
                  ))}
                </select>
              </div>
            </div>

            <div className="grid-2">
              <div className="field">
                <label className="label">Client Name <span className="req">*</span></label>
                <input className="input" required value={form.client_name} onChange={(e) => setForm({ ...form, client_name: e.target.value })} />
              </div>
              <div className="field">
                <label className="label">Mobile</label>
                <input className="input mono" value={form.client_mobile} onChange={(e) => setForm({ ...form, client_mobile: e.target.value })} />
              </div>
            </div>

            <div className="grid-3">
              <StarPicker label="Overall Rating" value={form.rating} onChange={(v) => setForm({ ...form, rating: v })} />
              <StarPicker label="Speed Rating" value={form.speed_rating} onChange={(v) => setForm({ ...form, speed_rating: v })} />
              <StarPicker label="Staff Helpfulness" value={form.staff_rating} onChange={(v) => setForm({ ...form, staff_rating: v })} />
            </div>

            <label style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontWeight: 600 }}>
              <input
                type="checkbox"
                checked={form.would_recommend}
                onChange={(e) => setForm({ ...form, would_recommend: e.target.checked })}
              />
              Client would recommend our center to others
            </label>

            <div className="field">
              <label className="label">Comments / Suggestions</label>
              <textarea
                className="textarea"
                placeholder="Client comments..."
                value={form.comments}
                onChange={(e) => setForm({ ...form, comments: e.target.value })}
              />
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowAdd(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={saving}>{saving ? 'Saving...' : 'Save Feedback'}</button>
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}
