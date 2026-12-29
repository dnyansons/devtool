import React, { useState } from 'react';
import {
  Braces,
  Binary,
  KeyRound,
  Database,
  Link2,
  Clock,
  Regex,
  Terminal,
  Code2,
  Cpu,
  HelpCircle,
  Layers,
  LayoutDashboard,
  Search,
  Sun,
  Moon,
  Menu,
  X,
  Sparkles,
  FileCode2,
  Wand2,
  Scale,
  Atom,
  Server,
  BookOpen,
  Building2,
  ArrowRight,
  Map,
  MessageSquare,
  MessageCircle,
  Phone,
  Mail,
  GitCompare,
  Hash,
  Key,
  ShieldCheck,
  Gauge,
} from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS, COMPANY_CONTACT } from '../data/catalog';
import { isCompanyPage } from '../utils/seoRouter';
import ChatbotWidget from './ChatbotWidget';
import { BrandLockup } from './BrandLogo';
import SpaLink from './SpaLink';

const TOOL_ICONS = {
  json: Braces,
  base64: Binary,
  jwt: KeyRound,
  sql: Database,
  url: Link2,
  cron: Clock,
  regex: Regex,
  diff: GitCompare,
  'json-to-code': Code2,
  hash: Hash,
  'uuid-password': Key,
};

const AI_ICONS = {
  'explain-code': FileCode2,
  'sql-generator': Wand2,
  'sql-optimizer': Gauge,
};

const CAT_ICONS = {
  go: Cpu,
  php: Code2,
  sql: Database,
  react: Atom,
  nodejs: Server,
  coding_challenge: Terminal,
  output_prediction: HelpCircle,
  practical_exercise: Layers,
};

function FooterLegalBar({ onNavigate, marginTop = 0 }) {
  return (
    <div
      style={{
        marginTop,
        borderTop: '1px solid var(--border)',
        paddingTop: 14,
        display: 'flex',
        flexWrap: 'wrap',
        justifyContent: 'space-between',
        alignItems: 'center',
        gap: 10,
        fontSize: 12.5,
        color: 'var(--text-dim)',
      }}
    >
      <span>&copy; {new Date().getFullYear()} Dnyansons. Custom Web &amp; Application Software.</span>
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 14 }}>
        <SpaLink route={{ page: 'about' }} onNavigate={onNavigate} style={{ color: 'inherit', textDecoration: 'none' }}>
          About Us
        </SpaLink>
        <SpaLink route={{ page: 'contact' }} onNavigate={onNavigate} style={{ color: 'inherit', textDecoration: 'none' }}>
          Contact
        </SpaLink>
        <SpaLink route={{ page: 'privacy-policy' }} onNavigate={onNavigate} style={{ color: 'inherit', textDecoration: 'none' }}>
          Privacy Policy
        </SpaLink>
        <SpaLink route={{ page: 'terms' }} onNavigate={onNavigate} style={{ color: 'inherit', textDecoration: 'none' }}>
          Terms of Service
        </SpaLink>
        <SpaLink route={{ page: 'sitemap' }} onNavigate={onNavigate} style={{ color: 'inherit', textDecoration: 'none' }}>
          Sitemap
        </SpaLink>
        <a href="/ads.txt" target="_blank" rel="noreferrer" style={{ color: 'inherit', textDecoration: 'none' }}>
          ads.txt
        </a>
      </div>
    </div>
  );
}

