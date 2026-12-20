import React, { useState } from 'react'
import { CheckCircle2, FileSpreadsheet, ShieldCheck, Receipt, MessageSquare } from 'lucide-react'
import { apiRequest } from '../api/client'
import { useAuth } from '../context/AuthContext'
import BrandMark from '../components/BrandMark'

export default function AuthPage() {
  const { applySession } = useAuth()
  const [form, setForm] = useState({ email: '', password: '' })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const res = await apiRequest('/api/auth/login', {
        method: 'POST',
        auth: false,
        body: { email: form.email, password: form.password },
      })
      applySession(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const demoLogin = async (email, password) => {
    setBusy(true)
    setError('')
    try {
      const res = await apiRequest('/api/auth/login', {
        method: 'POST',
        auth: false,
        body: { email, password },
      })
      applySession(res)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="auth-shell">
      <div className="auth-hero">
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <BrandMark size={42} />
          <div>
            <div style={{ fontSize: 19, fontWeight: 700, letterSpacing: '-0.02em' }}>KReport</div>
            <div style={{ fontSize: 12.5, color: '#bfdbfe' }}>Dedicated Subdomain Desk Application</div>
          </div>
        </div>

        <div style={{ maxWidth: 460 }}>
          <span className="badge" style={{ background: 'rgba(255,255,255,0.14)', color: '#e0f2fe', marginBottom: 14 }}>
            Fast Data Entry • Billing • PDF Receipts • Feedback
          </span>
          <h1 style={{ fontSize: 34, lineHeight: 1.15, margin: '0 0 14px', letterSpacing: '-0.03em' }}>
            One desk for client KYC, services, reports &amp; instant PDF receipts.
          </h1>
          <p style={{ color: '#dbeafe', lineHeight: 1.6, margin: '0 0 24px', fontSize: 14.5 }}>
            Built for high-speed counter data entry: capture client Aadhaar, mobile, email &amp; address, assign services &amp; charges, generate bills, download PDF receipts, and collect verified client feedback.
          </p>

          <div style={{ display: 'grid', gap: 12 }}>
            {[
              { icon: FileSpreadsheet, text: 'Keyboard-friendly Data Entry workbench with inline client create' },
              { icon: ShieldCheck, text: 'Client KYC records with Aadhaar, PAN, Mobile, Email & Address' },
              { icon: Receipt, text: 'Instant billing, UPI QR & 1-click Downloadable PDF Receipts' },
              { icon: MessageSquare, text: 'Shareable client feedback links + counter rating collection' },
            ].map((item, idx) => {
              const Icon = item.icon
              return (
                <div key={idx} style={{ display: 'flex', alignItems: 'center', gap: 10, fontSize: 13.5, color: '#eff6ff' }}>
                  <Icon size={17} color="#93c5fd" />
                  <span>{item.text}</span>
                </div>
              )
            })}
          </div>
        </div>

        <div style={{ fontSize: 12, color: '#93c5fd' }}>
          Isolated Subdomain Service • SQLite Local Storage • Pure-Go Backend
        </div>
      </div>

      <div className="auth-panel">
        <div className="auth-card">
          <div className="auth-card-brand">
            <BrandMark size={40} />
            <div>
              <div style={{ fontSize: 18, fontWeight: 700, letterSpacing: '-0.02em', color: 'var(--ink)' }}>KReport</div>
              <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Client Desk, Billing &amp; Reports</div>
            </div>
          </div>

          <div style={{ marginBottom: 18 }}>
            <h2 style={{ margin: 0, fontSize: 21 }}>Operator Login</h2>
            <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--ink-muted)' }}>
              Sign in to open your KReport data entry desk.
            </p>
          </div>

          {error && <div className="alert-error">{error}</div>}

          <form onSubmit={submit} style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div className="field">
              <label className="label">Email Address <span className="req">*</span></label>
              <input
                type="email"
                inputMode="email"
                className="input"
                required
                placeholder="admin@kreport.in"
                value={form.email}
                onChange={(e) => setForm({ ...form, email: e.target.value })}
              />
            </div>

            <div className="field">
              <label className="label">Password <span className="req">*</span></label>
              <input
                type="password"
                className="input"
                required
                minLength={6}
                placeholder="Enter password"
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
              />
            </div>

            <button type="submit" className="btn btn-primary" style={{ marginTop: 4, width: '100%' }} disabled={busy}>
              <CheckCircle2 size={16} />
              {busy ? 'Signing in...' : 'Sign In to Data Entry Desk'}
            </button>
          </form>

          <div style={{ marginTop: 18, paddingTop: 14, borderTop: '1px solid var(--border)' }}>
            <div style={{ fontSize: 11.5, fontWeight: 700, color: 'var(--ink-muted)', textTransform: 'uppercase', marginBottom: 8 }}>
              Quick Demo Login (Password: kreport123)
            </div>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                style={{ flex: 1 }}
                disabled={busy}
                onClick={() => demoLogin('admin@kreport.in', 'kreport123')}
              >
                Admin (admin@kreport.in)
              </button>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                style={{ flex: 1 }}
                disabled={busy}
                onClick={() => demoLogin('operator@kreport.in', 'kreport123')}
              >
                Operator
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
