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
} from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS, COMPANY_CONTACT } from '../data/catalog';
import { isCompanyPage } from '../utils/seoRouter';
import ChatbotWidget from './ChatbotWidget';
import { BrandLockup } from './BrandLogo';

const TOOL_ICONS = {
  json: Braces,
  base64: Binary,
  jwt: KeyRound,
  sql: Database,
  url: Link2,
  cron: Clock,
  regex: Regex,
};

const AI_ICONS = {
  'explain-code': FileCode2,
  'sql-generator': Wand2,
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
              <button
                type="button"
                className={`company-nav-link ${route.page === 'home' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'home' })}
              >
                Home
              </button>
              <button
                type="button"
                className={`company-nav-link ${route.page === 'about' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'about' })}
              >
                About Us
              </button>
              <button
                type="button"
                className={`company-nav-link ${route.page === 'services' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'services' })}
              >
                Services
              </button>
              <button
                type="button"
                className={`company-nav-link ${route.page === 'chatbot' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'chatbot' })}
              >
                Chatbot
              </button>
              <button
                type="button"
                className={`company-nav-link ${route.page === 'contact' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'contact' })}
              >
                Contact
              </button>
              <button
                type="button"
                className="company-nav-link"
                onClick={() => navClick({ page: 'tools-hub' })}
              >
                Dev Tools
              </button>
              <button
                type="button"
                className="company-nav-link"
                onClick={() => navClick({ page: 'study' })}
              >
                Study
              </button>
              <button
                type="button"
                className="company-nav-link"
                onClick={() => navClick({ page: 'interview', category: 'go' })}
              >
                Interview
              </button>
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
              <button
                type="button"
                className="btn btn-primary btn-sm company-hire-desktop"
                onClick={() => navClick({ page: 'contact' })}
              >
                Hire Us
              </button>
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
              <button
                type="button"
                className={`nav-item ${route.page === 'home' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'home' })}
              >
                Home
              </button>
              <button
                type="button"
                className={`nav-item ${route.page === 'about' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'about' })}
              >
                About Us
              </button>
              <button
                type="button"
                className={`nav-item ${route.page === 'services' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'services' })}
              >
                Services
              </button>
              <button
                type="button"
                className={`nav-item ${route.page === 'chatbot' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'chatbot' })}
              >
                Chatbot Assistant
              </button>
              <button
                type="button"
                className={`nav-item ${route.page === 'contact' ? 'active' : ''}`}
                onClick={() => navClick({ page: 'contact' })}
              >
                Contact
              </button>

              <div className="company-mobile-section-label">Developer Ecosystem</div>
              <button type="button" className="nav-item" onClick={() => navClick({ page: 'tools-hub' })}>
                Dev Tools Hub
              </button>
              <button type="button" className="nav-item" onClick={() => navClick({ page: 'study' })}>
                Study Material
              </button>
              <button
                type="button"
                className="nav-item"
                onClick={() => navClick({ page: 'interview', category: 'go' })}
              >
                Interview Prep
              </button>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 8 }}>
                <a
                  href={COMPANY_CONTACT.whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp"
                  style={{ width: '100%' }}
                >
                  <MessageCircle size={15} /> WhatsApp Chat ({COMPANY_CONTACT.phoneDisplay})
                </a>
                <button
                  type="button"
                  className="btn btn-primary"
                  style={{ width: '100%' }}
                  onClick={() => navClick({ page: 'contact' })}
                >
                  Start a Project <ArrowRight size={15} />
                </button>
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
                      {COMPANY_CONTACT.phoneDisplay}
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
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'home' })}>
                  Home
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'about' })}>
                  About Us
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'services' })}>
                  Web &amp; Software Services
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'contact' })}>
                  Contact / Start a Project
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'chatbot' })}>
                  Assistant Chatbot
                </button>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <strong style={{ fontSize: 12.5, marginBottom: 6, color: 'var(--text)' }}>Developer Tools</strong>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'tools-hub' })}>
                  All 7 Developer Tools
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'ai-hub' })}>
                  AI Code &amp; SQL Tools
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'comparisons' })}>
                  Tech Comparisons
                </button>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                <strong style={{ fontSize: 12.5, marginBottom: 6, color: 'var(--text)' }}>Learn &amp; Practice</strong>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'study' })}>
                  Study Material &amp; Cheatsheets
                </button>
                <button
                  type="button"
                  className="company-footer-link"
                  onClick={() => navClick({ page: 'interview', category: 'go' })}
                >
                  Interview Platform
                </button>
                <button type="button" className="company-footer-link" onClick={() => navClick({ page: 'sitemap' })}>
                  Sitemap Directory
                </button>
              </div>
            </div>

            <div
              style={{
                paddingTop: 18,
                borderTop: '1px solid var(--border)',
                display: 'flex',
                flexWrap: 'wrap',
                justifyContent: 'space-between',
                alignItems: 'center',
                gap: 12,
                fontSize: 12.5,
                color: 'var(--text-dim)',
              }}
            >
              <span>&copy; {new Date().getFullYear()} Dnyansons. Custom Web &amp; Application Software.</span>
            </div>
          </div>
        </footer>

        {route.page !== 'chatbot' && (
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
          <button
            type="button"
            className="nav-item"
            onClick={() => navClick({ page: 'home' })}
          >
            <span className="nav-item-left">
              <Building2 size={15} color="var(--cyan)" />
              <span>Company Home</span>
            </span>
          </button>
          <button
            type="button"
            className={`nav-item ${route.page === 'tools-hub' ? 'active' : ''}`}
            onClick={() => navClick({ page: 'tools-hub' })}
          >
            <span className="nav-item-left">
              <LayoutDashboard size={15} />
              <span>Tools Hub</span>
            </span>
          </button>
          <button
            type="button"
            className={`nav-item ${route.page === 'study' || route.page === 'study-detail' ? 'active' : ''}`}
            onClick={() => navClick({ page: 'study' })}
          >
            <span className="nav-item-left">
              <BookOpen size={15} color="var(--green)" />
              <span>Study Material</span>
            </span>
          </button>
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
                <button
                  key={tool.id}
                  type="button"
                  className={`nav-item ${active ? 'active' : ''}`}
                  onClick={() => navClick({ page: 'tool', id: tool.id })}
                >
                  <span className="nav-item-left">
                    <Icon size={15} color={active ? 'var(--accent-hover)' : tool.accent} />
                    <span>{tool.shortName}</span>
                  </span>
                </button>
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
            <button
              type="button"
              className={`nav-item ${route.page === 'ai-hub' ? 'active' : ''}`}
              onClick={() => navClick({ page: 'ai-hub' })}
            >
              <span className="nav-item-left">
                <Sparkles size={15} color="#8b5cf6" />
                <span>AI Tools Hub</span>
              </span>
            </button>
            {AI_TOOLS.map((tool) => {
              const Icon = AI_ICONS[tool.id] || Sparkles;
              const active = route.page === 'ai-tool' && route.id === tool.id;
              return (
                <button
                  key={tool.id}
                  type="button"
                  className={`nav-item ${active ? 'active' : ''}`}
                  onClick={() => navClick({ page: 'ai-tool', id: tool.id })}
                >
                  <span className="nav-item-left">
                    <Icon size={15} color={active ? 'var(--accent-hover)' : tool.accent} />
                    <span>{tool.shortName}</span>
                  </span>
                </button>
              );
            })}
          </div>
        </div>

        <div>
          <div className="nav-section-label">
            <span>Resources</span>
          </div>
          <div className="nav-list">
            <button
              type="button"
              className={`nav-item ${route.page === 'comparisons' || route.page === 'comparison' ? 'active' : ''}`}
              onClick={() => navClick({ page: 'comparisons' })}
            >
              <span className="nav-item-left">
                <Scale size={15} color="#f59e0b" />
                <span>Tech Comparisons</span>
              </span>
            </button>
            <button
              type="button"
              className="nav-item"
              onClick={() => navClick({ page: 'chatbot' })}
            >
              <span className="nav-item-left">
                <MessageSquare size={15} color="var(--accent-hover)" />
                <span>Assistant Chatbot</span>
              </span>
            </button>
            <button
              type="button"
              className={`nav-item ${route.page === 'sitemap' ? 'active' : ''}`}
              onClick={() => navClick({ page: 'sitemap' })}
            >
              <span className="nav-item-left">
                <Map size={15} color="var(--text-muted)" />
                <span>Sitemap</span>
              </span>
            </button>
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
                <button
                  key={cat.id}
                  type="button"
                  className={`nav-item ${active ? 'active' : ''}`}
                  onClick={() => navClick({ page: 'interview', category: cat.id })}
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
                </button>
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
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => navClick({ page: 'contact' })}
            >
              <Building2 size={14} color="var(--accent-hover)" />
              <span className="theme-label">Contact Dnyansons</span>
            </button>
            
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
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => navClick({ page: 'contact' })}
            >
              Discuss a Project <ArrowRight size={13} />
            </button>
          </div>
        </main>
      </div>
    </div>
  );
}