export default function Layout({
  route,
  onNavigate,
  theme,
  onToggleTheme,
  onOpenPalette,
  health,
  stats,
  chatOpen,
  onToggleChat,
  chatMessages,
  setChatMessages,
  children,
}) {
  const [mobileOpen, setMobileOpen] = useState(false);

  const catCounts = {};
  (stats?.categories || []).forEach((c) => {
    catCounts[c.category] = c;
  });

  const navClick = (next) => {
    onNavigate(next);
    setMobileOpen(false);
  };

  if (isCompanyPage(route.page)) {
    return (
      <div className="company-shell">
        <header className="company-navbar">
          <div className="company-navbar-inner">
            <BrandLockup
              subtitle="Software & Web Engineering"
              style={{ padding: 0 }}
              onClick={() => navClick({ page: 'home' })}
            />

            <nav className="company-nav-links" aria-label="Primary navigation">
              <SpaLink
                route={{ page: 'home' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'home' ? 'active' : ''}`}
              >
                Home
              </SpaLink>
              <SpaLink
                route={{ page: 'about' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'about' ? 'active' : ''}`}
              >
                About Us
              </SpaLink>
              <SpaLink
                route={{ page: 'services' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'services' ? 'active' : ''}`}
              >
                Services
              </SpaLink>
              <SpaLink
                route={{ page: 'case-studies' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'case-studies' ? 'active' : ''}`}
              >
                Case Studies
              </SpaLink>
              <SpaLink
                route={{ page: 'audit' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'audit' ? 'active' : ''}`}
              >
                Readiness Audit
              </SpaLink>
              <SpaLink
                route={{ page: 'chatbot' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'chatbot' ? 'active' : ''}`}
              >
                Chatbot
              </SpaLink>
              <SpaLink
                route={{ page: 'contact' }}
                onNavigate={navClick}
                className={`company-nav-link ${route.page === 'contact' ? 'active' : ''}`}
              >
                Contact
              </SpaLink>
              <SpaLink
                route={{ page: 'tools-hub' }}
                onNavigate={navClick}
                className="company-nav-link"
              >
                Dev Tools
              </SpaLink>
              <SpaLink
                route={{ page: 'study' }}
                onNavigate={navClick}
                className="company-nav-link"
              >
                Study
              </SpaLink>
              <SpaLink
                route={{ page: 'interview', category: 'go' }}
                onNavigate={navClick}
                className="company-nav-link"
              >
                Interview
              </SpaLink>
            </nav>

            <div className="company-nav-actions">
              <button
                type="button"
                className="btn btn-sm"
                onClick={onOpenPalette}
                title="Quick Search (Ctrl+K)"
                aria-label="Open quick search"
              >
                <Search size={14} />
                <span className="kbd">Ctrl K</span>
              </button>
              <button
                type="button"
                className="btn btn-sm"
                onClick={onToggleTheme}
                title="Toggle Dark/Light Theme"
                aria-label="Toggle Dark or Light Theme"
              >
                {theme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
              </button>
              <SpaLink
                route={{ page: 'contact' }}
                onNavigate={navClick}
                className="btn btn-primary btn-sm company-hire-desktop"
                style={{ textDecoration: 'none' }}
              >
                Hire Us
              </SpaLink>
              <button
                type="button"
                className="btn btn-sm mobile-menu-btn"
                aria-label="Toggle navigation menu"
                onClick={() => setMobileOpen((v) => !v)}
              >
                {mobileOpen ? <X size={16} /> : <Menu size={16} />}
              </button>
            </div>
          </div>

          {mobileOpen && (
            <div className="company-mobile-drawer">
              <div className="company-mobile-section-label">Company</div>
              <SpaLink
                route={{ page: 'home' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'home' ? 'active' : ''}`}
              >
                Home
              </SpaLink>
              <SpaLink
                route={{ page: 'about' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'about' ? 'active' : ''}`}
              >
                About Us
              </SpaLink>
              <SpaLink
                route={{ page: 'services' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'services' ? 'active' : ''}`}
              >
                Services
              </SpaLink>
              <SpaLink
                route={{ page: 'case-studies' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'case-studies' ? 'active' : ''}`}
              >
                Case Studies &amp; Estimator
              </SpaLink>
              <SpaLink
                route={{ page: 'audit' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'audit' ? 'active' : ''}`}
              >
                60s Readiness Audit
              </SpaLink>
              <SpaLink
                route={{ page: 'chatbot' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'chatbot' ? 'active' : ''}`}
              >
                Chatbot Assistant
              </SpaLink>
              <SpaLink
                route={{ page: 'contact' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'contact' ? 'active' : ''}`}
              >
                Contact
              </SpaLink>
              <SpaLink
                route={{ page: 'privacy-policy' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'privacy-policy' ? 'active' : ''}`}
              >
                Privacy Policy
              </SpaLink>
              <SpaLink
                route={{ page: 'terms' }}
                onNavigate={navClick}
                className={`nav-item ${route.page === 'terms' ? 'active' : ''}`}
              >
                Terms of Service
              </SpaLink>

              <div className="company-mobile-section-label">Developer Ecosystem</div>
              <SpaLink route={{ page: 'tools-hub' }} onNavigate={navClick} className="nav-item">
                Dev Tools Hub
              </SpaLink>
              <SpaLink route={{ page: 'study' }} onNavigate={navClick} className="nav-item">
                Study Material
              </SpaLink>
              <SpaLink
                route={{ page: 'interview', category: 'go' }}
                onNavigate={navClick}
                className="nav-item"
              >
                Interview Prep
              </SpaLink>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 8 }}>
                <a
                  href={COMPANY_CONTACT.whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp"
                  style={{ width: '100%' }}
                >
                  <MessageCircle size={15} /> WhatsApp Chat ({COMPANY_CONTACT.whatsappDisplay || '+91 8459504084'})
                </a>
                <SpaLink
                  route={{ page: 'contact' }}
                  onNavigate={navClick}
                  className="btn btn-primary"
                  style={{ width: '100%', textDecoration: 'none' }}
                >
                  Start a Project <ArrowRight size={15} />
                </SpaLink>
              </div>
            </div>
          )}
        </header>

        <main>{children}</main>

        <footer className="company-footer">
          <div className="company-container">
            <div className="company-footer-grid">
              <div>
                <BrandLockup
                  subtitle="Software & Web Engineering"
                  style={{ padding: 0, marginBottom: 10 }}
                  onClick={() => navClick({ page: 'home' })}
                />
                <p style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.6, margin: '0 0 12px 0', maxWidth: 320 }}>
                  Custom web applications, business software, and backend platforms in React, Go, PHP, Node.js, and
                  MySQL—paired with free developer utilities and learning resources.
                </p>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6, fontSize: 13 }}>
                  <div>
                    <strong style={{ color: 'var(--text)' }}>{COMPANY_CONTACT.name}</strong>
                    {' · '}
                    <a
                      href={COMPANY_CONTACT.phoneHref}
                      className="mono"
                      style={{ color: 'var(--cyan)', textDecoration: 'none', fontWeight: 600 }}
                    >
                      +91 8459504084
                    </a>
                    {' / '}
                    <a
                      href={COMPANY_CONTACT.secondaryPhoneHref}
                      className="mono"
                      style={{ color: 'var(--cyan)', textDecoration: 'none', fontWeight: 600 }}
                    >
                      {COMPANY_CONTACT.secondaryPhoneDisplay}
                    </a>
                  </div>
                  <div>
                    <a
                      href={COMPANY_CONTACT.emailHref}
                      className="mono"
                      style={{
                        color: 'var(--accent-hover)',
                        textDecoration: 'none',
                        fontWeight: 600,
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 6,
                      }}
                    >
                      <Mail size={13} /> {COMPANY_CONTACT.email}
                    </a>
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 2 }}>
                    <a
                      href={COMPANY_CONTACT.whatsappUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="btn btn-sm btn-whatsapp"
                    >
                      <MessageCircle size={13} /> WhatsApp Chat
                    </a>
                    <a
                      href={COMPANY_CONTACT.phoneHref}
                      className="btn btn-sm"
                      style={{ textDecoration: 'none' }}
                    >
                      <Phone size={13} color="var(--cyan)" /> Call
                    </a>
                    <a
                      href={COMPANY_CONTACT.emailHref}
                      className="btn btn-sm"
                      style={{ textDecoration: 'none' }}
                    >
                      <Mail size={13} color="var(--accent-hover)" /> Email
                    </a>
                  </div>
                </div>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <strong style={{ fontSize: 12.5, marginBottom: 6, color: 'var(--text)' }}>Company</strong>
                <SpaLink route={{ page: 'home' }} onNavigate={navClick} className="company-footer-link">
                  Home
                </SpaLink>
                <SpaLink route={{ page: 'about' }} onNavigate={navClick} className="company-footer-link">
                  About Us
                </SpaLink>
                <SpaLink route={{ page: 'services' }} onNavigate={navClick} className="company-footer-link">
                  Web &amp; Software Services
                </SpaLink>
                <SpaLink
                  route={{
                    page: 'contact',
                    service: 'KReport — Client Desk, Billing & Reports',
                    message:
                      'Hello Dnyansons Team, I would like a live demo and setup details for KReport (Client Desk, Billing & PDF Receipts).',
                  }}
                  onNavigate={navClick}
                  className="company-footer-link"
                >
                  KReport (Client Desk SaaS)
                </SpaLink>
                <SpaLink
                  route={{
                    page: 'contact',
                    service: 'DnyansonsDesk — Salon Management SaaS',
                    message:
                      'Hello Dnyansons Team, I would like a demo and 7-day free trial for DnyansonsDesk (Salon Desk).',
                  }}
                  onNavigate={navClick}
                  className="company-footer-link"
                >
                  DnyansonsDesk (Salon SaaS)
                </SpaLink>
                <SpaLink route={{ page: 'case-studies' }} onNavigate={navClick} className="company-footer-link">
                  Case Studies &amp; Estimator
                </SpaLink>
                <SpaLink route={{ page: 'audit' }} onNavigate={navClick} className="company-footer-link">
                  60s Readiness Audit
                </SpaLink>
                <SpaLink route={{ page: 'contact' }} onNavigate={navClick} className="company-footer-link">
                  Contact / Start a Project
                </SpaLink>
                <SpaLink route={{ page: 'chatbot' }} onNavigate={navClick} className="company-footer-link">
                  Assistant Chatbot
                </SpaLink>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <strong style={{ fontSize: 12.5, marginBottom: 6, color: 'var(--text)' }}>Developer Tools</strong>
                <SpaLink route={{ page: 'tools-hub' }} onNavigate={navClick} className="company-footer-link">
                  All {DEVELOPER_TOOLS.length} Developer Tools
                </SpaLink>
                <SpaLink route={{ page: 'ai-hub' }} onNavigate={navClick} className="company-footer-link">
                  AI Code &amp; SQL Tools
                </SpaLink>
                <SpaLink route={{ page: 'comparisons' }} onNavigate={navClick} className="company-footer-link">
                  Tech Comparisons
                </SpaLink>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <strong style={{ fontSize: 12.5, marginBottom: 6, color: 'var(--text)' }}>Learn &amp; Legal</strong>
                <SpaLink route={{ page: 'study' }} onNavigate={navClick} className="company-footer-link">
                  Study Material &amp; Cheatsheets
                </SpaLink>
                <SpaLink
                  route={{ page: 'interview', category: 'go' }}
                  onNavigate={navClick}
                  className="company-footer-link"
                >
                  Interview Platform
                </SpaLink>
                <SpaLink route={{ page: 'sitemap' }} onNavigate={navClick} className="company-footer-link">
                  Sitemap Directory
                </SpaLink>
                <SpaLink route={{ page: 'privacy-policy' }} onNavigate={navClick} className="company-footer-link">
                  Privacy Policy
                </SpaLink>
                <SpaLink route={{ page: 'terms' }} onNavigate={navClick} className="company-footer-link">
                  Terms of Service
                </SpaLink>
              </div>
            </div>

            <FooterLegalBar onNavigate={navClick} />
          </div>
        </footer>

        {route.page !== 'chatbot' && route.page !== 'admin' && (
          <ChatbotWidget
            open={chatOpen}
            onToggle={onToggleChat}
            messages={chatMessages}
            setMessages={setChatMessages}
            onNavigate={navClick}
          />
        )}
      </div>
    );
  }

  return (
    <div className="app-shell">
      {mobileOpen && (
        <div
          className="sidebar-backdrop"
          aria-hidden="true"
          onClick={() => setMobileOpen(false)}
        />
      )}
      <aside className={`sidebar ${mobileOpen ? 'open' : ''}`}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <BrandLockup
            subtitle="Tools, Study & Interview"
            onClick={() => navClick({ page: 'home' })}
          />
          <button
            type="button"
            className="btn btn-sm btn-ghost mobile-menu-btn"
            aria-label="Close navigation"
            onClick={() => setMobileOpen(false)}
          >
            <X size={16} />
          </button>
        </div>

        <div className="nav-list">
          <SpaLink route={{ page: 'home' }} onNavigate={navClick} className="nav-item">
            <span className="nav-item-left">
              <Building2 size={15} color="var(--cyan)" />
              <span>Company Home</span>
            </span>
          </SpaLink>
          <SpaLink
            route={{ page: 'tools-hub' }}
            onNavigate={navClick}
            className={`nav-item ${route.page === 'tools-hub' ? 'active' : ''}`}
          >
            <span className="nav-item-left">
              <LayoutDashboard size={15} />
              <span>Tools Hub</span>
            </span>
          </SpaLink>
          <SpaLink
            route={{ page: 'study' }}
            onNavigate={navClick}
            className={`nav-item ${route.page === 'study' || route.page === 'study-detail' ? 'active' : ''}`}
          >
            <span className="nav-item-left">
              <BookOpen size={15} color="var(--green)" />
              <span>Study Material</span>
            </span>
          </SpaLink>
        </div>

        <div>
          <div className="nav-section-label">
            <span>Developer Tools</span>
            <span className="priority-pill">PRIORITY</span>
          </div>
          <div className="nav-list">
            {DEVELOPER_TOOLS.map((tool) => {
              const Icon = TOOL_ICONS[tool.id] || Braces;
              const active = route.page === 'tool' && route.id === tool.id;
              return (
                <SpaLink
                  key={tool.id}
                  route={{ page: 'tool', id: tool.id }}
                  onNavigate={navClick}
                  className={`nav-item ${active ? 'active' : ''}`}
                >
                  <span className="nav-item-left">
                    <Icon size={15} color={active ? 'var(--accent-hover)' : tool.accent} />
                    <span>{tool.shortName}</span>
                  </span>
                </SpaLink>
              );
            })}
          </div>
        </div>

        <div>
          <div className="nav-section-label">
            <span>AI Tools</span>
            <span className="nav-badge">NEW</span>
          </div>
          <div className="nav-list">
            <SpaLink
              route={{ page: 'ai-hub' }}
              onNavigate={navClick}
              className={`nav-item ${route.page === 'ai-hub' ? 'active' : ''}`}
            >
              <span className="nav-item-left">
                <Sparkles size={15} color="#8b5cf6" />
                <span>AI Tools Hub</span>
              </span>
            </SpaLink>
            {AI_TOOLS.map((tool) => {
              const Icon = AI_ICONS[tool.id] || Sparkles;
              const active = route.page === 'ai-tool' && route.id === tool.id;
              return (
                <SpaLink
                  key={tool.id}
                  route={{ page: 'ai-tool', id: tool.id }}
                  onNavigate={navClick}
                  className={`nav-item ${active ? 'active' : ''}`}
                >
                  <span className="nav-item-left">
                    <Icon size={15} color={active ? 'var(--accent-hover)' : tool.accent} />
                    <span>{tool.shortName}</span>
                  </span>
                </SpaLink>
              );
            })}
          </div>
        </div>

        <div>
          <div className="nav-section-label">
            <span>Resources</span>
          </div>
          <div className="nav-list">
            <SpaLink
              route={{ page: 'comparisons' }}
              onNavigate={navClick}
              className={`nav-item ${route.page === 'comparisons' || route.page === 'comparison' ? 'active' : ''}`}
            >
              <span className="nav-item-left">
                <Scale size={15} color="#f59e0b" />
                <span>Tech Comparisons</span>
              </span>
            </SpaLink>
            <SpaLink route={{ page: 'audit' }} onNavigate={navClick} className="nav-item">
              <span className="nav-item-left">
                <ShieldCheck size={15} color="var(--green)" />
                <span>60s Readiness Audit</span>
              </span>
            </SpaLink>
            <SpaLink route={{ page: 'chatbot' }} onNavigate={navClick} className="nav-item">
              <span className="nav-item-left">
                <MessageSquare size={15} color="var(--accent-hover)" />
                <span>Assistant Chatbot</span>
              </span>
            </SpaLink>
            <SpaLink
              route={{ page: 'sitemap' }}
              onNavigate={navClick}
              className={`nav-item ${route.page === 'sitemap' ? 'active' : ''}`}
            >
              <span className="nav-item-left">
                <Map size={15} color="var(--text-muted)" />
                <span>Sitemap</span>
              </span>
            </SpaLink>
          </div>
        </div>

        <div>
          <div className="nav-section-label">
            <span>Interview Platform</span>
            <span className="nav-badge">
              {stats ? `${stats.total_solved}/${stats.total_questions}` : '—'}
            </span>
          </div>
          <div className="nav-list">
            {INTERVIEW_CATEGORIES.map((cat) => {
              const Icon = CAT_ICONS[cat.id] || Code2;
              const active = route.page === 'interview' && route.category === cat.id;
              const st = catCounts[cat.id];
              return (
                <SpaLink
                  key={cat.id}
                  route={{ page: 'interview', category: cat.id }}
                  onNavigate={navClick}
                  className={`nav-item ${active ? 'active' : ''}`}
                >
                  <span className="nav-item-left">
                    <Icon size={15} color={active ? 'var(--accent-hover)' : cat.accent} />
                    <span>{cat.shortName}</span>
                  </span>
                  {st && (
                    <span className="nav-badge">
                      {st.solved}/{st.total}
                    </span>
                  )}
                </SpaLink>
              );
            })}
          </div>
        </div>
      </aside>

      <div className="main-area">
        <header className="topbar">
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, flex: 1, minWidth: 0 }}>
            <button
              type="button"
              className="btn btn-sm mobile-menu-btn"
              aria-label="Open navigation"
              onClick={() => setMobileOpen(true)}
            >
              <Menu size={16} />
            </button>
            <button type="button" className="search-trigger" onClick={onOpenPalette}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, minWidth: 0 }}>
                <Search size={14} style={{ flexShrink: 0 }} />
                <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  Search tools, study guides, Go, PHP, SQL...
                </span>
              </span>
              <span className="kbd">Ctrl K</span>
            </button>
          </div>

          <div className="topbar-actions">
            <SpaLink
              route={{ page: 'contact' }}
              onNavigate={navClick}
              className="btn btn-sm"
              style={{ textDecoration: 'none' }}
            >
              <Building2 size={14} color="var(--accent-hover)" />
              <span className="theme-label">Contact Dnyansons</span>
            </SpaLink>
            
            <button
              type="button"
              className="btn btn-sm"
              onClick={onToggleTheme}
              title="Toggle Dark/Light Theme"
              aria-label="Toggle Dark or Light Theme"
            >
              {theme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
              <span className="theme-label">{theme === 'dark' ? 'Light' : 'Dark'}</span>
            </button>
          </div>
        </header>

        <main className="page-content">
          {children}

          <div className="workspace-promo-bar">
            <div style={{ fontSize: 13 }}>
              <strong>Built by Dnyansons</strong>{' '}
              <span style={{ color: 'var(--text-muted)' }}>
                — Need custom React, Go, PHP, or Node.js web &amp; application software?
              </span>
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              <SpaLink
                route={{ page: 'audit' }}
                onNavigate={navClick}
                className="btn btn-sm"
                style={{ textDecoration: 'none' }}
              >
                <ShieldCheck size={13} color="var(--green)" /> 60s Readiness Audit
              </SpaLink>
              <SpaLink
                route={{ page: 'contact' }}
                onNavigate={navClick}
                className="btn btn-primary btn-sm"
                style={{ textDecoration: 'none' }}
              >
                Discuss a Project <ArrowRight size={13} />
              </SpaLink>
            </div>
          </div>

          <FooterLegalBar onNavigate={navClick} marginTop={18} />
        </main>
      </div>
    </div>
  );
}
