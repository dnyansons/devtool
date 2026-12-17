import React, { useEffect, useRef, useState } from 'react'
import {
  ArrowRight,
  BarChart3,
  Calendar,
  Check,
  CheckCircle2,
  Clock,
  ExternalLink,
  Headphones,
  Lock,
  Mail,
  Menu,
  MessageCircle,
  Phone,
  QrCode,
  Receipt,
  Scissors,
  Send,
  ShieldCheck,
  Sparkles,
  UserCheck,
  Users,
  X,
  Zap,
} from 'lucide-react'
import { apiRequest } from '../api/client'
import { SUPPORT_CONTACT, buildWhatsAppUrl } from '../contact'
import BrandMark from '../components/BrandMark'
import { useAuth } from '../context/AuthContext'

const DEMO_SALONS = [
  {
    slug: 'luxe-aura',
    name: 'Luxe Aura Salon & Spa',
    email: 'owner@luxeaura.in',
    plan: 'Premium • ₹1,499/mo',
    badge: 'badge-sage',
    note: 'All modules + staff commissions',
  },
  {
    slug: 'urban-trim',
    name: 'Urban Trim Studio',
    email: 'owner@urbantrim.in',
    plan: 'Standard • 7-Day Trial',
    badge: 'badge-amber',
    note: 'Booking + billing + reports',
  },
  {
    slug: 'glow-grace',
    name: 'Glow & Grace Parlour',
    email: 'owner@glowgrace.in',
    plan: 'Basic • ₹499/mo',
    badge: 'badge-rose',
    note: 'Booking + customers',
  },
  {
    slug: 'heritage-blades',
    name: 'Heritage Blades Grooming',
    email: 'owner@heritage.in',
    plan: 'Trial Expired',
    badge: 'badge-danger',
    note: 'Shows 7-day trial paywall',
  },
]

const FALLBACK_PLANS = [
  {
    code: 'basic',
    name: 'Basic',
    monthly_price_inr: 499,
    summary: 'Booking + customers for growing solo studios',
    features: [
      'Separate salon login portal (/s/your-salon/login)',
      'Appointment calendar with double-booking checks',
      'Customer database, visit history & search',
      'Dynamic service categories & menu pricing',
      'Custom salon logo & business profile',
    ],
  },
  {
    code: 'standard',
    name: 'Standard',
    monthly_price_inr: 749,
    popular: true,
    summary: 'Booking + billing + reports for busy desks',
    features: [
      'Everything in Basic plan',
      'Invoicing & live payment status tracking',
      'Customer UPI / online QR payment scanner',
      'Printable GST/service salon receipts',
      'Daily & monthly sales reports + CSV export',
    ],
  },
  {
    code: 'premium',
    name: 'Premium',
    monthly_price_inr: 1499,
    summary: 'All modules + staff management & commissions',
    features: [
      'Everything in Standard plan',
      'Staff profiles, specialties & availability',
      'Automatic stylist commission calculation',
      'Staff payout & productivity tracking',
      'Priority WhatsApp onboarding & support',
    ],
  },
]

const MVP_FEATURES = [
  {
    icon: BarChart3,
    tag: 'Dashboard',
    title: 'Daily Sales & Desk Pulse',
    desc: 'See today’s revenue, completed appointments, active trial countdown, and walk-in bookings at a glance.',
  },
  {
    icon: Calendar,
    tag: 'Booking',
    title: 'Smart Appointment Calendar',
    desc: 'Manage daily slots across stylists with automatic overlap checks and fast status transitions.',
  },
  {
    icon: Users,
    tag: 'Customers',
    title: 'Client History & Contacts',
    desc: 'Track every guest’s phone number, past visits, total spend, and service notes in one searchable profile.',
  },
  {
    icon: Scissors,
    tag: 'Services',
    title: 'Dynamic Categories & Menu',
    desc: 'Launch with Haircut, Facial & Grooming or create custom service categories dynamically as you expand.',
  },
  {
    icon: QrCode,
    tag: 'Billing + UPI',
    title: 'Invoices & Customer UPI QR',
    desc: 'Generate clean itemized invoices and show an instant scannable UPI QR code for effortless online payment.',
  },
  {
    icon: UserCheck,
    tag: 'Staff & Reports',
    title: 'Commissions & Monthly CSV',
    desc: 'Track stylist commission percentages accurately alongside daily and monthly revenue exports.',
  },
]

const WHATSAPP_TOPICS = [
  {
    label: 'Book 10-Min Live Demo',
    text: 'Hi! Could we schedule a quick 10-minute live demo of DnyansonsDesk for my salon?',
  },
  {
    label: 'Plan Advice (₹499–₹1,499)',
    text: 'Hi! Can you help me pick between Basic (₹499), Standard (₹749), and Premium (₹1,499) for my salon team?',
  },
  {
    label: 'UPI QR & Billing Setup',
    text: 'Hi! I would like to know how customer UPI QR billing and receipts work in DnyansonsDesk.',
  },
  {
    label: 'Onboarding & Logo Setup',
    text: 'Hi! I started a 7-day trial and need help uploading our salon logo and importing our service menu.',
  },
]

function extractSlugFromPath() {
  const m = window.location.pathname.match(/^\/s\/([a-z0-9-]+)(?:\/login)?$/i)
  if (m && m[1]) return m[1].toLowerCase()
  const params = new URLSearchParams(window.location.search)
  return (params.get('salon') || '').toLowerCase()
}

