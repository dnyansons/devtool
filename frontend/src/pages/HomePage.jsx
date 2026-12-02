import React from 'react';
import {
  Braces,
  Binary,
  KeyRound,
  Database,
  Link2,
  Clock,
  Regex,
  ArrowRight,
  Sparkles,
  CheckCircle2,
  Bookmark,
  Terminal,
  FileCode2,
  Wand2,
  Scale,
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

export default function HomePage({ onNavigate, stats }) {
  const catMap = {};
  (stats?.categories || []).forEach((c) => {
    catMap[c.category] = c;
  });

  return (
    <div>
      <section className="hero-banner">
        <div>
          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6, marginBottom: 10 }} className="badge badge-accent">
            <Sparkles size={12} /> Go + MySQL + React Developer Workspace
          </div>
          <h1 className="hero-title">Free Developer Tools & Interview Mastery</h1>
          <p className="hero-desc">
            Zero-clutter utilities for JSON, Base64, JWT, SQL, URLs, Cron, and Regex—paired with AI Code & SQL
            assistants, tech comparisons, and a Go, PHP, and MySQL programming interview platform.
          </p>
        </div>

        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
          <div className="card-flat" style={{ padding: '12px 16px', minWidth: 130 }}>
            <div style={{ fontSize: 11, color: 'var(--text-dim)', fontWeight: 700 }}>INTERVIEW SOLVED</div>
            <div style={{ fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 6 }}>
              <CheckCircle2 size={18} color="var(--green)" />
              {stats ? `${stats.total_solved}/${stats.total_questions}` : '—'}
            </div>
          </div>
          <div className="card-flat" style={{ padding: '12px 16px', minWidth: 120 }}>
            <div style={{ fontSize: 11, color: 'var(--text-dim)', fontWeight: 700 }}>BOOKMARKS</div>
            <div style={{ fontSize: 22, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 6 }}>
              <Bookmark size={18} color="var(--amber)" />
              {stats ? stats.total_bookmarks : '—'}
            </div>
          </div>
        </div>
      </section>

      {/* Highest Priority: Free Developer Tools */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 18, fontWeight: 800 }}>Free Developer Tools</h2>
          <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Highest priority daily utilities with MySQL preset saving
          </div>
        </div>
        <span className="priority-pill">7 ESSENTIAL TOOLS</span>
      </div>

      <div className="grid-cards" style={{ marginBottom: 32 }}>
        {DEVELOPER_TOOLS.map((tool) => {
          const Icon = TOOL_ICONS[tool.id] || Braces;
          return (
            <div
              key={tool.id}
              className="tool-card"
              onClick={() => onNavigate({ page: 'tool', id: tool.id })}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div
                  className="icon-box"
                  style={{ background: `${tool.accent}22`, border: `1px solid ${tool.accent}44` }}
                >
                  <Icon size={18} color={tool.accent} />
                </div>
                <ArrowRight size={15} color="var(--text-dim)" />
              </div>
              <div style={{ fontWeight: 700, fontSize: 15 }}>{tool.name}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{tool.tagline}</div>
            </div>
          );
        })}
      </div>

      {/* AI Tools & Tech Comparisons */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Sparkles size={18} color="#8b5cf6" /> AI Tools & Tech Comparisons
          </h2>
          <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            AST-powered code explainer, natural-language SQL builder, and architecture tradeoff guides
          </div>
        </div>
      </div>

      <div className="grid-cards" style={{ marginBottom: 32 }}>
        {AI_TOOLS.map((tool) => {
          const Icon = tool.id === 'explain-code' ? FileCode2 : Wand2;
          return (
            <div
              key={tool.id}
              className="tool-card"
              onClick={() => onNavigate({ page: 'ai-tool', id: tool.id })}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div
                  className="icon-box"
                  style={{ background: `${tool.accent}22`, border: `1px solid ${tool.accent}44` }}
                >
                  <Icon size={18} color={tool.accent} />
                </div>
                <ArrowRight size={15} color="var(--text-dim)" />
              </div>
              <div style={{ fontWeight: 700, fontSize: 15 }}>{tool.name}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{tool.tagline}</div>
            </div>
          );
        })}
        <div
          className="tool-card"
          onClick={() => onNavigate({ page: 'comparisons' })}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div
              className="icon-box"
              style={{ background: 'rgba(245, 158, 11, 0.14)', border: '1px solid rgba(245, 158, 11, 0.35)' }}
            >
              <Scale size={18} color="#f59e0b" />
            </div>
            <ArrowRight size={15} color="var(--text-dim)" />
          </div>
          <div style={{ fontWeight: 700, fontSize: 15 }}>Developer Tech Comparisons</div>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
            Go vs PHP, MySQL vs PostgreSQL, REST vs GraphQL, JWT vs Cookies, and Mutex vs Channels.
          </div>
        </div>
      </div>

      {/* Programming Interview Platform */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Terminal size={18} color="var(--cyan)" /> Programming Interview Platform
          </h2>
          <div style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Curated Go, PHP, SQL questions, live coding challenges, output prediction, and practical exercises
          </div>
        </div>
      </div>

      <div className="grid-cards">
        {INTERVIEW_CATEGORIES.map((cat) => {
          const st = catMap[cat.id];
          const pct = st && st.total > 0 ? Math.round((st.solved / st.total) * 100) : 0;
          return (
            <div
              key={cat.id}
              className="tool-card"
              onClick={() => onNavigate({ page: 'interview', category: cat.id })}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span className="badge" style={{ background: `${cat.accent}22`, color: cat.accent }}>
                  {st ? `${st.total} Questions` : 'Explore'}
                </span>
                <span style={{ fontSize: 12, fontWeight: 700, color: 'var(--text-muted)' }}>{pct}% done</span>
              </div>
              <div style={{ fontWeight: 700, fontSize: 15 }}>{cat.name}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{cat.description}</div>
              <div
                style={{
                  height: 6,
                  borderRadius: 999,
                  background: 'var(--surface-3)',
                  overflow: 'hidden',
                  marginTop: 'auto',
                }}
              >
                <div
                  style={{
                    width: `${pct}%`,
                    height: '100%',
                    background: cat.accent,
                    transition: 'width 0.3s ease',
                  }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
