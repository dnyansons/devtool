import React, { useEffect, useState } from 'react'
import {
  Shield,
  Plus,
  Search,
  LogOut,
  ArrowLeft,
  Building2,
  CreditCard,
  IndianRupee,
  Users,
  Trash2,
  ExternalLink,
  CheckCircle2,
  Clock,
  Ban,
  KeyRound,
  Save,
  BarChart3,
  Download,
  MessageCircle,
  X,
} from 'lucide-react'
import { formatINR, todayISO } from '../api/client'
import { buildCustomerWhatsAppUrl } from '../contact'
import BrandMark from '../components/BrandMark'
import Modal from '../components/Modal'

const ADMIN_TOKEN_KEY = 'dnyansonsdesk_admin_token'

function daysAgoISO(n) {
  const d = new Date()
  d.setDate(d.getDate() - n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

async function adminRequest(path, { method = 'GET', body, auth = true } = {}) {
  const headers = { 'Content-Type': 'application/json' }
  if (auth) {
    const tok = localStorage.getItem(ADMIN_TOKEN_KEY) || ''
    if (tok) headers.Authorization = `Bearer ${tok}`
  }
  const res = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const payload = await res.json().catch(() => ({}))
  if (!res.ok) {
    const err = new Error(payload.message || `Request failed (${res.status})`)
    err.status = res.status
    throw err
  }
  return payload
}

function toSlug(name) {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 38)
}

export default function AdminPage({ onExitAdmin }) {
  const [admin, setAdmin] = useState(null)
  const [checking, setChecking] = useState(Boolean(localStorage.getItem(ADMIN_TOKEN_KEY)))

  const [loginForm, setLoginForm] = useState({ email: '', password: '' })
  const [loginErr, setLoginErr] = useState('')
  const [loginBusy, setLoginBusy] = useState(false)

  const [adminTab, setAdminTab] = useState('salons') // salons | payments
  const [overview, setOverview] = useState(null)
  const [salons, setSalons] = useState([])
  const [query, setQuery] = useState('')
  const [planFilter, setPlanFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const [repFrom, setRepFrom] = useState(daysAgoISO(90))
  const [repTo, setRepTo] = useState(todayISO())
  const [repPlan, setRepPlan] = useState('')
  const [repMethod, setRepMethod] = useState('')
  const [repQuery, setRepQuery] = useState('')
  const [payReport, setPayReport] = useState(null)
  const [repLoading, setRepLoading] = useState(false)

  const [showCreate, setShowCreate] = useState(false)
  const [createErr, setCreateErr] = useState('')
  const [createBusy, setCreateBusy] = useState(false)
  const [createForm, setCreateForm] = useState({
    salon_name: '',
    salon_slug: '',
    slugEdited: false,
    owner_name: '',
    phone: '',
    email: '',
    password: '',
    city: '',
    address: '',
    plan_code: 'premium',
    start_mode: 'trial',
  })

  const [manageTarget, setManageTarget] = useState(null)
  const [manageTab, setManageTab] = useState('subscription')
  const [manageLoading, setManageLoading] = useState(false)
  const [manageErr, setManageErr] = useState('')
  const [manageBusy, setManageBusy] = useState(false)
  const [subPlan, setSubPlan] = useState('premium')
  const [subDays, setSubDays] = useState(30)
  const [subMethod, setSubMethod] = useState('upi')
  const [subRef, setSubRef] = useState('')
  const [editForm, setEditForm] = useState({
    name: '',
    owner_name: '',
    phone: '',
    email: '',
    city: '',
    address: '',
    upi_id: '',
    new_password: '',
  })

  const [requestsList, setRequestsList] = useState([])
  const [reqFilter, setReqFilter] = useState('')
  const [reqLoading, setReqLoading] = useState(false)
  const [reqDays, setReqDays] = useState(30)
  const [reqBusyId, setReqBusyId] = useState(null)
  const [collectionForm, setCollectionForm] = useState({
    upi_id: '',
    upi_name: 'DnyansonsDesk',
    bank_details: '',
    whatsapp_number: '918459504084',
  })
  const [settingsBusy, setSettingsBusy] = useState(false)

  useEffect(() => {
    const tok = localStorage.getItem(ADMIN_TOKEN_KEY)
    if (!tok) {
      setChecking(false)
      return
    }
    adminRequest('/api/admin/me')
      .then((res) => setAdmin(res.admin))
      .catch(() => localStorage.removeItem(ADMIN_TOKEN_KEY))
      .finally(() => setChecking(false))
  }, [])

  const loadSalons = async () => {
    setLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams()
      if (query.trim()) qs.set('q', query.trim())
      if (planFilter) qs.set('plan', planFilter)
      if (statusFilter) qs.set('status', statusFilter)
      const res = await adminRequest(`/api/admin/salons?${qs.toString()}`)
      setOverview(res.overview)
      setSalons(res.salons || [])
    } catch (err) {
      if (err.status === 401) {
        localStorage.removeItem(ADMIN_TOKEN_KEY)
        setAdmin(null)
      } else {
        setError(err.message)
      }
    } finally {
      setLoading(false)
    }
  }

  const loadRequests = async () => {
    setReqLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams()
      if (reqFilter) qs.set('status', reqFilter)
      const res = await adminRequest(`/api/admin/subscription-requests?${qs.toString()}`)
      setRequestsList(res.requests || [])
    } catch (err) {
      setError(err.message)
    } finally {
      setReqLoading(false)
    }
  }

  const loadSettings = async () => {
    try {
      const res = await adminRequest('/api/admin/settings')
      if (res.collection) {
        setCollectionForm(res.collection)
      }
    } catch (_) {}
  }

  const saveSettings = async (e) => {
    e.preventDefault()
    setSettingsBusy(true)
    setError('')
    try {
      const res = await adminRequest('/api/admin/settings', {
        method: 'PUT',
        body: collectionForm,
      })
      if (res.collection) setCollectionForm(res.collection)
      setNotice('Saved DnyansonsDesk collection UPI & bank details. Salons now see this in Subscription billing.')
    } catch (err) {
      setError(err.message)
    } finally {
      setSettingsBusy(false)
    }
  }

  const reviewRequest = async (rq, action) => {
    setReqBusyId(rq.id)
    setError('')
    try {
      const res = await adminRequest(`/api/admin/subscription-requests/${rq.id}/review`, {
        method: 'POST',
        body: {
          action,
          days: Number(reqDays) || 30,
          payment_method: rq.payment_method,
          reference_id: rq.reference_id,
          admin_note: action === 'approve' ? `Verified & activated (${Number(reqDays) || 30} days)` : 'Payment reference could not be verified',
        },
      })
      setNotice(res.message)
      loadRequests()
      loadSalons()
    } catch (err) {
      setError(err.message)
    } finally {
      setReqBusyId(null)
    }
  }

  const loadPaymentReport = async () => {
    setRepLoading(true)
    setError('')
    try {
      const qs = new URLSearchParams({ from: repFrom, to: repTo })
      if (repPlan) qs.set('plan', repPlan)
      if (repMethod) qs.set('method', repMethod)
      if (repQuery.trim()) qs.set('q', repQuery.trim())
      const res = await adminRequest(`/api/admin/reports/payments?${qs.toString()}`)
      setPayReport(res)
    } catch (err) {
      if (err.status === 401) {
        localStorage.removeItem(ADMIN_TOKEN_KEY)
        setAdmin(null)
      } else {
        setError(err.message)
      }
    } finally {
      setRepLoading(false)
    }
  }

  const exportPaymentCSV = async () => {
    const tok = localStorage.getItem(ADMIN_TOKEN_KEY) || ''
    const qs = new URLSearchParams({ from: repFrom, to: repTo, format: 'csv' })
    if (repPlan) qs.set('plan', repPlan)
    if (repMethod) qs.set('method', repMethod)
    if (repQuery.trim()) qs.set('q', repQuery.trim())
    const res = await fetch(`/api/admin/reports/payments?${qs.toString()}`, {
      headers: { Authorization: `Bearer ${tok}` },
    })
    if (!res.ok) return
    const blob = await res.blob()
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `admin-payment-report-${repFrom}-to-${repTo}.csv`
    a.click()
    URL.revokeObjectURL(a.href)
  }

  useEffect(() => {
    if (!admin) return
    const t = setTimeout(loadSalons, 150)
    return () => clearTimeout(t)
  }, [admin, query, planFilter, statusFilter])

  useEffect(() => {
    if (!admin || adminTab !== 'requests') return
    loadRequests()
    loadSettings()
  }, [admin, adminTab, reqFilter])

  useEffect(() => {
    if (!admin || adminTab !== 'payments') return
    const t = setTimeout(loadPaymentReport, 150)
    return () => clearTimeout(t)
  }, [admin, adminTab, repFrom, repTo, repPlan, repMethod, repQuery])

  const handleLogin = async (e) => {
    e.preventDefault()
    setLoginErr('')
    setLoginBusy(true)
    try {
      const res = await adminRequest('/api/admin/login', {
        method: 'POST',
        body: loginForm,
        auth: false,
      })
      localStorage.setItem(ADMIN_TOKEN_KEY, res.token)
      setAdmin(res.admin)
    } catch (err) {
      setLoginErr(err.message)
    } finally {
      setLoginBusy(false)
    }
  }

  const signOut = () => {
    localStorage.removeItem(ADMIN_TOKEN_KEY)
    setAdmin(null)
    setSalons([])
    setOverview(null)
  }

  const openManage = async (row) => {
    setManageTarget({ ...row, payments: [] })
    setManageTab('subscription')
    setManageErr('')
    setSubPlan(row.salon.plan_code)
    setSubDays(30)
    setSubMethod('upi')
    setSubRef('')
    setEditForm({
      name: row.salon.name,
      owner_name: row.salon.owner_name,
      phone: row.salon.phone,
      email: row.salon.email,
      city: row.salon.city || '',
      address: row.salon.address || '',
      upi_id: row.salon.upi_id || '',
      new_password: '',
    })
    setManageLoading(true)
    try {
      const detail = await adminRequest(`/api/admin/salons/${row.salon.id}`)
      setManageTarget(detail)
      setSubPlan(detail.salon.plan_code)
    } catch (err) {
      setManageErr(err.message)
    } finally {
      setManageLoading(false)
    }
  }

  const runSubAction = async (action) => {
    if (!manageTarget) return
    setManageBusy(true)
    setManageErr('')
    try {
      await adminRequest(`/api/admin/salons/${manageTarget.salon.id}/subscription`, {
        method: 'PATCH',
        body: {
          action,
          plan_code: subPlan,
          extend_trial_days: 7,
          subscription_days: Number(subDays) || 30,
          payment_method: subMethod || 'admin',
          reference_id: subRef,
        },
      })
      const detail = await adminRequest(`/api/admin/salons/${manageTarget.salon.id}`)
      setManageTarget(detail)
      setSubRef('')
      setNotice(`Updated subscription for ${detail.salon.name} (${detail.subscription.plan_name} • ${detail.subscription.effective_status}).`)
      loadSalons()
    } catch (err) {
      setManageErr(err.message)
    } finally {
      setManageBusy(false)
    }
  }

  const saveSalonEdits = async (e) => {
    e.preventDefault()
    if (!manageTarget) return
    setManageBusy(true)
    setManageErr('')
    try {
      const res = await adminRequest(`/api/admin/salons/${manageTarget.salon.id}`, {
        method: 'PATCH',
        body: editForm,
      })
      const detail = await adminRequest(`/api/admin/salons/${manageTarget.salon.id}`)
      setManageTarget(detail)
      setEditForm((prev) => ({ ...prev, new_password: '' }))
      setNotice(`Saved updates for ${res.salon.name}.`)
      loadSalons()
    } catch (err) {
      setManageErr(err.message)
    } finally {
      setManageBusy(false)
    }
  }

  const deleteSalon = async () => {
    if (!manageTarget) return
    setManageBusy(true)
    setManageErr('')
    try {
      const name = manageTarget.salon.name
      await adminRequest(`/api/admin/salons/${manageTarget.salon.id}`, { method: 'DELETE' })
      setManageTarget(null)
      setNotice(`Deleted salon "${name}".`)
      loadSalons()
    } catch (err) {
      setManageErr(err.message)
    } finally {
      setManageBusy(false)
    }
  }

  const onboardSalon = async (e) => {
    e.preventDefault()
    setCreateBusy(true)
    setCreateErr('')
    try {
      const res = await adminRequest('/api/admin/salons', {
        method: 'POST',
        body: {
          salon_name: createForm.salon_name,
          salon_slug: createForm.salon_slug || toSlug(createForm.salon_name),
          owner_name: createForm.owner_name,
          phone: createForm.phone,
          email: createForm.email,
          password: createForm.password,
          city: createForm.city,
          address: createForm.address,
          plan_code: createForm.plan_code,
          start_mode: createForm.start_mode,
        },
      })
      setShowCreate(false)
      setNotice(`Onboarded "${res.salon.name}" (/s/${res.salon.slug}/login).`)
      setCreateForm({
        salon_name: '',
        salon_slug: '',
        slugEdited: false,
        owner_name: '',
        phone: '',
        email: '',
        password: '',
        city: '',
        address: '',
        plan_code: 'premium',
        start_mode: 'trial',
      })
      loadSalons()
    } catch (err) {
      setCreateErr(err.message)
    } finally {
      setCreateBusy(false)
    }
  }

  if (checking) {
    return (
      <div style={{ minHeight: '100vh', display: 'grid', placeItems: 'center', color: 'var(--ink-muted)' }}>
        Verifying DnyansonsDesk Admin session...
      </div>
    )
  }

  if (!admin) {
    return (
      <div className="auth-page" style={{ justifyContent: 'center', alignItems: 'center' }}>
        <div className="card" style={{ maxWidth: 440, width: '100%', padding: 28, boxShadow: 'var(--shadow-md)' }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 18 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
              <BrandMark />
              <div>
                <div style={{ fontWeight: 700, fontSize: 16 }}>DnyansonsDesk Admin</div>
                <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Platform Salon Management</div>
              </div>
            </div>
            <span className="badge badge-amber"><Shield size={12} /> Admin</span>
          </div>

          {loginErr && <div className="alert-error">{loginErr}</div>}

          <form onSubmit={handleLogin}>
            <div className="field">
              <label>Platform Admin Email</label>
              <input
                type="email"
                className="input"
                placeholder="admin@dnyansonsdesk.in"
                value={loginForm.email}
                onChange={(e) => setLoginForm({ ...loginForm, email: e.target.value })}
                required
              />
            </div>
            <div className="field">
              <label>Admin Password</label>
              <input
                type="password"
                className="input"
                placeholder="Enter admin password"
                value={loginForm.password}
                onChange={(e) => setLoginForm({ ...loginForm, password: e.target.value })}
                required
              />
            </div>
            <button type="submit" className="btn btn-primary" style={{ width: '100%', marginBottom: 10 }} disabled={loginBusy}>
              {loginBusy ? 'Signing in...' : 'Sign In to Admin Panel'}
            </button>
          </form>

          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 10, paddingTop: 12, borderTop: '1px solid var(--border)', flexWrap: 'wrap', gap: 8 }}>
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              onClick={() => setLoginForm({ email: 'admin@dnyansonsdesk.in', password: 'admin123' })}
            >
              Autofill Demo Admin
            </button>
            <button type="button" className="btn btn-secondary btn-sm" onClick={onExitAdmin}>
              <ArrowLeft size={14} /> Salon Login
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div style={{ minHeight: '100vh', background: 'var(--bg)' }}>
      <header
        style={{
          background: 'linear-gradient(90deg, #1b0f18 0%, #301829 100%)',
          color: '#faf3f7',
          padding: '14px 24px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 12,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <BrandMark />
          <div>
            <div style={{ fontWeight: 700, fontSize: 16, display: 'flex', alignItems: 'center', gap: 8 }}>
              DnyansonsDesk Platform Admin
              <span className="badge" style={{ background: 'rgba(196,146,70,0.22)', color: '#f7dba9', fontSize: 11 }}>
                Super Admin
              </span>
            </div>
            <div style={{ fontSize: 12, color: '#cfb9c7' }}>Signed in as {admin.email}</div>
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          <button type="button" className="btn btn-primary btn-sm" onClick={() => { setCreateErr(''); setShowCreate(true) }}>
            <Plus size={14} /> Onboard Salon
          </button>
          <button type="button" className="btn btn-secondary btn-sm" onClick={onExitAdmin}>
            <ArrowLeft size={14} /> Salon Login
          </button>
          <button type="button" className="btn btn-ghost btn-sm" style={{ color: '#e9d8e2' }} onClick={signOut}>
            <LogOut size={14} /> Sign Out
          </button>
        </div>
      </header>

      <main className="content-wrap">
        {error && <div className="alert-error">{error}</div>}
        {notice && (
          <div className="alert-success" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span>{notice}</span>
            <button type="button" className="btn btn-ghost btn-sm" style={{ padding: '2px 8px', minHeight: 'auto' }} onClick={() => setNotice('')}>
              Dismiss
            </button>
          </div>
        )}

        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 18, flexWrap: 'wrap', gap: 12 }}>
          <div className="tabs">
            <button type="button" className={`tab-btn ${adminTab === 'salons' ? 'active' : ''}`} onClick={() => setAdminTab('salons')}>
              <Building2 size={14} /> Salons Directory ({overview?.total_salons || 0})
            </button>
            <button type="button" className={`tab-btn ${adminTab === 'requests' ? 'active' : ''}`} onClick={() => setAdminTab('requests')}>
              <Clock size={14} /> Payment Requests
              {(overview?.pending_requests || 0) > 0 && (
                <span className="badge badge-amber" style={{ marginLeft: 2, padding: '1px 7px', fontSize: 11 }}>
                  {overview.pending_requests}
                </span>
              )}
            </button>
            <button type="button" className={`tab-btn ${adminTab === 'payments' ? 'active' : ''}`} onClick={() => setAdminTab('payments')}>
              <BarChart3 size={14} /> Payment Report
            </button>
          </div>
          {adminTab === 'payments' && (
            <button type="button" className="btn btn-secondary btn-sm" onClick={exportPaymentCSV}>
              <Download size={14} /> Export CSV
            </button>
          )}
        </div>

        {adminTab === 'salons' && (overview?.pending_requests || 0) > 0 && (
          <div
            className="card"
            style={{
              marginBottom: 18,
              borderColor: '#ecc58c',
              background: '#fffaf0',
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: 10,
              padding: '12px 16px',
            }}
          >
            <span style={{ fontSize: 13.5 }}>
              <strong>{overview.pending_requests}</strong> salon payment activation request{overview.pending_requests === 1 ? '' : 's'} waiting for review.
            </span>
            <button type="button" className="btn btn-primary btn-sm" onClick={() => setAdminTab('requests')}>
              Review Payment Requests
            </button>
          </div>
        )}

        {adminTab === 'salons' ? (
          <>
            <div className="grid-4" style={{ marginBottom: 20 }}>
              <div className="card kpi-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="kpi-label">Total Salons</span>
                  <span className="kpi-icon-badge"><Building2 size={16} /></span>
                </div>
                <div className="kpi-value">{overview?.total_salons || 0}</div>
                <div className="kpi-sub">
                  {overview?.expired_salons || 0} expired / locked
                </div>
              </div>

              <div className="card kpi-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="kpi-label">Active Paid</span>
                  <span className="kpi-icon-badge sage"><CreditCard size={16} /></span>
                </div>
                <div className="kpi-value" style={{ color: 'var(--sage)' }}>{overview?.active_salons || 0}</div>
                <div className="kpi-sub">{overview?.trialing_salons || 0} on 7-day trial</div>
              </div>

              <div className="card kpi-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="kpi-label">Monthly MRR</span>
                  <span className="kpi-icon-badge gold"><IndianRupee size={16} /></span>
                </div>
                <div className="kpi-value">{formatINR(overview?.mrr_inr || 0)}</div>
                <div className="kpi-sub">Collected: {formatINR(overview?.collected_revenue_inr || 0)}</div>
              </div>

              <div className="card kpi-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="kpi-label">Platform Usage</span>
                  <span className="kpi-icon-badge"><Users size={16} /></span>
                </div>
                <div className="kpi-value">{overview?.total_appointments || 0}</div>
                <div className="kpi-sub">
                  {overview?.total_customers || 0} clients • {overview?.total_invoices || 0} bills
                </div>
              </div>
            </div>

            <div className="card" style={{ marginBottom: 18, padding: 14, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
              <div style={{ position: 'relative', flex: '1 1 240px', maxWidth: 380 }}>
                <Search size={15} style={{ position: 'absolute', left: 11, top: 12, color: 'var(--ink-muted)' }} />
                <input
                  className="input"
                  style={{ paddingLeft: 34 }}
                  placeholder="Search salon name, ID, owner, city..."
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                />
              </div>

              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                <select className="select" style={{ width: 'auto' }} value={planFilter} onChange={(e) => setPlanFilter(e.target.value)}>
                  <option value="">All Plans</option>
                  <option value="basic">Basic (₹499)</option>
                  <option value="standard">Standard (₹749)</option>
                  <option value="premium">Premium (₹1,499)</option>
                </select>
                <select className="select" style={{ width: 'auto' }} value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                  <option value="">All Statuses</option>
                  <option value="active">Active Paid</option>
                  <option value="trialing">7-Day Trial</option>
                  <option value="expired">Expired</option>
                </select>
              </div>
            </div>

            <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
              {loading ? (
                <div style={{ padding: 24 }}>Loading salons...</div>
              ) : salons.length === 0 ? (
                <div style={{ padding: 36, textAlign: 'center', color: 'var(--ink-muted)' }}>
                  No salons match your search filters.
                </div>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Salon</th>
                        <th>Owner &amp; Contact</th>
                        <th>Plan &amp; Status</th>
                        <th>Usage</th>
                        <th style={{ textAlign: 'right' }}>Sub. Paid</th>
                        <th>Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {salons.map((row) => {
                        const s = row.salon
                        const sub = row.subscription
                        const st = row.stats
                        return (
                          <tr key={s.id}>
                            <td>
                              <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                                {s.logo_url ? (
                                  <img
                                    src={s.logo_url}
                                    alt={`${s.name} logo`}
                                    style={{ width: 36, height: 36, borderRadius: 8, objectFit: 'cover', border: '1px solid var(--border)', flexShrink: 0 }}
                                  />
                                ) : (
                                  <div
                                    style={{
                                      width: 36,
                                      height: 36,
                                      borderRadius: 8,
                                      background: 'var(--accent-soft)',
                                      color: 'var(--accent)',
                                      display: 'grid',
                                      placeItems: 'center',
                                      fontWeight: 700,
                                      flexShrink: 0,
                                    }}
                                  >
                                    {s.name.slice(0, 1).toUpperCase()}
                                  </div>
                                )}
                                <div>
                                  <div style={{ fontWeight: 700 }}>{s.name}</div>
                                  <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                                    <code>/s/{s.slug}/login</code> {s.city ? `• ${s.city}` : ''}
                                  </div>
                                </div>
                              </div>
                            </td>
                            <td>
                              <div style={{ fontWeight: 600 }}>{s.owner_name}</div>
                              <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>{s.email} • {s.phone}</div>
                            </td>
                            <td>
                              <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                                <span style={{ fontWeight: 700 }}>{sub.plan_name} (₹{sub.monthly_price_inr})</span>
                                <span
                                  className={`badge ${
                                    sub.effective_status === 'active'
                                      ? 'badge-sage'
                                      : sub.effective_status === 'trialing'
                                      ? 'badge-amber'
                                      : 'badge-danger'
                                  }`}
                                >
                                  {sub.effective_status}
                                </span>
                              </div>
                              <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginTop: 3 }}>
                                {sub.effective_status === 'trialing' && `${sub.trial_days_remaining}d left in trial`}
                                {sub.effective_status === 'active' && sub.current_period_end && `Until ${new Date(sub.current_period_end).toLocaleDateString('en-IN')}`}
                                {sub.effective_status === 'expired' && 'Access locked'}
                              </div>
                            </td>
                            <td style={{ fontSize: 12.5, color: 'var(--ink-muted)' }}>
                              {st.customers} clients • {st.appointments} appts • {st.invoices} bills
                            </td>
                            <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>
                              {formatINR(st.subscription_paid_inr)}
                            </td>
                            <td>
                              <div style={{ display: 'flex', gap: 6 }}>
                                <button type="button" className="btn btn-primary btn-sm" onClick={() => openManage(row)}>
                                  Manage
                                </button>
                                <a
                                  href={`/s/${s.slug}/login`}
                                  target="_blank"
                                  rel="noreferrer"
                                  className="btn btn-secondary btn-sm"
                                  style={{ textDecoration: 'none' }}
                                  title="Open Salon Login Portal"
                                >
                                  <ExternalLink size={13} />
                                </a>
                              </div>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </>
        ) : adminTab === 'requests' ? (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
            <form className="card" onSubmit={saveSettings}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 10, marginBottom: 14 }}>
                <div>
                  <h3 style={{ margin: 0, fontSize: 17 }}>DnyansonsDesk Collection UPI &amp; Bank Details</h3>
                  <p style={{ margin: '3px 0 0', fontSize: 13, color: 'var(--ink-muted)' }}>
                    Salons see this UPI QR &amp; bank transfer info inside their Subscription billing screen when paying manually.
                  </p>
                </div>
                <button type="submit" className="btn btn-primary btn-sm" disabled={settingsBusy}>
                  <Save size={14} /> {settingsBusy ? 'Saving...' : 'Save Collection Settings'}
                </button>
              </div>

              <div className="grid-3" style={{ gap: 12 }}>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>Collection UPI ID</label>
                  <input
                    className="input"
                    placeholder="e.g. dnyansons@okaxis"
                    value={collectionForm.upi_id}
                    onChange={(e) => setCollectionForm({ ...collectionForm, upi_id: e.target.value.trim() })}
                  />
                </div>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>Payee Display Name</label>
                  <input
                    className="input"
                    placeholder="DnyansonsDesk"
                    value={collectionForm.upi_name}
                    onChange={(e) => setCollectionForm({ ...collectionForm, upi_name: e.target.value })}
                  />
                </div>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>WhatsApp Collection Number</label>
                  <input
                    className="input"
                    placeholder="918459504084"
                    value={collectionForm.whatsapp_number}
                    onChange={(e) => setCollectionForm({ ...collectionForm, whatsapp_number: e.target.value.replace(/\D/g, '') })}
                  />
                </div>
              </div>

              <div className="field" style={{ marginTop: 12, marginBottom: 0 }}>
                <label>Bank Transfer Details (Optional — shown below QR for IMPS / NEFT)</label>
                <input
                  className="input"
                  placeholder="e.g. HDFC Bank • A/C 502000... • IFSC HDFC000..."
                  value={collectionForm.bank_details}
                  onChange={(e) => setCollectionForm({ ...collectionForm, bank_details: e.target.value })}
                />
              </div>
            </form>

            <div className="card" style={{ padding: 14, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                <span style={{ fontWeight: 700, fontSize: 15 }}>Salon Payment Claims</span>
                <select className="select" style={{ width: 'auto' }} value={reqFilter} onChange={(e) => setReqFilter(e.target.value)}>
                  <option value="">All Requests</option>
                  <option value="pending">Pending Only</option>
                  <option value="approved">Approved</option>
                  <option value="rejected">Rejected</option>
                </select>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <label style={{ fontSize: 13, color: 'var(--ink-muted)' }}>Activate Days:</label>
                <input
                  type="number"
                  min={1}
                  max={365}
                  className="input"
                  style={{ width: 84, padding: '6px 10px' }}
                  value={reqDays}
                  onChange={(e) => setReqDays(e.target.value)}
                />
              </div>
            </div>

            <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
              {reqLoading ? (
                <div style={{ padding: 24, color: 'var(--ink-muted)' }}>Loading payment activation requests...</div>
              ) : requestsList.length === 0 ? (
                <div style={{ padding: 28, textAlign: 'center', color: 'var(--ink-muted)' }}>
                  No payment requests found for this filter.
                </div>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Salon &amp; Owner</th>
                        <th>Plan &amp; Amount</th>
                        <th>Method &amp; UTR / Ref</th>
                        <th>Note</th>
                        <th>Status</th>
                        <th>Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {requestsList.map((rq) => {
                        const confirmUrl = buildCustomerWhatsAppUrl(
                          rq.owner_phone,
                          `Hello ${rq.owner_name || ''}, your DnyansonsDesk ${rq.plan_code.toUpperCase()} subscription for "${rq.salon_name}" (Ref: ${rq.reference_id}) is now ACTIVE! Sign in at /s/${rq.salon_slug}/login.`
                        )
                        return (
                          <tr key={rq.id}>
                            <td>
                              <div style={{ fontWeight: 700 }}>{rq.salon_name}</div>
                              <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                                <code>/s/{rq.salon_slug}/login</code> • {rq.owner_name} ({rq.owner_phone})
                              </div>
                            </td>
                            <td>
                              <div style={{ fontWeight: 700, textTransform: 'capitalize' }}>{rq.plan_code}</div>
                              <div className="tabular" style={{ fontWeight: 700, color: 'var(--sage)' }}>{formatINR(rq.amount_inr)}</div>
                            </td>
                            <td>
                              <div className="tabular" style={{ fontWeight: 600 }}>{rq.reference_id}</div>
                              <div style={{ fontSize: 11.5, color: 'var(--ink-muted)', textTransform: 'uppercase' }}>
                                {rq.payment_method.replace('_', ' ')} • {new Date(rq.created_at).toLocaleDateString('en-IN')}
                              </div>
                            </td>
                            <td style={{ fontSize: 12.5, color: 'var(--ink-muted)', maxWidth: 200 }}>
                              {rq.note || rq.admin_note || '—'}
                            </td>
                            <td>
                              <span
                                className={`badge ${
                                  rq.status === 'approved'
                                    ? 'badge-sage'
                                    : rq.status === 'rejected'
                                    ? 'badge-danger'
                                    : 'badge-amber'
                                }`}
                              >
                                {rq.status}
                              </span>
                            </td>
                            <td>
                              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                                {rq.status === 'pending' && (
                                  <>
                                    <button
                                      type="button"
                                      className="btn btn-primary btn-sm"
                                      disabled={reqBusyId === rq.id}
                                      onClick={() => reviewRequest(rq, 'approve')}
                                    >
                                      <CheckCircle2 size={13} /> Activate ({Number(reqDays) || 30}d)
                                    </button>
                                    <button
                                      type="button"
                                      className="btn btn-ghost btn-sm"
                                      style={{ color: 'var(--danger)' }}
                                      disabled={reqBusyId === rq.id}
                                      onClick={() => reviewRequest(rq, 'reject')}
                                    >
                                      <X size={13} /> Reject
                                    </button>
                                  </>
                                )}
                                {confirmUrl && (
                                  <a
                                    href={confirmUrl}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="btn btn-whatsapp btn-sm"
                                    title="Send confirmation on WhatsApp"
                                  >
                                    <MessageCircle size={13} /> WhatsApp
                                  </a>
                                )}
                              </div>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
            <div className="card" style={{ padding: 14, display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <input type="date" className="input" style={{ width: 'auto' }} value={repFrom} onChange={(e) => setRepFrom(e.target.value)} />
                <span style={{ color: 'var(--ink-muted)' }}>to</span>
                <input type="date" className="input" style={{ width: 'auto' }} value={repTo} onChange={(e) => setRepTo(e.target.value)} />
              </div>

              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', flex: '1 1 320px', justifyContent: 'flex-end' }}>
                <input
                  className="input"
                  style={{ maxWidth: 220 }}
                  placeholder="Filter salon or ref ID..."
                  value={repQuery}
                  onChange={(e) => setRepQuery(e.target.value)}
                />
                <select className="select" style={{ width: 'auto' }} value={repPlan} onChange={(e) => setRepPlan(e.target.value)}>
                  <option value="">All Plans</option>
                  <option value="basic">Basic (₹499)</option>
                  <option value="standard">Standard (₹749)</option>
                  <option value="premium">Premium (₹1,499)</option>
                </select>
                <select className="select" style={{ width: 'auto' }} value={repMethod} onChange={(e) => setRepMethod(e.target.value)}>
                  <option value="">All Methods</option>
                  <option value="upi">UPI</option>
                  <option value="bank_transfer">Bank Transfer</option>
                  <option value="whatsapp">WhatsApp</option>
                  <option value="cash">Cash</option>
                  <option value="card">Card</option>
                  <option value="netbanking">NetBanking</option>
                  <option value="admin">Admin</option>
                </select>
              </div>
            </div>

            {repLoading || !payReport ? (
              <div className="card">Loading subscription payment report...</div>
            ) : (
              <>
                <div className="grid-4">
                  <div className="card kpi-card">
                    <div className="kpi-label">Total Collected (Range)</div>
                    <div className="kpi-value" style={{ color: 'var(--sage)' }}>{formatINR(payReport.summary?.total_collected_inr || 0)}</div>
                    <div className="kpi-sub">{payReport.from} to {payReport.to}</div>
                  </div>
                  <div className="card kpi-card">
                    <div className="kpi-label">Subscription Payments</div>
                    <div className="kpi-value">{payReport.summary?.total_transactions || 0}</div>
                    <div className="kpi-sub">Avg ticket: {formatINR(payReport.summary?.avg_payment_inr || 0)}</div>
                  </div>
                  <div className="card kpi-card">
                    <div className="kpi-label">Active Monthly MRR</div>
                    <div className="kpi-value">{formatINR(payReport.summary?.mrr_inr || 0)}</div>
                    <div className="kpi-sub">{payReport.summary?.active_paid_salons || 0} active paid salons</div>
                  </div>
                  <div className="card kpi-card">
                    <div className="kpi-label">Top Plan Revenue</div>
                    <div className="kpi-value" style={{ fontSize: 22 }}>
                      {(() => {
                        const top = [...(payReport.by_plan || [])].sort((a, b) => b.amount_inr - a.amount_inr)[0]
                        return top && top.amount_inr > 0 ? `${top.plan_name} (${formatINR(top.amount_inr)})` : '—'
                      })()}
                    </div>
                  </div>
                </div>

                {(payReport.by_month || []).length > 0 && (
                  <div className="card">
                    <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Monthly Subscription Collections</h3>
                    <div className="chart-scroll">
                      <div className="chart-bars">
                        {(() => {
                          const maxAmt = Math.max(1, ...payReport.by_month.map((m) => m.amount_inr || 0))
                          return payReport.by_month.map((m) => {
                            const pct = Math.round(((m.amount_inr || 0) / maxAmt) * 100)
                            return (
                              <div key={m.month} className="chart-bar-col" title={`${m.month_label}: ${formatINR(m.amount_inr)} (${m.transactions} tx)`}>
                                <div className="chart-bar" style={{ height: `${Math.max(pct, m.amount_inr > 0 ? 8 : 2)}%` }} />
                                <span className="chart-bar-label">{m.month_label}</span>
                              </div>
                            )
                          })
                        })()}
                      </div>
                    </div>
                  </div>
                )}

                <div className="grid-2">
                  <div className="card">
                    <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Revenue by Plan</h3>
                    <div className="table-wrap">
                      <table>
                        <thead>
                          <tr>
                            <th>Plan</th>
                            <th style={{ textAlign: 'right' }}>Payments</th>
                            <th style={{ textAlign: 'right' }}>Collected</th>
                          </tr>
                        </thead>
                        <tbody>
                          {(payReport.by_plan || []).map((p) => (
                            <tr key={p.plan_code}>
                              <td style={{ fontWeight: 700 }}>{p.plan_name}</td>
                              <td className="tabular" style={{ textAlign: 'right' }}>{p.transactions}</td>
                              <td className="tabular" style={{ textAlign: 'right', fontWeight: 700, color: 'var(--sage)' }}>{formatINR(p.amount_inr)}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </div>

                  <div className="card">
                    <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>Revenue by Payment Method</h3>
                    {(payReport.by_method || []).length === 0 ? (
                      <div style={{ fontSize: 13.5, color: 'var(--ink-muted)' }}>No subscription payments in selected date range.</div>
                    ) : (
                      <div className="table-wrap">
                        <table>
                          <thead>
                            <tr>
                              <th>Method</th>
                              <th style={{ textAlign: 'right' }}>Payments</th>
                              <th style={{ textAlign: 'right' }}>Collected</th>
                            </tr>
                          </thead>
                          <tbody>
                            {payReport.by_method.map((m) => (
                              <tr key={m.method}>
                                <td style={{ textTransform: 'uppercase', fontWeight: 700 }}>{m.method}</td>
                                <td className="tabular" style={{ textAlign: 'right' }}>{m.transactions}</td>
                                <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(m.amount_inr)}</td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    )}
                  </div>
                </div>

                <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
                  <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border)', fontWeight: 700 }}>
                    Subscription Payment Ledger ({(payReport.payments || []).length})
                  </div>
                  {(payReport.payments || []).length === 0 ? (
                    <div style={{ padding: 28, textAlign: 'center', color: 'var(--ink-muted)' }}>
                      No subscription payments match these filters.
                    </div>
                  ) : (
                    <div className="table-wrap">
                      <table>
                        <thead>
                          <tr>
                            <th>Date</th>
                            <th>Reference ID</th>
                            <th>Salon</th>
                            <th>Plan</th>
                            <th>Method</th>
                            <th>Billing Period</th>
                            <th style={{ textAlign: 'right' }}>Amount</th>
                          </tr>
                        </thead>
                        <tbody>
                          {payReport.payments.map((p) => (
                            <tr key={p.id}>
                              <td className="tabular">{p.paid_date}</td>
                              <td className="tabular" style={{ fontWeight: 600 }}>{p.reference_id}</td>
                              <td>
                                <div style={{ fontWeight: 600 }}>{p.salon_name}</div>
                                <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}><code>{p.salon_slug}</code></div>
                              </td>
                              <td>
                                <span className="badge badge-rose" style={{ textTransform: 'capitalize' }}>{p.plan_code}</span>
                              </td>
                              <td style={{ textTransform: 'uppercase', fontWeight: 600 }}>{p.payment_method}</td>
                              <td className="tabular" style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                                {new Date(p.period_start).toLocaleDateString('en-IN')} – {new Date(p.period_end).toLocaleDateString('en-IN')}
                              </td>
                              <td className="tabular" style={{ textAlign: 'right', fontWeight: 700, color: 'var(--sage)' }}>
                                {formatINR(p.amount_inr)}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              </>
            )}
          </div>
        )}
      </main>

      {showCreate && (
        <Modal title="Onboard New Salon" subtitle="Create a salon account with its own login and plan." wide onClose={() => setShowCreate(false)}>
          {createErr && <div className="alert-error">{createErr}</div>}
          <form onSubmit={onboardSalon}>
            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Salon Name *</label>
                <input
                  className="input"
                  value={createForm.salon_name}
                  onChange={(e) => {
                    const name = e.target.value
                    setCreateForm((prev) => ({
                      ...prev,
                      salon_name: name,
                      salon_slug: prev.slugEdited ? prev.salon_slug : toSlug(name),
                    }))
                  }}
                  required
                />
              </div>
              <div className="field">
                <label>Salon ID / Slug *</label>
                <input
                  className="input"
                  value={createForm.salon_slug}
                  onChange={(e) =>
                    setCreateForm({
                      ...createForm,
                      slugEdited: true,
                      salon_slug: e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, ''),
                    })
                  }
                  required
                />
              </div>
            </div>

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Owner Name *</label>
                <input className="input" value={createForm.owner_name} onChange={(e) => setCreateForm({ ...createForm, owner_name: e.target.value })} required />
              </div>
              <div className="field">
                <label>Phone *</label>
                <input className="input" value={createForm.phone} onChange={(e) => setCreateForm({ ...createForm, phone: e.target.value })} required />
              </div>
            </div>

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Owner Login Email *</label>
                <input type="email" className="input" value={createForm.email} onChange={(e) => setCreateForm({ ...createForm, email: e.target.value })} required />
              </div>
              <div className="field">
                <label>Initial Password (min 6 chars) *</label>
                <input type="password" minLength={6} className="input" value={createForm.password} onChange={(e) => setCreateForm({ ...createForm, password: e.target.value })} required />
              </div>
            </div>

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>Plan *</label>
                <select className="select" value={createForm.plan_code} onChange={(e) => setCreateForm({ ...createForm, plan_code: e.target.value })}>
                  <option value="basic">Basic — ₹499/mo</option>
                  <option value="standard">Standard — ₹749/mo</option>
                  <option value="premium">Premium — ₹1,499/mo</option>
                </select>
              </div>
              <div className="field">
                <label>Initial Access *</label>
                <select className="select" value={createForm.start_mode} onChange={(e) => setCreateForm({ ...createForm, start_mode: e.target.value })}>
                  <option value="trial">7-Day Free Trial</option>
                  <option value="active">Active Paid (30 Days)</option>
                </select>
              </div>
            </div>

            <div className="grid-2" style={{ gap: 12 }}>
              <div className="field">
                <label>City</label>
                <input className="input" value={createForm.city} onChange={(e) => setCreateForm({ ...createForm, city: e.target.value })} />
              </div>
              <div className="field">
                <label>Address</label>
                <input className="input" value={createForm.address} onChange={(e) => setCreateForm({ ...createForm, address: e.target.value })} />
              </div>
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" className="btn btn-secondary" onClick={() => setShowCreate(false)}>Cancel</button>
              <button type="submit" className="btn btn-primary" disabled={createBusy}>
                {createBusy ? 'Onboarding...' : 'Create Salon Account'}
              </button>
            </div>
          </form>
        </Modal>
      )}

      {manageTarget && (
        <Modal
          title={`Manage — ${manageTarget.salon.name}`}
          subtitle={`Salon ID: ${manageTarget.salon.slug} • Current: ${manageTarget.subscription.plan_name} (${manageTarget.subscription.effective_status})`}
          wide
          onClose={() => setManageTarget(null)}
        >
          {manageErr && <div className="alert-error">{manageErr}</div>}

          <div className="tabs" style={{ marginBottom: 16 }}>
            <button type="button" className={`tab-btn ${manageTab === 'subscription' ? 'active' : ''}`} onClick={() => setManageTab('subscription')}>
              Subscription &amp; Trial
            </button>
            <button type="button" className={`tab-btn ${manageTab === 'edit' ? 'active' : ''}`} onClick={() => setManageTab('edit')}>
              Details &amp; Password
            </button>
            <button type="button" className={`tab-btn ${manageTab === 'danger' ? 'active' : ''}`} onClick={() => setManageTab('danger')}>
              Danger Zone
            </button>
          </div>

          {manageLoading ? (
            <div>Loading salon details...</div>
          ) : manageTab === 'subscription' ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>Plan Tier</label>
                  <select className="select" value={subPlan} onChange={(e) => setSubPlan(e.target.value)}>
                    <option value="basic">Basic — ₹499/mo (Booking + customers)</option>
                    <option value="standard">Standard — ₹749/mo (Booking + billing + reports)</option>
                    <option value="premium">Premium — ₹1,499/mo (All modules + staff)</option>
                  </select>
                </div>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>Activation Days (1–365)</label>
                  <input
                    type="number"
                    min={1}
                    max={365}
                    className="input"
                    value={subDays}
                    onChange={(e) => setSubDays(e.target.value)}
                  />
                </div>
              </div>

              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>Collection Method</label>
                  <select className="select" value={subMethod} onChange={(e) => setSubMethod(e.target.value)}>
                    <option value="upi">UPI (GPay / PhonePe / Paytm)</option>
                    <option value="bank_transfer">Bank Transfer (IMPS / NEFT)</option>
                    <option value="whatsapp">WhatsApp Settlement</option>
                    <option value="cash">Cash</option>
                    <option value="admin">Admin</option>
                  </select>
                </div>
                <div className="field" style={{ marginBottom: 0 }}>
                  <label>UTR / Reference (Optional)</label>
                  <input
                    className="input"
                    placeholder="Auto ADM-<id>-<ts> if blank"
                    value={subRef}
                    onChange={(e) => setSubRef(e.target.value)}
                  />
                </div>
              </div>

              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                <button type="button" className="btn btn-primary btn-sm" disabled={manageBusy} onClick={() => runSubAction('activate')}>
                  <CheckCircle2 size={14} /> Activate ({Number(subDays) || 30} Days)
                </button>
                <button type="button" className="btn btn-secondary btn-sm" disabled={manageBusy} onClick={() => runSubAction('extend_trial')}>
                  <Clock size={14} /> Extend Trial (+7 Days)
                </button>
                <button type="button" className="btn btn-secondary btn-sm" disabled={manageBusy} onClick={() => runSubAction('change_plan')}>
                  Switch Plan Only
                </button>
                <button type="button" className="btn btn-ghost btn-sm" style={{ color: 'var(--danger)' }} disabled={manageBusy} onClick={() => runSubAction('expire')}>
                  <Ban size={14} /> Expire / Suspend
                </button>
                {buildCustomerWhatsAppUrl(
                  manageTarget.salon.phone,
                  `Hello ${manageTarget.salon.owner_name || ''}, your DnyansonsDesk ${manageTarget.subscription.plan_name} workspace for "${manageTarget.salon.name}" is active (/s/${manageTarget.salon.slug}/login).`
                ) && (
                  <a
                    href={buildCustomerWhatsAppUrl(
                      manageTarget.salon.phone,
                      `Hello ${manageTarget.salon.owner_name || ''}, your DnyansonsDesk ${manageTarget.subscription.plan_name} workspace for "${manageTarget.salon.name}" is active (/s/${manageTarget.salon.slug}/login).`
                    )}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="btn btn-whatsapp btn-sm"
                  >
                    <MessageCircle size={14} /> WhatsApp Owner
                  </a>
                )}
              </div>

              <div>
                <h4 style={{ margin: '6px 0 8px' }}>Subscription Payments ({(manageTarget.payments || []).length})</h4>
                {(manageTarget.payments || []).length === 0 ? (
                  <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>No paid subscription transactions yet.</div>
                ) : (
                  <div className="table-wrap">
                    <table>
                      <thead>
                        <tr>
                          <th>Reference</th>
                          <th>Plan</th>
                          <th>Method</th>
                          <th>Period</th>
                          <th style={{ textAlign: 'right' }}>Amount</th>
                        </tr>
                      </thead>
                      <tbody>
                        {manageTarget.payments.map((p) => (
                          <tr key={p.id}>
                            <td className="tabular">{p.reference_id}</td>
                            <td style={{ textTransform: 'capitalize' }}>{p.plan_code}</td>
                            <td style={{ textTransform: 'uppercase' }}>{p.payment_method}</td>
                            <td className="tabular" style={{ fontSize: 12 }}>
                              {new Date(p.period_start).toLocaleDateString('en-IN')} – {new Date(p.period_end).toLocaleDateString('en-IN')}
                            </td>
                            <td className="tabular" style={{ textAlign: 'right', fontWeight: 700 }}>{formatINR(p.amount_inr)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>
            </div>
          ) : manageTab === 'edit' ? (
            <form onSubmit={saveSalonEdits}>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>Salon Name *</label>
                  <input className="input" value={editForm.name} onChange={(e) => setEditForm({ ...editForm, name: e.target.value })} required />
                </div>
                <div className="field">
                  <label>Owner Name *</label>
                  <input className="input" value={editForm.owner_name} onChange={(e) => setEditForm({ ...editForm, owner_name: e.target.value })} required />
                </div>
              </div>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>Phone *</label>
                  <input className="input" value={editForm.phone} onChange={(e) => setEditForm({ ...editForm, phone: e.target.value })} required />
                </div>
                <div className="field">
                  <label>Login / Contact Email *</label>
                  <input type="email" className="input" value={editForm.email} onChange={(e) => setEditForm({ ...editForm, email: e.target.value })} required />
                </div>
              </div>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>City</label>
                  <input className="input" value={editForm.city} onChange={(e) => setEditForm({ ...editForm, city: e.target.value })} />
                </div>
                <div className="field">
                  <label>Merchant UPI ID</label>
                  <input className="input" value={editForm.upi_id} onChange={(e) => setEditForm({ ...editForm, upi_id: e.target.value.toLowerCase().trim() })} />
                </div>
              </div>
              <div className="field">
                <label>Address</label>
                <input className="input" value={editForm.address} onChange={(e) => setEditForm({ ...editForm, address: e.target.value })} />
              </div>
              <div className="field">
                <label style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                  <KeyRound size={14} /> Reset Owner Login Password (optional)
                </label>
                <input
                  type="password"
                  minLength={editForm.new_password ? 6 : undefined}
                  className="input"
                  placeholder="Leave blank to keep existing password"
                  value={editForm.new_password}
                  onChange={(e) => setEditForm({ ...editForm, new_password: e.target.value })}
                />
              </div>
              <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
                <button type="submit" className="btn btn-primary" disabled={manageBusy}>
                  <Save size={15} /> {manageBusy ? 'Saving...' : 'Save Salon Updates'}
                </button>
              </div>
            </form>
          ) : (
            <div style={{ border: '1px solid #ecc4c4', background: 'var(--danger-soft)', borderRadius: 12, padding: 18 }}>
              <h4 style={{ margin: '0 0 6px', color: 'var(--danger)' }}>Delete Salon Account</h4>
              <p style={{ margin: '0 0 14px', fontSize: 13.5, color: '#6b2020' }}>
                Permanently deletes <strong>{manageTarget.salon.name}</strong> and all of its customers, appointments, services, staff, and invoices. This cannot be undone.
              </p>
              <button type="button" className="btn btn-primary" style={{ background: 'var(--danger)' }} disabled={manageBusy} onClick={deleteSalon}>
                <Trash2 size={15} /> {manageBusy ? 'Deleting...' : 'Permanently Delete Salon'}
              </button>
            </div>
          )}
        </Modal>
      )}
    </div>
  )
}