function toSlug(name) {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 38)
}

const SHOWCASE_SLUGS = ['luxe-aura', 'blush-shear', 'urban-trim', 'glow-grace']

export default function AuthPage({ onOpenAdmin, onOpenLegal }) {
  const { login, register } = useAuth()
  const initialSlug = extractSlugFromPath()
  const authCardRef = useRef(null)

  const [mode, setMode] = useState('login')
  const [plans, setPlans] = useState([])
  const [portalSalon, setPortalSalon] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [mobileNavOpen, setMobileNavOpen] = useState(false)
  const [showcaseIdx, setShowcaseIdx] = useState(0)

  const [loginForm, setLoginForm] = useState({
    salon_slug: initialSlug,
    email: '',
    password: '',
  })

  const [regForm, setRegForm] = useState({
    salon_name: '',
    salon_slug: '',
    slugEdited: false,
    owner_name: '',
    phone: '',
    city: '',
    address: '',
    email: '',
    password: '',
    plan_code: 'standard',
  })

  const [waForm, setWaForm] = useState({
    name: '',
    salon: '',
    city: '',
    plan: 'Standard (₹749/mo)',
    message: 'Hi! I would like a quick demo and setup help for DnyansonsDesk.',
  })
  const [waLaunchedUrl, setWaLaunchedUrl] = useState('')

  useEffect(() => {
    apiRequest('/api/public/plans', { auth: false })
      .then((res) => setPlans(res.plans || []))
      .catch(() => {})
  }, [])

  useEffect(() => {
    const id = setInterval(() => {
      setShowcaseIdx((prev) => (prev + 1) % SHOWCASE_SLUGS.length)
    }, 2600)
    return () => clearInterval(id)
  }, [])

  useEffect(() => {
    const nodes = Array.from(document.querySelectorAll('[data-reveal]'))
    if (nodes.length === 0) return
    if (typeof IntersectionObserver === 'undefined') {
      nodes.forEach((n) => n.classList.add('is-visible'))
      return
    }
    const obs = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-visible')
            obs.unobserve(entry.target)
          }
        })
      },
      { threshold: 0.08, rootMargin: '0px 0px -30px 0px' }
    )
    nodes.forEach((n) => obs.observe(n))
    const safety = setTimeout(() => {
      nodes.forEach((n) => n.classList.add('is-visible'))
    }, 1800)
    return () => {
      clearTimeout(safety)
      obs.disconnect()
    }
  }, [plans.length])

  useEffect(() => {
    if (!loginForm.salon_slug || loginForm.salon_slug.length < 3) {
      setPortalSalon(null)
      return
    }
    let cancelled = false
    apiRequest(`/api/public/salon/${encodeURIComponent(loginForm.salon_slug)}`, { auth: false })
      .then((res) => {
        if (!cancelled) setPortalSalon(res)
      })
      .catch(() => {
        if (!cancelled) setPortalSalon(null)
      })
    return () => {
      cancelled = true
    }
  }, [loginForm.salon_slug])

  const scrollToAuthCard = () => {
    if (authCardRef.current) {
      authCardRef.current.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  }

  const startTrialWithPlan = (planCode) => {
    setError('')
    setNotice('')
    setMode('register')
    if (planCode) {
      setRegForm((prev) => ({ ...prev, plan_code: planCode }))
    }
    scrollToAuthCard()
  }

  const fillDemo = (demo) => {
    setMode('login')
    setError('')
    setNotice(`Demo credentials filled for ${demo.name}. Click "Sign In to Salon" to explore.`)
    setLoginForm({
      salon_slug: demo.slug,
      email: demo.email,
      password: 'salon123',
    })
    window.history.replaceState({}, '', `/s/${demo.slug}/login`)
    scrollToAuthCard()
  }

  const handleLogin = async (e) => {
    e.preventDefault()
    setError('')
    setNotice('')
    setBusy(true)
    try {
      await login(loginForm)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const handleRegister = async (e) => {
    e.preventDefault()
    setError('')
    setNotice('')
    setBusy(true)
    try {
      await register({
        salon_name: regForm.salon_name,
        salon_slug: regForm.salon_slug || toSlug(regForm.salon_name),
        owner_name: regForm.owner_name,
        phone: regForm.phone,
        city: regForm.city,
        address: regForm.address,
        email: regForm.email,
        password: regForm.password,
        plan_code: regForm.plan_code,
      })
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const handleWhatsAppSubmit = (e) => {
    e.preventDefault()
    const lines = [
      'Hello DnyansonsDesk Team,',
      waForm.name ? `Name: ${waForm.name}` : null,
      waForm.salon ? `Salon: ${waForm.salon}` : null,
      waForm.city ? `City: ${waForm.city}` : null,
      `Interested Plan: ${waForm.plan}`,
      `Message: ${waForm.message || 'Interested in 7-day free trial and onboarding demo.'}`,
    ].filter(Boolean)
    const url = buildWhatsAppUrl(lines.join('\n'))
    setWaLaunchedUrl(url)
    window.open(url, '_blank', 'noopener,noreferrer')
  }

  const displayPlans = plans.length > 0 ? plans : FALLBACK_PLANS
  const activePreviewSlug =
    (mode === 'register' ? regForm.salon_slug : loginForm.salon_slug) || SHOWCASE_SLUGS[showcaseIdx]

  return (
    <div className="auth-page">
      <div className="hero-ambient-orb orb-rose" aria-hidden="true" />
      <div className="hero-ambient-orb orb-gold" aria-hidden="true" />

      {/* Sticky Glass Home Navbar */}
      <header className="home-nav">
        <div className="home-nav-inner">
          <a
            href="#top"
            style={{ display: 'flex', alignItems: 'center', gap: 10, textDecoration: 'none', color: 'inherit', minWidth: 0 }}
            onClick={() => setMobileNavOpen(false)}
          >
            <BrandMark />
            <div style={{ minWidth: 0 }}>
              <div style={{ fontWeight: 700, fontSize: 16, lineHeight: 1.1 }}>DnyansonsDesk</div>
              <div className="home-nav-subtitle" style={{ fontSize: 11.5, color: 'var(--ink-muted)' }}>
                Salon Management SaaS
              </div>
            </div>
          </a>

          <nav className="home-nav-links" aria-label="Home sections">
            <a className="home-nav-link" href="#features">
              Features
            </a>
            <a className="home-nav-link" href="#subscription">
              Subscription
            </a>
            <a className="home-nav-link" href="#demos">
              Demo Salons
            </a>
            <a className="home-nav-link" href="#contact">
              WhatsApp Support
            </a>
          </nav>

          <div className="home-nav-actions">
            {onOpenAdmin && (
              <button
                type="button"
                className="btn btn-secondary btn-sm home-admin-desktop"
                onClick={onOpenAdmin}
              >
                <ShieldCheck size={14} /> <span className="hide-xs">Platform</span> Admin
              </button>
            )}
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => {
                setMobileNavOpen(false)
                startTrialWithPlan(regForm.plan_code || 'standard')
              }}
            >
              <span className="hide-xs">Start 7-Day</span> Trial
            </button>
            <button
              type="button"
              className="btn btn-secondary btn-sm home-mobile-menu-btn"
              aria-label={mobileNavOpen ? 'Close navigation menu' : 'Open navigation menu'}
              aria-expanded={mobileNavOpen}
              onClick={() => setMobileNavOpen((prev) => !prev)}
            >
              {mobileNavOpen ? <X size={17} /> : <Menu size={17} />}
            </button>
          </div>
        </div>

        {/* Mobile Dropdown Drawer */}
        {mobileNavOpen && (
          <div className="home-mobile-drawer open">
            <a className="home-mobile-drawer-link" href="#features" onClick={() => setMobileNavOpen(false)}>
              <span>MVP Features &amp; Modules</span>
              <ArrowRight size={15} />
            </a>
            <a className="home-mobile-drawer-link" href="#subscription" onClick={() => setMobileNavOpen(false)}>
              <span>Subscription Plans (₹499–₹1,499)</span>
              <ArrowRight size={15} />
            </a>
            <a className="home-mobile-drawer-link" href="#demos" onClick={() => setMobileNavOpen(false)}>
              <span>1-Click Live Demo Salons</span>
              <ArrowRight size={15} />
            </a>
            <a className="home-mobile-drawer-link" href="#contact" onClick={() => setMobileNavOpen(false)}>
              <span>WhatsApp Support &amp; Contact</span>
              <ArrowRight size={15} />
            </a>

            <div style={{ display: 'grid', gridTemplateColumns: onOpenAdmin ? '1fr 1fr' : '1fr', gap: 8, marginTop: 4 }}>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => {
                  setMobileNavOpen(false)
                  setMode('login')
                  scrollToAuthCard()
                }}
              >
                <Lock size={14} /> Salon Login
              </button>
              {onOpenAdmin && (
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => {
                    setMobileNavOpen(false)
                    onOpenAdmin()
                  }}
                >
                  <ShieldCheck size={14} /> Platform Admin
                </button>
              )}
            </div>
          </div>
        )}
      </header>

      {/* Mobile Quick-Jump Bar */}
      <div className="mobile-quick-strip" aria-label="Quick section links">
        <button
          type="button"
          className="mobile-quick-pill accent"
          onClick={() => {
            setMobileNavOpen(false)
            setMode('login')
            scrollToAuthCard()
          }}
        >
          Salon Login
        </button>
        <a className="mobile-quick-pill" href="#subscription" onClick={() => setMobileNavOpen(false)}>
          Plans (₹499+)
        </a>
        <a className="mobile-quick-pill" href="#features" onClick={() => setMobileNavOpen(false)}>
          Features
        </a>
        <a className="mobile-quick-pill" href="#demos" onClick={() => setMobileNavOpen(false)}>
          Demo Salons
        </a>
        <a className="mobile-quick-pill wa" href="#contact" onClick={() => setMobileNavOpen(false)}>
          WhatsApp Support
        </a>
      </div>

      {/* Hero + Interactive Auth Card */}
      <section id="top" className="auth-container">
        <div>
          <div className="hero-eyebrow hero-anim hero-anim-1">
            <Sparkles size={14} />
            7-Day Free Trial • Dedicated Portal Per Salon
          </div>

          <h1 className="font-serif auth-hero-title hero-anim hero-anim-2">
            Elegant software &amp; <span className="hero-accent-text">separate login</span> for every salon.
          </h1>

          <p className="hero-anim hero-anim-3" style={{ color: 'var(--ink-muted)', fontSize: 15.5, lineHeight: 1.65, margin: '0 0 8px' }}>
            Give your salon its own private workspace at <code>/s/your-salon/login</code> with appointments,
            client history, dynamic service menus, instant customer UPI QR payments, staff commissions, and daily
            sales reports — all mobile-ready without bloat.
          </p>

          <div className="hero-live-pill hero-anim hero-anim-3">
            <span className="hero-live-dot" aria-hidden="true" />
            <span>
              Live Portal URL:{' '}
              <strong style={{ color: 'var(--accent)', fontFamily: 'monospace' }}>
                /s/{activePreviewSlug}/login
              </strong>
            </span>
          </div>

          <div className="hero-cta-row hero-anim hero-anim-4">
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => startTrialWithPlan('standard')}
            >
              Start 7-Day Free Trial <ArrowRight size={16} />
            </button>
            <a className="btn btn-secondary" href="#subscription">
              Compare Plans (₹499+)
            </a>
            <a
              className="btn btn-whatsapp"
              href={buildWhatsAppUrl('Hi DnyansonsDesk Team, I would like a live demo for my salon.')}
              target="_blank"
              rel="noopener noreferrer"
            >
              <MessageCircle size={16} /> WhatsApp Demo
            </a>
          </div>

          <div className="hero-metrics hero-anim hero-anim-4">
            <div className="hero-metric">
              <div className="hero-metric-val">₹499/mo</div>
              <div className="hero-metric-lbl">Simple plans after 7-day trial</div>
            </div>
            <div className="hero-metric">
              <div className="hero-metric-val">UPI QR</div>
              <div className="hero-metric-lbl">Customer scan-to-pay screen</div>
            </div>
            <div className="hero-metric">
              <div className="hero-metric-val">100%</div>
              <div className="hero-metric-lbl">Isolated salon data &amp; login</div>
            </div>
          </div>

          <div className="hero-checklist hero-anim hero-anim-5">
            <div className="hero-check-item">
              <CheckCircle2 size={16} color="var(--sage)" />
              <span>Custom salon logo, address &amp; UPI ID branding after signup</span>
            </div>
            <div className="hero-check-item">
              <CheckCircle2 size={16} color="var(--sage)" />
              <span>Create service categories dynamically &amp; prevent double bookings</span>
            </div>
            <div className="hero-check-item">
              <CheckCircle2 size={16} color="var(--sage)" />
              <span>7-day full-feature trial (no unlimited free usage — clear transparent pricing)</span>
            </div>
          </div>
        </div>

        {/* Right Column: Login & Start Trial Card */}
        <div
          id="auth-card"
          ref={authCardRef}
          className={`card auth-card-col auth-card-elevated hero-anim hero-card-enter${initialSlug ? ' portal-priority' : ''}`}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
            <span className="badge badge-amber">
              <Lock size={12} /> {mode === 'login' ? 'Private Salon Login' : '7-Day Free Trial Signup'}
            </span>
            <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Instant workspace</span>
          </div>

          <div className="tabs auth-tabs" style={{ width: '100%', display: 'grid', gridTemplateColumns: '1fr 1fr', marginBottom: 16 }}>
            <button
              type="button"
              className={`tab-btn ${mode === 'login' ? 'active' : ''}`}
              onClick={() => {
                setMode('login')
                setError('')
                setNotice('')
              }}
            >
              <Lock size={14} /> Salon Login
            </button>
            <button
              type="button"
              className={`tab-btn ${mode === 'register' ? 'active' : ''}`}
              onClick={() => {
                setMode('register')
                setError('')
                setNotice('')
              }}
            >
              <Sparkles size={14} /> Start 7-Day Trial
            </button>
          </div>

          {portalSalon && mode === 'login' && (
            <div
              className="alert-success"
              style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                {portalSalon.logo_url ? (
                  <img
                    src={portalSalon.logo_url}
                    alt={portalSalon.name}
                    style={{ width: 34, height: 34, borderRadius: 8, objectFit: 'cover', border: '1px solid #cce3d6' }}
                  />
                ) : (
                  <div className="brand-mark" style={{ width: 34, height: 34, fontSize: 15 }}>
                    {portalSalon.name?.charAt(0) || 'S'}
                  </div>
                )}
                <div>
                  <div>
                    Signing into <strong>{portalSalon.name}</strong>{' '}
                    {portalSalon.city ? `(${portalSalon.city})` : ''}
                  </div>
                  {portalSalon.tagline && <div style={{ fontSize: 12, opacity: 0.85 }}>{portalSalon.tagline}</div>}
                </div>
              </div>
              <Scissors size={15} />
            </div>
          )}

          {notice && <div className="alert-success">{notice}</div>}
          {error && <div className="alert-error">{error}</div>}

          {mode === 'login' ? (
            <form onSubmit={handleLogin}>
              <div className="field">
                <label>Salon ID / Portal Slug</label>
                <input
                  className="input"
                  placeholder="e.g. luxe-aura"
                  value={loginForm.salon_slug}
                  onChange={(e) => setLoginForm({ ...loginForm, salon_slug: e.target.value.toLowerCase().trim() })}
                  required
                />
                <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                  Dedicated URL: <code>/s/{loginForm.salon_slug || 'your-salon'}/login</code>
                </span>
              </div>

              <div className="field">
                <label>Email</label>
                <input
                  type="email"
                  className="input"
                  placeholder="owner@yoursalon.in"
                  value={loginForm.email}
                  onChange={(e) => setLoginForm({ ...loginForm, email: e.target.value })}
                  required
                />
              </div>

              <div className="field">
                <label>Password</label>
                <input
                  type="password"
                  className="input"
                  placeholder="Enter salon password"
                  value={loginForm.password}
                  onChange={(e) => setLoginForm({ ...loginForm, password: e.target.value })}
                  required
                />
              </div>

              <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={busy}>
                {busy ? 'Signing in...' : 'Sign In to Salon'} <ArrowRight size={16} />
              </button>

              <div
                style={{
                  marginTop: 12,
                  fontSize: 12.5,
                  color: 'var(--ink-muted)',
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  flexWrap: 'wrap',
                  gap: 6,
                }}
              >
                <a href="#demos" style={{ color: 'var(--accent)', fontWeight: 600, textDecoration: 'none' }}>
                  Try a 1-click Demo Salon ↓
                </a>
                <a
                  href={buildWhatsAppUrl('Hi, I need help signing into my DnyansonsDesk salon account.')}
                  target="_blank"
                  rel="noopener noreferrer"
                  style={{ color: 'var(--wa-dark)', fontWeight: 600, textDecoration: 'none' }}
                >
                  Login Help on WhatsApp
                </a>
              </div>
            </form>
          ) : (
            <form onSubmit={handleRegister}>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>Salon Name *</label>
                  <input
                    className="input"
                    placeholder="e.g. Blush & Shear Studio"
                    value={regForm.salon_name}
                    onChange={(e) => {
                      const name = e.target.value
                      setRegForm((prev) => ({
                        ...prev,
                        salon_name: name,
                        salon_slug: prev.slugEdited ? prev.salon_slug : toSlug(name),
                      }))
                    }}
                    required
                  />
                </div>

                <div className="field">
                  <label>Unique Salon ID *</label>
                  <input
                    className="input"
                    placeholder="blush-shear"
                    value={regForm.salon_slug}
                    onChange={(e) =>
                      setRegForm({
                        ...regForm,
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
                  <input
                    className="input"
                    placeholder="Your name"
                    value={regForm.owner_name}
                    onChange={(e) => setRegForm({ ...regForm, owner_name: e.target.value })}
                    required
                  />
                </div>
                <div className="field">
                  <label>Phone *</label>
                  <input
                    className="input"
                    placeholder="+91 98..."
                    value={regForm.phone}
                    onChange={(e) => setRegForm({ ...regForm, phone: e.target.value })}
                    required
                  />
                </div>
              </div>

              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>City</label>
                  <input
                    className="input"
                    placeholder="Mumbai / Pune / Delhi"
                    value={regForm.city}
                    onChange={(e) => setRegForm({ ...regForm, city: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label>7-Day Trial Plan *</label>
                  <select
                    className="select"
                    value={regForm.plan_code}
                    onChange={(e) => setRegForm({ ...regForm, plan_code: e.target.value })}
                  >
                    <option value="basic">Basic — ₹499/mo (Booking + Customers)</option>
                    <option value="standard">Standard — ₹749/mo (Booking + Billing + Reports)</option>
                    <option value="premium">Premium — ₹1,499/mo (All Modules + Staff)</option>
                  </select>
                </div>
              </div>

              <div className="field">
                <label>Owner Login Email *</label>
                <input
                  type="email"
                  className="input"
                  placeholder="owner@blushshear.in"
                  value={regForm.email}
                  onChange={(e) => setRegForm({ ...regForm, email: e.target.value })}
                  required
                />
              </div>

              <div className="field">
                <label>Password (min 6 chars) *</label>
                <input
                  type="password"
                  className="input"
                  minLength={6}
                  placeholder="Create password"
                  value={regForm.password}
                  onChange={(e) => setRegForm({ ...regForm, password: e.target.value })}
                  required
                />
              </div>

              <div
                style={{
                  fontSize: 12.5,
                  color: 'var(--ink-muted)',
                  marginBottom: 8,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 6,
                }}
              >
                <Check size={14} color="var(--sage)" /> Includes 7-day free trial. Paid plan required after 7 days.
              </div>

              <div style={{ fontSize: 12, color: 'var(--ink-muted)', marginBottom: 14, lineHeight: 1.45 }}>
                By creating a salon account, you agree to our{' '}
                <a
                  href="/terms"
                  onClick={(e) => {
                    if (onOpenLegal) {
                      e.preventDefault()
                      onOpenLegal('terms')
                    }
                  }}
                  style={{ color: 'var(--accent)', fontWeight: 600 }}
                >
                  Terms &amp; Conditions
                </a>{' '}
                and{' '}
                <a
                  href="/privacy"
                  onClick={(e) => {
                    if (onOpenLegal) {
                      e.preventDefault()
                      onOpenLegal('privacy')
                    }
                  }}
                  style={{ color: 'var(--accent)', fontWeight: 600 }}
                >
                  Privacy Policy
                </a>
                .
              </div>

              <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={busy}>
                {busy ? 'Creating Salon Workspace...' : 'Create Salon & Start 7-Day Trial'}
              </button>
            </form>
          )}
        </div>
      </section>

      {/* Core MVP Modules Showcase */}
      <section id="features" className="home-section">
        <div className="home-section-head reveal-item" data-reveal>
          <div className="section-eyebrow">Built For Modern Salons</div>
          <h2 className="font-serif section-title">Everything your front desk &amp; stylists need</h2>
          <p className="section-sub">
            Focused daily tools crafted for speed at reception — zero complicated inventory, payroll, or AI bloat.
          </p>
        </div>

        <div className="feature-grid">
          {MVP_FEATURES.map((item, idx) => {
            const Icon = item.icon
            return (
              <div
                key={item.tag}
                className="feature-card reveal-item"
                data-reveal
                style={{ '--reveal-delay': `${idx * 65}ms` }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 10 }}>
                  <div className="feature-icon-box">
                    <Icon size={20} />
                  </div>
                  <span className="badge badge-rose">{item.tag}</span>
                </div>
                <h3 style={{ margin: '0 0 6px', fontSize: 16.5, fontWeight: 700 }}>{item.title}</h3>
                <p style={{ margin: 0, fontSize: 13.5, lineHeight: 1.55, color: 'var(--ink-muted)' }}>{item.desc}</p>
              </div>
            )
          })}
        </div>
      </section>

      {/* Transparent Subscription Pricing */}
      <section id="subscription" className="home-section">
        <div className="home-section-head reveal-item" data-reveal>
          <div className="section-eyebrow">Subscription Pricing</div>
          <h2 className="font-serif section-title">Simple monthly plans. Start with a 7-day trial.</h2>
          <p className="section-sub">
            Test every workflow risk-free for 7 days, then continue on the plan that fits your chair count and team.
          </p>
        </div>

        <div className="trial-guarantee-bar reveal-item" data-reveal>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <div
              style={{
                width: 40,
                height: 40,
                borderRadius: 11,
                background: 'rgba(255,255,255,0.12)',
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                flexShrink: 0,
              }}
            >
              <Zap size={19} color="#f7cf92" />
            </div>
            <div>
              <div style={{ fontWeight: 700, fontSize: 15 }}>7-Day Free Trial Policy • No Unlimited Free Usage</div>
              <div style={{ fontSize: 13, color: '#e6d2df' }}>
                Every new salon receives 7 full days to verify bookings, UPI QR receipts &amp; reports before subscribing.
              </div>
            </div>
          </div>
          <a
            href={buildWhatsAppUrl('Hi, I would like help choosing the right DnyansonsDesk monthly plan for my salon.')}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn-whatsapp btn-sm"
          >
            <MessageCircle size={15} /> Ask on WhatsApp
          </a>
        </div>

        <div className="pricing-grid">
          {displayPlans.map((p, idx) => {
            const isPopular = p.popular || p.code === 'standard'
            const isSelected = mode === 'register' && regForm.plan_code === p.code
            return (
              <div
                key={p.code}
                className={`pricing-card reveal-item ${isPopular ? 'popular' : ''}`}
                data-reveal
                style={{ '--reveal-delay': `${idx * 80}ms` }}
              >
                {isPopular && <div className="pricing-popular-tag">Most Popular</div>}

                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <span
                    className={`badge ${isPopular ? 'badge-amber' : 'badge-rose'}`}
                    style={isPopular ? { background: 'rgba(255,255,255,0.14)', color: '#f8dfbb' } : undefined}
                  >
                    7-Day Free Trial
                  </span>
                  {isSelected && <span className="badge badge-sage">Selected</span>}
                </div>

                <h3 className="font-serif" style={{ fontSize: 28, fontWeight: 400, margin: '12px 0 4px' }}>
                  {p.name}
                </h3>
                <p
                  style={{
                    margin: 0,
                    fontSize: 13.5,
                    lineHeight: 1.45,
                    color: isPopular ? '#e5d3df' : 'var(--ink-muted)',
                    minHeight: 38,
                  }}
                >
                  {p.summary}
                </p>

                <div className="pricing-price-row">
                  <span className="pricing-amount">₹{Number(p.monthly_price_inr).toLocaleString('en-IN')}</span>
                  <span style={{ fontSize: 13.5, color: isPopular ? '#e5d3df' : 'var(--ink-muted)' }}>/ month</span>
                </div>
                <div style={{ fontSize: 12, color: isPopular ? '#ccb6c4' : 'var(--ink-muted)' }}>
                  Billed monthly after your 7-day trial ends
                </div>

                <ul className="pricing-list">
                  {(p.features || []).map((feat) => (
                    <li key={feat}>
                      <Check
                        size={16}
                        style={{ flexShrink: 0, marginTop: 2 }}
                        color={isPopular ? '#6ee7a8' : 'var(--sage)'}
                      />
                      <span>{feat}</span>
                    </li>
                  ))}
                </ul>

                <button
                  type="button"
                  className={`btn ${isPopular ? 'btn-primary' : 'btn-secondary'}`}
                  style={{ width: '100%' }}
                  onClick={() => startTrialWithPlan(p.code)}
                >
                  Start 7-Day Trial with {p.name} <ArrowRight size={15} />
                </button>
              </div>
            )
          })}
        </div>
      </section>

      {/* Live Demo Salons Band */}
      <section id="demos" className="home-section">
        <div className="card reveal-item" data-reveal>
          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              flexWrap: 'wrap',
              gap: 10,
              marginBottom: 16,
            }}
          >
            <div>
              <span className="section-eyebrow" style={{ marginBottom: 6 }}>
                Interactive Sandbox
              </span>
              <h2 className="font-serif" style={{ margin: 0, fontSize: 28, fontWeight: 400 }}>
                Explore isolated live demo salons in 1 click
              </h2>
              <p style={{ margin: '4px 0 0', fontSize: 13.5, color: 'var(--ink-muted)' }}>
                Click any salon card below to autofill its private portal URL and credentials (password:{' '}
                <code>salon123</code>).
              </p>
            </div>
            {onOpenAdmin && (
              <button type="button" className="btn btn-secondary btn-sm" onClick={onOpenAdmin}>
                <ShieldCheck size={14} /> Open Platform Admin
              </button>
            )}
          </div>

          <div className="demo-portal-grid">
            {DEMO_SALONS.map((demo) => {
              const selected = loginForm.salon_slug === demo.slug && mode === 'login'
              return (
                <button
                  key={demo.slug}
                  type="button"
                  className={`demo-portal-btn ${selected ? 'selected' : ''}`}
                  onClick={() => fillDemo(demo)}
                >
                  <div
                    style={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      gap: 8,
                      alignItems: 'center',
                      flexWrap: 'wrap',
                    }}
                  >
                    <strong style={{ fontSize: 14 }}>{demo.name}</strong>
                    <span className={`badge ${demo.badge}`}>{demo.plan}</span>
                  </div>
                  <div style={{ fontSize: 12.5, color: 'var(--ink-muted)', marginTop: 4 }}>
                    /s/{demo.slug}/login • {demo.note}
                  </div>
                </button>
              )
            })}
          </div>
        </div>
      </section>

      {/* WhatsApp Support & Direct Contact Section */}
      <section id="contact" className="home-section">
        <div className="home-section-head reveal-item" data-reveal>
          <div className="section-eyebrow" style={{ background: 'var(--wa-soft)', color: 'var(--wa-dark)' }}>
            <MessageCircle size={12} /> WhatsApp Support &amp; Contact
          </div>
          <h2 className="font-serif section-title">Talk directly with our salon onboarding team</h2>
          <p className="section-sub">
            Need help importing services, setting up UPI QR receipts, or choosing a plan? Message us on WhatsApp or
            call anytime during desk hours.
          </p>
        </div>

        <div className="contact-grid">
          {/* Left Column: Direct WhatsApp + Phone + Email + Presets */}
          <div className="whatsapp-card reveal-item" data-reveal>
            <div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 12 }}>
                <div
                  style={{
                    width: 46,
                    height: 46,
                    borderRadius: 14,
                    background: 'var(--wa-soft)',
                    color: 'var(--wa-dark)',
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    border: '1px solid var(--wa-border)',
                  }}
                >
                  <Headphones size={22} />
                </div>
                <div>
                  <h3 style={{ margin: 0, fontSize: 18, fontWeight: 700 }}>DnyansonsDesk Priority Support</h3>
                  <div style={{ fontSize: 13, color: 'var(--ink-muted)' }}>
                    Free guided setup for every 7-day trial salon
                  </div>
                </div>
              </div>

              <a
                href={buildWhatsAppUrl(
                  'Hello DnyansonsDesk Team, I want support / onboarding assistance for my salon.'
                )}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-whatsapp"
                style={{ width: '100%', padding: '12px 18px', fontSize: 14.5 }}
              >
                <MessageCircle size={18} /> Chat on WhatsApp ({SUPPORT_CONTACT.phoneDisplay})
                <ExternalLink size={14} />
              </a>

              <div className="contact-channel-row">
                <a href={SUPPORT_CONTACT.phoneHref} className="contact-channel-item">
                  <Phone size={18} color="var(--wa-dark)" />
                  <div>
                    <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Phone &amp; WhatsApp Helpline</div>
                    <strong style={{ fontSize: 14 }}>{SUPPORT_CONTACT.phoneDisplay}</strong>
                  </div>
                </a>

                <a href={SUPPORT_CONTACT.emailHref} className="contact-channel-item">
                  <Mail size={18} color="var(--accent)" />
                  <div>
                    <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Support Email</div>
                    <strong style={{ fontSize: 14 }}>{SUPPORT_CONTACT.email}</strong>
                  </div>
                </a>

                <div className="contact-channel-item" style={{ cursor: 'default' }}>
                  <Clock size={18} color="var(--gold)" />
                  <div>
                    <div style={{ fontSize: 12, color: 'var(--ink-muted)' }}>Live Desk Hours ({SUPPORT_CONTACT.company})</div>
                    <strong style={{ fontSize: 13.5 }}>{SUPPORT_CONTACT.supportHours}</strong>
                  </div>
                </div>
              </div>
            </div>

            <div>
              <div style={{ fontSize: 12.5, fontWeight: 700, color: 'var(--ink-muted)' }}>
                Quick-fill common questions:
              </div>
              <div className="wa-chip-list">
                {WHATSAPP_TOPICS.map((topic) => (
                  <button
                    key={topic.label}
                    type="button"
                    className="wa-chip"
                    onClick={() => setWaForm((prev) => ({ ...prev, message: topic.text }))}
                  >
                    {topic.label}
                  </button>
                ))}
              </div>
            </div>
          </div>

          {/* Right Column: Interactive WhatsApp Inquiry Builder */}
          <div className="card reveal-item" data-reveal style={{ borderRadius: 18, padding: 24, '--reveal-delay': '100ms' }}>
            <h3 className="font-serif" style={{ margin: '0 0 4px', fontSize: 24, fontWeight: 400 }}>
              Send us a WhatsApp Inquiry
            </h3>
            <p style={{ margin: '0 0 16px', fontSize: 13.5, color: 'var(--ink-muted)' }}>
              Fill in your salon details below and we’ll open WhatsApp with your message pre-filled.
            </p>

            <form onSubmit={handleWhatsAppSubmit}>
              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>Your Name *</label>
                  <input
                    className="input"
                    placeholder="e.g. Riya Sharma"
                    value={waForm.name}
                    onChange={(e) => setWaForm({ ...waForm, name: e.target.value })}
                    required
                  />
                </div>
                <div className="field">
                  <label>Salon Name *</label>
                  <input
                    className="input"
                    placeholder="e.g. Velvet Crown Studio"
                    value={waForm.salon}
                    onChange={(e) => setWaForm({ ...waForm, salon: e.target.value })}
                    required
                  />
                </div>
              </div>

              <div className="grid-2" style={{ gap: 12 }}>
                <div className="field">
                  <label>City</label>
                  <input
                    className="input"
                    placeholder="e.g. Pune / Bengaluru"
                    value={waForm.city}
                    onChange={(e) => setWaForm({ ...waForm, city: e.target.value })}
                  />
                </div>
                <div className="field">
                  <label>Interested Plan</label>
                  <select
                    className="select"
                    value={waForm.plan}
                    onChange={(e) => setWaForm({ ...waForm, plan: e.target.value })}
                  >
                    <option value="Basic (₹499/mo)">Basic (₹499/mo)</option>
                    <option value="Standard (₹749/mo)">Standard (₹749/mo)</option>
                    <option value="Premium (₹1,499/mo)">Premium (₹1,499/mo)</option>
                    <option value="7-Day Trial / Live Demo">7-Day Trial / Live Demo</option>
                  </select>
                </div>
              </div>

              <div className="field">
                <label>How can we help?</label>
                <textarea
                  className="textarea"
                  rows={3}
                  placeholder="Tell us about your team size, booking workflow, or question..."
                  value={waForm.message}
                  onChange={(e) => setWaForm({ ...waForm, message: e.target.value })}
                />
              </div>

              {waLaunchedUrl && (
                <div className="alert-success" style={{ marginBottom: 12, fontSize: 13 }}>
                  WhatsApp inquiry prepared!{' '}
                  <a
                    href={waLaunchedUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    style={{ fontWeight: 700, color: 'var(--wa-dark)' }}
                  >
                    Click here if WhatsApp didn’t open automatically
                  </a>
                  .
                </div>
              )}

              <button type="submit" className="btn btn-whatsapp" style={{ width: '100%' }}>
                <Send size={15} /> Send via WhatsApp
              </button>
            </form>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="home-footer">
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <BrandMark size={30} />
          <span>
            <strong>DnyansonsDesk</strong> by {SUPPORT_CONTACT.company} • Dedicated salon portals, UPI QR billing &amp;
            7-day trial
          </span>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 16, flexWrap: 'wrap' }}>
          <a href="#features" style={{ color: 'inherit', textDecoration: 'none' }}>
            Features
          </a>
          <a href="#subscription" style={{ color: 'inherit', textDecoration: 'none' }}>
            Pricing (₹499–₹1,499)
          </a>
          <a
            href="/privacy"
            onClick={(e) => {
              if (onOpenLegal) {
                e.preventDefault()
                onOpenLegal('privacy')
              }
            }}
            style={{ color: 'inherit', textDecoration: 'none' }}
          >
            Privacy Policy
          </a>
          <a
            href="/terms"
            onClick={(e) => {
              if (onOpenLegal) {
                e.preventDefault()
                onOpenLegal('terms')
              }
            }}
            style={{ color: 'inherit', textDecoration: 'none' }}
          >
            Terms &amp; Conditions
          </a>
          <a
            href="/refund-policy"
            onClick={(e) => {
              if (onOpenLegal) {
                e.preventDefault()
                onOpenLegal('refund-policy')
              }
            }}
            style={{ color: 'inherit', textDecoration: 'none' }}
          >
            Refund Policy
          </a>
          <a href={SUPPORT_CONTACT.emailHref} style={{ color: 'inherit', textDecoration: 'none' }}>
            {SUPPORT_CONTACT.email}
          </a>
          <a
            href={buildWhatsAppUrl('Hi DnyansonsDesk Support, I have a question.')}
            target="_blank"
            rel="noopener noreferrer"
            style={{ color: 'var(--wa-dark)', fontWeight: 700, textDecoration: 'none' }}
          >
            WhatsApp {SUPPORT_CONTACT.phoneDisplay}
          </a>
        </div>
      </footer>

      {/* Floating WhatsApp Support Widget */}
      <a
        href={buildWhatsAppUrl('Hi DnyansonsDesk Team, I would like help with a salon trial or demo.')}
        target="_blank"
        rel="noopener noreferrer"
        className="wa-float-btn"
        aria-label="Chat on WhatsApp Support"
      >
        <MessageCircle size={20} />
        <span className="wa-float-label">WhatsApp Support</span>
      </a>
    </div>
  )
}
