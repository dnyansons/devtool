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
} from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';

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
          <div className="brand" onClick={() => navClick({ page: 'home' })}>
            <div className="brand-logo">DS</div>
            <div>
              <div className="brand-title">Dnyansons</div>
              <div className="brand-sub">Tools & Interview Studio</div>
            </div>
          </div>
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
            className={`nav-item ${route.page === 'home' ? 'active' : ''}`}
            onClick={() => navClick({ page: 'home' })}
          >
            <span className="nav-item-left">
              <LayoutDashboard size={15} />
              <span>Workspace Home</span>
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
            <span>Comparisons</span>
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
                  Search tools, Go, PHP, SQL...
                </span>
              </span>
              <span className="kbd">Ctrl K</span>
            </button>
          </div>

          <div className="topbar-actions">
            <div className="status-pill" title="Go API & MySQL connection status">
              <span className={`dot ${health?.mysql ? 'ok' : 'err'}`} />
              <span className="status-pill-text">
                {health?.mysql ? 'Go + MySQL Online' : 'Connecting...'}
              </span>
            </div>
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

        <main className="page-content">{children}</main>
      </div>
    </div>
  );
}
