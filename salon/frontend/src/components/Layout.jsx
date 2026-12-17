import React, { useState } from 'react'
import {
  LayoutDashboard,
  Calendar,
  Users,
  Scissors,
  Receipt,
  UserCheck,
  BarChart3,
  CreditCard,
  Settings,
  LogOut,
  Lock,
  Menu,
  X,
  Copy,
  Check,
  MoreHorizontal,
  MessageCircle,
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import { buildWhatsAppUrl } from '../contact'
import BrandMark from './BrandMark'

const NAV_ITEMS = [
  { key: 'dashboard', label: 'Dashboard', icon: LayoutDashboard, module: 'dashboard' },
  { key: 'booking', label: 'Booking', icon: Calendar, module: 'booking' },
  { key: 'customers', label: 'Customers', icon: Users, module: 'customers' },
  { key: 'services', label: 'Services', icon: Scissors, module: 'services' },
  { key: 'billing', label: 'Billing', icon: Receipt, module: 'billing', minPlan: 'Std' },
  { key: 'staff', label: 'Staff & Comm.', icon: UserCheck, module: 'staff', minPlan: 'Pro' },
  { key: 'reports', label: 'Reports', icon: BarChart3, module: 'reports', minPlan: 'Std' },
]

export default function Layout({ activePage, onNavigate, children }) {
  const { salon, user, subscription, isExpired, hasModule, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [copied, setCopied] = useState(false)

  const loginPath = `/s/${salon?.slug}/login`
  const fullLoginUrl = `${window.location.origin}${loginPath}`

  const copyPortalUrl = () => {
    if (navigator.clipboard) {
      navigator.clipboard.writeText(fullLoginUrl).catch(() => {})
    }
    setCopied(true)
    setTimeout(() => setCopied(false), 1800)
  }

  return (
    <div className="app-shell">
      <div
        className={`sidebar-backdrop ${mobileOpen ? 'open' : ''}`}
        onClick={() => setMobileOpen(false)}
      />

      <aside className={`sidebar ${mobileOpen ? 'mobile-open' : ''}`}>
        <div className="brand-row">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <BrandMark />
            <div>
              <div style={{ fontWeight: 700, fontSize: 15, letterSpacing: '-0.01em' }}>DnyansonsDesk</div>
              <div style={{ fontSize: 11.5, color: '#bfb2a5' }}>Salon SaaS</div>
            </div>
          </div>
          <button
            type="button"
            className="btn btn-ghost btn-sm mobile-close-btn"
            style={{ color: '#e8ddd1', padding: 6 }}
            onClick={() => setMobileOpen(false)}
            aria-label="Close Menu"
          >
            <X size={18} />
          </button>
        </div>

        <button
          type="button"
          className="salon-pill"
          style={{ textAlign: 'left', cursor: 'pointer', display: 'flex', alignItems: 'center', gap: 10 }}
          onClick={() => {
            onNavigate('profile')
            setMobileOpen(false)
          }}
          title="Edit salon profile & logo"
        >
          {salon?.logo_url ? (
            <img
              src={salon.logo_url}
              alt={`${salon.name} logo`}
              style={{ width: 38, height: 38, borderRadius: 9, objectFit: 'cover', flexShrink: 0, border: '1px solid rgba(255,255,255,0.18)' }}
            />
          ) : (
            <div
              style={{
                width: 38,
                height: 38,
                borderRadius: 9,
                background: 'rgba(255,255,255,0.1)',
                display: 'grid',
                placeItems: 'center',
                fontWeight: 700,
                color: '#f3d0c7',
                flexShrink: 0,
              }}
            >
              {(salon?.name || 'S').slice(0, 1).toUpperCase()}
            </div>
          )}
          <div style={{ minWidth: 0 }}>
            <div className="salon-pill-name" style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
              {salon?.name}
            </div>
            <div className="salon-pill-meta">
              ID: <code style={{ color: '#f3d0c7' }}>{salon?.slug}</code> • {subscription?.plan_name}
            </div>
          </div>
        </button>

        <nav className="nav-list">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon
            const unlocked = hasModule(item.module)
            return (
              <button
                key={item.key}
                type="button"
                className={`nav-item ${activePage === item.key ? 'active' : ''}`}
                onClick={() => {
                  onNavigate(item.key)
                  setMobileOpen(false)
                }}
              >
                <span className="nav-item-left">
                  <Icon size={17} />
                  <span>{item.label}</span>
                </span>
                {!unlocked && (
                  <span className="nav-lock" title="Requires higher plan or active subscription">
                    <Lock size={13} />
                    {item.minPlan && !isExpired ? item.minPlan : ''}
                  </span>
                )}
              </button>
            )
          })}

          <div style={{ height: 1, background: 'rgba(255,255,255,0.08)', margin: '8px 0' }} />

          <button
            type="button"
            className={`nav-item ${activePage === 'profile' ? 'active' : ''}`}
            onClick={() => {
              onNavigate('profile')
              setMobileOpen(false)
            }}
          >
            <span className="nav-item-left">
              <Settings size={17} />
              <span>Profile &amp; Logo</span>
            </span>
          </button>

          <button
            type="button"
            className={`nav-item ${activePage === 'subscription' ? 'active' : ''}`}
            onClick={() => {
              onNavigate('subscription')
              setMobileOpen(false)
            }}
          >
            <span className="nav-item-left">
              <CreditCard size={17} />
              <span>Subscription</span>
            </span>
            {isExpired && (
              <span className="badge badge-danger" style={{ fontSize: 10.5, padding: '2px 7px' }}>
                Expired
              </span>
            )}
          </button>
        </nav>

        <div className="sidebar-footer">
          <div style={{ fontSize: 12, color: '#cbb9c5', padding: '0 6px' }}>
            Signed in as <strong style={{ color: '#fff' }}>{user?.name}</strong>
          </div>
          <a
            href={buildWhatsAppUrl(
              `Hi DnyansonsDesk Support, I need help for salon "${salon?.name || ''}" (${salon?.slug || ''}).`
            )}
            target="_blank"
            rel="noopener noreferrer"
            className="nav-item"
            style={{ textDecoration: 'none', color: '#7ee2a8' }}
          >
            <span className="nav-item-left">
              <MessageCircle size={16} />
              <span>WhatsApp Support</span>
            </span>
          </a>
          <button type="button" className="nav-item" onClick={logout}>
            <span className="nav-item-left">
              <LogOut size={16} />
              <span>Sign Out</span>
            </span>
          </button>
        </div>
      </aside>

      <div className="main-area">
        {subscription?.effective_status === 'trialing' && (
          <div className="trial-banner">
            <span>
              <strong>7-Day Free Trial:</strong> {subscription.trial_days_remaining} day{subscription.trial_days_remaining === 1 ? '' : 's'} remaining on your{' '}
              <strong>{subscription.plan_name}</strong> trial.
            </span>
            <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('subscription')}>
              Activate Plan
            </button>
          </div>
        )}

        {subscription?.effective_status === 'expired' && (
          <div className="trial-banner expired">
            <span>
              <strong>Trial / Plan Expired:</strong> Activate Basic (₹499), Standard (₹749), or Premium (₹1,499) to resume operations.
            </span>
            <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('subscription')}>
              Subscribe Now
            </button>
          </div>
        )}

        <header className="topbar">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, minWidth: 0 }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm mobile-menu-btn"
              onClick={() => setMobileOpen(true)}
              aria-label="Open Menu"
            >
              <Menu size={17} />
            </button>
            {salon?.logo_url && (
              <img
                src={salon.logo_url}
                alt={`${salon.name} logo`}
                style={{ width: 34, height: 34, borderRadius: 8, objectFit: 'cover', border: '1px solid var(--border)', flexShrink: 0 }}
              />
            )}
            <div style={{ minWidth: 0 }}>
              <div style={{ fontSize: 14.5, fontWeight: 700, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                {salon?.name}
              </div>
              <div className="desktop-only" style={{ fontSize: 12, color: 'var(--ink-muted)' }}>
                {salon?.tagline ? `${salon.tagline} • ` : 'Dedicated login URL: '}
                <code>{loginPath}</code>
              </div>
            </div>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <button type="button" className="btn btn-secondary btn-sm desktop-only" onClick={copyPortalUrl}>
              {copied ? <Check size={14} /> : <Copy size={14} />}
              {copied ? 'Copied Link' : 'Copy Login Link'}
            </button>
            <span className={`badge ${isExpired ? 'badge-danger' : subscription?.effective_status === 'trialing' ? 'badge-amber' : 'badge-sage'}`}>
              {subscription?.plan_name} • {subscription?.effective_status}
            </span>
          </div>
        </header>

        <main className="content-wrap">{children}</main>
      </div>

      <nav className="mobile-bottom-nav" aria-label="Mobile Navigation">
        {[
          { key: 'dashboard', label: 'Home', icon: LayoutDashboard },
          { key: 'booking', label: 'Booking', icon: Calendar },
          { key: 'customers', label: 'Clients', icon: Users },
          { key: 'billing', label: 'Billing', icon: Receipt },
        ].map((item) => {
          const Icon = item.icon
          return (
            <button
              key={item.key}
              type="button"
              className={`mobile-nav-btn ${activePage === item.key ? 'active' : ''}`}
              onClick={() => {
                onNavigate(item.key)
                setMobileOpen(false)
              }}
            >
              <Icon size={18} />
              <span>{item.label}</span>
            </button>
          )
        })}
        <button
          type="button"
          className={`mobile-nav-btn ${['services', 'staff', 'reports', 'subscription'].includes(activePage) ? 'active' : ''}`}
          onClick={() => setMobileOpen(true)}
        >
          <MoreHorizontal size={18} />
          <span>More</span>
        </button>
      </nav>
    </div>
  )
}
