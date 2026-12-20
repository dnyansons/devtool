import React, { useState } from 'react'
import {
  LayoutDashboard,
  FileSpreadsheet,
  Users,
  Briefcase,
  Receipt,
  BarChart3,
  MessageSquare,
  Settings,
  LogOut,
  Menu,
  X,
  ExternalLink,
} from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import BrandMark from './BrandMark'

const NAV_ITEMS = [
  { key: 'dashboard', label: 'Dashboard', icon: LayoutDashboard, kbd: 'Home' },
  { key: 'entry', label: 'Data Entry', icon: FileSpreadsheet },
  { key: 'clients', label: 'Clients', icon: Users },
  { key: 'services', label: 'Services', icon: Briefcase },
  { key: 'billing', label: 'Billing & Receipts', icon: Receipt },
  { key: 'reports', label: 'Reports', icon: BarChart3 },
  { key: 'feedback', label: 'Get Feedback', icon: MessageSquare },
  { key: 'settings', label: 'Center Settings', icon: Settings },
]

export default function Layout({ activePage, onNavigate, children }) {
  const { user, center, logout } = useAuth()
  const [mobileOpen, setMobileOpen] = useState(false)

  const currentNav = NAV_ITEMS.find((n) => n.key === activePage) || NAV_ITEMS[0]

  return (
    <div className="app-shell">
      <div className={`sidebar-backdrop ${mobileOpen ? 'open' : ''}`} onClick={() => setMobileOpen(false)} />

      <aside className={`sidebar ${mobileOpen ? 'mobile-open' : ''}`}>
        <div className="brand-row">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <BrandMark />
            <div>
              <div style={{ fontWeight: 700, fontSize: 15.5, letterSpacing: '-0.02em' }}>KReport</div>
              <div style={{ fontSize: 11, color: '#94a3b8' }}>Client & Billing Desk</div>
            </div>
          </div>
          <button
            type="button"
            className="btn btn-ghost btn-sm mobile-close-btn"
            style={{ color: '#e2e8f0', padding: 6 }}
            onClick={() => setMobileOpen(false)}
            aria-label="Close menu"
          >
            <X size={18} />
          </button>
        </div>

        <button
          type="button"
          className="center-pill"
          onClick={() => {
            onNavigate('settings')
            setMobileOpen(false)
          }}
        >
          <div style={{ fontWeight: 700, fontSize: 13.5, color: '#fff', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
            {center?.name || 'KReport Service Kendra'}
          </div>
          <div style={{ fontSize: 11.5, color: '#cbd5e1', marginTop: 3 }}>
            {user?.name} ({user?.role})
          </div>
        </button>

        <nav className="nav-list">
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon
            const active = activePage === item.key
            return (
              <button
                key={item.key}
                type="button"
                className={`nav-item ${active ? 'active' : ''}`}
                onClick={() => {
                  onNavigate(item.key)
                  setMobileOpen(false)
                }}
              >
                <span className="nav-item-left">
                  <Icon size={17} />
                  <span>{item.label}</span>
                </span>
                {item.kbd && <span className="nav-kbd">{item.kbd}</span>}
              </button>
            )
          })}
        </nav>

        <div className="sidebar-footer">
          <a
            href="/feedback/center"
            target="_blank"
            rel="noopener noreferrer"
            className="nav-item"
            style={{ textDecoration: 'none', padding: '8px 10px', fontSize: 12.5 }}
          >
            <span className="nav-item-left">
              <ExternalLink size={15} />
              <span>Public Feedback Form</span>
            </span>
          </a>
          <button
            type="button"
            className="nav-item"
            style={{ color: '#fda4af' }}
            onClick={logout}
          >
            <span className="nav-item-left">
              <LogOut size={16} />
              <span>Sign Out</span>
            </span>
          </button>
        </div>
      </aside>

      <div className="main-area">
        <header className="topbar no-print">
          <div className="topbar-left">
            <button
              type="button"
              className="btn btn-secondary btn-sm mobile-menu-btn"
              onClick={() => setMobileOpen(true)}
              aria-label="Open menu"
            >
              <Menu size={17} />
            </button>
            <div style={{ fontWeight: 700, fontSize: 15 }}>{currentNav.label}</div>
            <span className="badge badge-blue">{center?.city || 'Subdomain Desk'}</span>
          </div>
          <div className="topbar-right">
            {activePage !== 'entry' && (
              <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate('entry')}>
                <FileSpreadsheet size={14} /> New Data Entry
              </button>
            )}
            <button type="button" className="btn btn-secondary btn-sm" onClick={() => onNavigate('reports')}>
              <BarChart3 size={14} /> Reports
            </button>
          </div>
        </header>

        <main className="content-wrap">{children}</main>

        <nav className="mobile-bottom-nav no-print" aria-label="Mobile quick navigation">
          {[
            { key: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
            { key: 'entry', label: 'Entry', icon: FileSpreadsheet },
            { key: 'clients', label: 'Clients', icon: Users },
            { key: 'billing', label: 'Billing', icon: Receipt },
            { key: 'reports', label: 'Reports', icon: BarChart3 },
          ].map((item) => {
            const Icon = item.icon
            return (
              <button
                key={item.key}
                type="button"
                className={`mobile-bottom-btn ${activePage === item.key ? 'active' : ''}`}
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
        </nav>
      </div>
    </div>
  )
}
