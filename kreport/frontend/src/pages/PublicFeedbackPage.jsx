import React, { useEffect, useState } from 'react'
import { Star, CheckCircle2 } from 'lucide-react'
import { apiRequest } from '../api/client'
import BrandMark from '../components/BrandMark'

function StarRow({ label, value, onChange }) {
  return (
    <div className="field">
      <label className="label">{label}</label>
      <div className="star-row">
        {[1, 2, 3, 4, 5].map((n) => (
          <button key={n} type="button" className="star-btn" onClick={() => onChange(n)} aria-label={`${n} stars`}>
            <Star size={26} fill={n <= value ? '#f59e0b' : 'none'} color={n <= value ? '#d97706' : '#cbd5e1'} />
          </button>
        ))}
        <span style={{ marginLeft: 8, fontWeight: 700 }}>{value}/5</span>
      </div>
    </div>
  )
}

export default function PublicFeedbackPage({ token }) {
  const [meta, setMeta] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [done, setDone] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const [form, setForm] = useState({
    client_name: '',
    client_mobile: '',
    service_name: '',
    rating: 5,
    speed_rating: 5,
    staff_rating: 5,
    would_recommend: true,
    comments: '',
  })

  useEffect(() => {
    setLoading(true)
    apiRequest(`/api/public/feedback/${encodeURIComponent(token || 'center')}`, { auth: false })
      .then((res) => {
        setMeta(res)
        if (res.submitted) setDone(true)
        setForm((prev) => ({
          ...prev,
          client_name: res.client_name || '',
          service_name: res.service_name || '',
        }))
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false))
  }, [token])

  const submit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      await apiRequest(`/api/public/feedback/${encodeURIComponent(token || 'center')}`, {
        method: 'POST',
        auth: false,
        body: form,
      })
      setDone(true)
    } catch (err) {
      setError(err.message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div style={{ minHeight: '100vh', background: 'linear-gradient(135deg, #f3f6fb 0%, #e7eefb 100%)', display: 'grid', placeItems: 'center', padding: 20 }}>
      <div className="auth-card" style={{ maxWidth: 500 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16 }}>
          <BrandMark />
          <div>
            <h1 style={{ margin: 0, fontSize: 19 }}>{meta?.center_name || 'KReport Service Kendra'}</h1>
            <div style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
              Client Experience Feedback {meta?.bill_number ? `• Receipt ${meta.bill_number}` : ''}
            </div>
          </div>
        </div>

        {loading ? (
          <div style={{ padding: 20, textAlign: 'center', color: 'var(--ink-muted)' }}>Loading feedback form...</div>
        ) : error && !meta ? (
          <div className="alert-error">{error}</div>
        ) : done ? (
          <div style={{ textAlign: 'center', padding: '18px 8px' }}>
            <CheckCircle2 size={44} color="var(--sage)" style={{ marginBottom: 10 }} />
            <h2 style={{ margin: '0 0 8px' }}>Thank you for your feedback!</h2>
            <p style={{ color: 'var(--ink-muted)', margin: 0 }}>
              Your rating helps us deliver faster, clearer service every day.
            </p>
          </div>
        ) : (
          <form onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            {error && <div className="alert-error">{error}</div>}

            {meta?.is_general ? (
              <>
                <div className="field">
                  <label className="label">Your Name <span className="req">*</span></label>
                  <input className="input" required value={form.client_name} onChange={(e) => setForm({ ...form, client_name: e.target.value })} />
                </div>
                <div className="grid-2">
                  <div className="field">
                    <label className="label">Mobile (Optional)</label>
                    <input className="input mono" value={form.client_mobile} onChange={(e) => setForm({ ...form, client_mobile: e.target.value })} />
                  </div>
                  <div className="field">
                    <label className="label">Service Availed</label>
                    <input className="input" placeholder="e.g. PAN / Aadhaar" value={form.service_name} onChange={(e) => setForm({ ...form, service_name: e.target.value })} />
                  </div>
                </div>
              </>
            ) : (
              <div style={{ padding: 12, borderRadius: 10, background: 'var(--surface-warm)', border: '1px solid var(--border)', fontSize: 13 }}>
                <div>Hello <strong>{meta?.client_name}</strong>,</div>
                <div style={{ color: 'var(--ink-muted)', marginTop: 2 }}>
                  Service: <strong>{meta?.service_name || 'Center Visit'}</strong> • Receipt <span className="mono">{meta?.bill_number}</span>
                </div>
              </div>
            )}

            <StarRow label="Overall Experience" value={form.rating} onChange={(v) => setForm({ ...form, rating: v })} />
            <div className="grid-2">
              <StarRow label="Processing Speed" value={form.speed_rating} onChange={(v) => setForm({ ...form, speed_rating: v })} />
              <StarRow label="Staff Support" value={form.staff_rating} onChange={(v) => setForm({ ...form, staff_rating: v })} />
            </div>

            <label style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontWeight: 600 }}>
              <input type="checkbox" checked={form.would_recommend} onChange={(e) => setForm({ ...form, would_recommend: e.target.checked })} />
              I would recommend this center to friends &amp; family
            </label>

            <div className="field">
              <label className="label">Your Feedback / Suggestions</label>
              <textarea
                className="textarea"
                placeholder="Tell us what went well or what we can improve..."
                value={form.comments}
                onChange={(e) => setForm({ ...form, comments: e.target.value })}
              />
            </div>

            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Submitting...' : 'Submit Feedback'}
            </button>
          </form>
        )}
      </div>
    </div>
  )
}
