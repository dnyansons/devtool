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
  BookOpen,
  GitCompare,
  Code2,
  Hash,
  Key,
  ShieldCheck,
  Gauge,
} from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';

const AI_ICONS = {
  'explain-code': FileCode2,
  'sql-generator': Wand2,
  'sql-optimizer': Gauge,
};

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

export default function ToolsHubPage({ onNavigate, stats }) {
  const catMap = {};
  (stats?.categories || []).forEach((c) => {
    catMap[c.category] = c;
  });

  return (
    <div>
      <section className="hero-banner">
        <div>
          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6, marginBottom: 10 }} className="badge badge-accent">
            <Sparkles size={12} /> Dnyansons Developer Workspace
          </div>
          <h1 className="hero-title">Free Developer Tools &amp; Engineering Studio</h1>
          <p className="hero-desc">
            Zero-clutter utilities for JSON, Base64, JWT, SQL, URLs, Cron, Regex, Diffing, Hashing, UUIDs, and Codegen—paired with AI Code &amp; SQL
            assistants, structured study material, tech comparisons, and interview mastery.
          </p>
        </div>

        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <div className="card-flat" style={{ padding: '10px 14px', flex: '1 1 120px' }}>
            <div style={{ fontSize: 10.5, color: 'var(--text-dim)', fontWeight: 700 }}>INTERVIEW SOLVED</div>
            <div style={{ fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 6 }}>
              <CheckCircle2 size={16} color="var(--green)" />
              {stats ? `${stats.total_solved}/${stats.total_questions}` : '—'}
            </div>
          </div>
          <div className="card-flat" style={{ padding: '10px 14px', flex: '1 1 110px' }}>
            <div style={{ fontSize: 10.5, color: 'var(--text-dim)', fontWeight: 700 }}>BOOKMARKS</div>
            <div style={{ fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 6 }}>
              <Bookmark size={16} color="var(--amber)" />
              {stats ? stats.total_bookmarks : '—'}
            </div>
          </div>
        </div>
      </section>

      {/* Highest Priority: Free Developer Tools */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 16, fontWeight: 800 }}>Free Developer Tools</h2>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
            Daily utilities with MySQL snippet &amp; preset persistence
          </div>
        </div>
        <span className="priority-pill">{DEVELOPER_TOOLS.length} ESSENTIAL TOOLS</span>
      </div>

      <div className="grid-cards" style={{ marginBottom: 26 }}>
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
                  <Icon size={17} color={tool.accent} />
                </div>
                <ArrowRight size={14} color="var(--text-dim)" />
              </div>
              <div style={{ fontWeight: 700, fontSize: 14 }}>{tool.name}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{tool.tagline}</div>
            </div>
          );
        })}
      </div>

      {/* AI Tools, Study Material & Tech Comparisons */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 16, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Sparkles size={16} color="#8b5cf6" /> AI Tools, Study Guides &amp; Comparisons
          </h2>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
            AST-powered code explainer, natural-language SQL builder, stack cheatsheets, and architecture guides
          </div>
        </div>
      </div>

      <div className="grid-cards" style={{ marginBottom: 26 }}>
        {AI_TOOLS.map((tool) => {
          const Icon = AI_ICONS[tool.id] || Sparkles;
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
                  <Icon size={17} color={tool.accent} />
                </div>
                <ArrowRight size={14} color="var(--text-dim)" />
              </div>
              <div style={{ fontWeight: 700, fontSize: 14 }}>{tool.name}</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{tool.tagline}</div>
            </div>
          );
        })}

        <div className="tool-card" onClick={() => onNavigate({ page: 'study' })}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div
              className="icon-box"
              style={{ background: 'rgba(16, 185, 129, 0.14)', border: '1px solid rgba(16, 185, 129, 0.35)' }}
            >
              <BookOpen size={17} color="#10b981" />
            </div>
            <ArrowRight size={14} color="var(--text-dim)" />
          </div>
          <div style={{ fontWeight: 700, fontSize: 14 }}>Study Material &amp; Cheatsheets</div>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
            Structured engineering guides across Go, React JS, MySQL, PHP 8, Node.js, and Web Security.
          </div>
        </div>

        <div className="tool-card" onClick={() => onNavigate({ page: 'comparisons' })}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div
              className="icon-box"
              style={{ background: 'rgba(245, 158, 11, 0.14)', border: '1px solid rgba(245, 158, 11, 0.35)' }}
            >
              <Scale size={17} color="#f59e0b" />
            </div>
            <ArrowRight size={14} color="var(--text-dim)" />
          </div>
          <div style={{ fontWeight: 700, fontSize: 14 }}>Developer Tech Comparisons</div>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
            Go vs PHP, MySQL vs PostgreSQL, REST vs GraphQL, JWT vs Cookies, and Mutex vs Channels.
          </div>
        </div>
      </div>

      {/* Programming Interview Platform */}
      <div className="toolbar">
        <div>
          <h2 style={{ margin: 0, fontSize: 16, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Terminal size={16} color="var(--cyan)" /> Programming Interview Platform
          </h2>
          <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
            Curated Go, PHP, SQL, React, and Node.js questions, live coding challenges, and practical exercises
          </div>
        </div>
      </div>

      <div className="grid-cards" style={{ marginBottom: 24 }}>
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

      <div
        className="card-flat"
        style={{
          padding: 18,
          display: 'flex',
          flexWrap: 'wrap',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 14,
          borderColor: 'rgba(99, 102, 241, 0.35)',
        }}
      >
        <div>
          <strong style={{ fontSize: 15, display: 'block', marginBottom: 4 }}>
            Need Custom React, Go, PHP, or MySQL Engineering?
          </strong>
          <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>
            Score your production stack in 60 seconds with our Readiness Audit or request a tailored architecture estimate.
          </span>
        </div>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'audit' })}>
            <ShieldCheck size={14} color="var(--green)" /> 60s Readiness Audit
          </button>
          <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate({ page: 'contact' })}>
            Request Quote <ArrowRight size={13} />
          </button>
        </div>
      </div>
    </div>
  );
}
