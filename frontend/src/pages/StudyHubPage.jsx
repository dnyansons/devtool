import React, { useEffect, useState } from 'react';
import {
  BookOpen,
  Search,
  Clock,
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  Copy,
  Check,
  Terminal,
  Wrench,
  Scale,
  Lightbulb,
} from 'lucide-react';
import { api } from '../api/client';
import { STUDY_STACKS, INTERVIEW_CATEGORIES, DEVELOPER_TOOLS } from '../data/catalog';
import MarkdownLite from '../components/MarkdownLite';
import { PageLoader } from '../components/Loader';

function stackBadgeColor(stack) {
  const found = STUDY_STACKS.find((s) => s.id === stack);
  return found ? found.accent : '#6366f1';
}

export default function StudyHubPage({ slug, onNavigate }) {
  const [guides, setGuides] = useState([]);
  const [selected, setSelected] = useState(null);
  const [stackFilter, setStackFilter] = useState('all');
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [copiedKey, setCopiedKey] = useState('');

  useEffect(() => {
    if (slug) {
      setLoading(true);
      api
        .getStudyGuide(slug)
        .then(setSelected)
        .catch(() => setSelected(null))
        .finally(() => setLoading(false));
      return;
    }

    setSelected(null);
    setLoading(true);
    const timer = setTimeout(() => {
      api
        .listStudyGuides({ stack: stackFilter, search })
        .then((res) => setGuides(res.guides || []))
        .catch(() => setGuides([]))
        .finally(() => setLoading(false));
    }, 120);
    return () => clearTimeout(timer);
  }, [slug, stackFilter, search]);

  const copySnippet = (key, text) => {
    if (navigator.clipboard) {
      navigator.clipboard.writeText(text).catch(() => {});
    }
    setCopiedKey(key);
    setTimeout(() => setCopiedKey(''), 1600);
  };

  if (slug) {
    if (loading) {
      return (
        <PageLoader
          label="Loading study guide"
          sublabel="Fetching lessons & production cheatsheets..."
          variant="detail"
        />
      );
    }

    if (!selected) {
      return (
        <div className="card-flat" style={{ padding: 32, textAlign: 'center' }}>
          <p style={{ marginTop: 0 }}>Study guide not found.</p>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'study' })}>
            <ArrowLeft size={14} /> Back to Study Material
          </button>
        </div>
      );
    }

    const accent = stackBadgeColor(selected.stack);
    const relatedCat = INTERVIEW_CATEGORIES.find((c) => c.id === selected.interview_category);
    const relatedTool = DEVELOPER_TOOLS.find((t) => t.id === selected.related_tool_id);

    return (
      <div>
        <div className="toolbar" style={{ marginBottom: 16 }}>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'study' })}>
            <ArrowLeft size={14} /> All Study Guides
          </button>
          <div className="toolbar-group">
            <span className="badge" style={{ background: `${accent}22`, color: accent }}>
              {selected.stack}
            </span>
            <span className="badge badge-accent">{selected.level}</span>
            <span className="badge badge-cyan">
              <Clock size={11} /> {selected.read_minutes} min read
            </span>
          </div>
        </div>

        <div className="card-flat" style={{ marginBottom: 16 }}>
          <h1 style={{ margin: '0 0 6px 0', fontSize: 18, fontWeight: 800, letterSpacing: '-0.02em' }}>
            {selected.title}
          </h1>
          <p style={{ margin: '0 0 12px 0', color: 'var(--text-muted)', fontSize: 13.5, lineHeight: 1.55 }}>
            {selected.summary}
          </p>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {(selected.tags || []).map((tag) => (
              <span key={tag} className="nav-badge">
                {tag}
              </span>
            ))}
          </div>
        </div>

        {/* Structured Lesson Sections */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14, marginBottom: 16 }}>
          {(selected.sections || []).map((sec, idx) => {
            const copyId = `${selected.slug}-${idx}`;
            return (
              <section key={idx} className="card-flat">
                <h2 style={{ margin: '0 0 8px 0', fontSize: 16, fontWeight: 800 }}>{sec.heading}</h2>
                <MarkdownLite text={sec.body} />

                {sec.code_snippet && (
                  <div style={{ marginTop: 14 }}>
                    <div
                      style={{
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'center',
                        marginBottom: 6,
                      }}
                    >
                      <span className="mono" style={{ fontSize: 11.5, color: 'var(--text-dim)' }}>
                        {sec.language || selected.stack}
                      </span>
                      <button
                        type="button"
                        className="btn btn-sm"
                        onClick={() => copySnippet(copyId, sec.code_snippet)}
                      >
                        {copiedKey === copyId ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
                        {copiedKey === copyId ? 'Copied' : 'Copy'}
                      </button>
                    </div>
                    <pre className="code-panel mono">{sec.code_snippet}</pre>
                  </div>
                )}

                {sec.key_takeaway && (
                  <div className="alert alert-info" style={{ marginTop: 14 }}>
                    <Lightbulb size={16} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 2 }} />
                    <div>
                      <strong>Key Takeaway: </strong>
                      {sec.key_takeaway}
                    </div>
                  </div>
                )}
              </section>
            );
          })}
        </div>

        {/* Quick Reference Cheatsheet */}
        {(selected.cheatsheet || []).length > 0 && (
          <div className="card-flat" style={{ marginBottom: 18 }}>
            <h2 style={{ margin: '0 0 12px 0', fontSize: 16, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
              <CheckCircle2 size={18} color="var(--green)" /> Production &amp; Interview Cheatsheet
            </h2>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {selected.cheatsheet.map((rule, i) => (
                <div key={i} style={{ display: 'flex', gap: 10, alignItems: 'flex-start', fontSize: 13.5 }}>
                  <CheckCircle2 size={15} color="var(--green)" style={{ flexShrink: 0, marginTop: 3 }} />
                  <span style={{ color: 'var(--text)' }}>{rule}</span>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Next Step Cross-Links */}
        <div className="card-flat">
          <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
            Put This Guide into Practice
          </strong>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10 }}>
            {relatedCat && (
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => onNavigate({ page: 'interview', category: relatedCat.id })}
              >
                <Terminal size={14} /> Practice {relatedCat.shortName} Interview Questions
              </button>
            )}
            {relatedTool && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => onNavigate({ page: 'tool', id: relatedTool.id })}
              >
                <Wrench size={14} /> Open {relatedTool.shortName}
              </button>
            )}
            {selected.related_comparison && (
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => onNavigate({ page: 'comparison', slug: selected.related_comparison })}
              >
                <Scale size={14} /> Read Architecture Comparison
              </button>
            )}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div>
      <section className="hero-banner">
        <div>
          <div className="badge badge-accent" style={{ marginBottom: 10 }}>
            <BookOpen size={12} /> Study Material &amp; Cheatsheets
          </div>
          <h1 className="hero-title">Developer Study Guides</h1>
          <p className="hero-desc">
            Practical, concise engineering references across Go, React JS, MySQL/SQL, PHP 8+, Node.js, and Web
            Security—paired directly with our interview practice tracks and developer tools.
          </p>
        </div>

        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => onNavigate({ page: 'comparisons' })}
          >
            <Scale size={14} /> Tech Comparisons
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            onClick={() => onNavigate({ page: 'interview', category: 'go' })}
          >
            <Terminal size={14} /> Interview Practice
          </button>
        </div>
      </section>

      {/* Stack Filter Tabs + Search */}
      <div className="card-flat" style={{ padding: 14, marginBottom: 18 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 12 }}>
          {STUDY_STACKS.map((st) => (
            <button
              key={st.id}
              type="button"
              className={`btn btn-sm ${stackFilter === st.id ? 'btn-primary' : ''}`}
              onClick={() => setStackFilter(st.id)}
            >
              {st.label}
            </button>
          ))}
        </div>

        <div style={{ position: 'relative' }}>
          <Search
            size={15}
            color="var(--text-dim)"
            style={{ position: 'absolute', left: 11, top: '50%', transform: 'translateY(-50%)' }}
          />
          <input
            className="input"
            style={{ paddingLeft: 34 }}
            placeholder="Search study guides by topic, stack, or keyword..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
      </div>

      {loading ? (
        <PageLoader
          label="Loading study material"
          sublabel="Fetching structured guides & stack cheatsheets..."
          variant="cards"
          count={3}
        />
      ) : guides.length === 0 ? (
        <div className="card-flat" style={{ padding: 32, textAlign: 'center', color: 'var(--text-muted)' }}>
          No study guides matched your filter.
        </div>
      ) : (
        <div className="grid-cards" style={{ marginBottom: 24 }}>
          {guides.map((g) => {
            const accent = stackBadgeColor(g.stack);
            return (
              <div
                key={g.slug}
                className="tool-card"
                onClick={() => onNavigate({ page: 'study-detail', slug: g.slug })}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <span className="badge" style={{ background: `${accent}22`, color: accent }}>
                    {g.stack}
                  </span>
                  <span style={{ fontSize: 12, color: 'var(--text-dim)', display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                    <Clock size={12} /> {g.read_minutes} min
                  </span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 15.5, lineHeight: 1.35 }}>{g.title}</div>
                <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>{g.summary}</div>
                <div
                  style={{
                    marginTop: 'auto',
                    paddingTop: 8,
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    fontSize: 12,
                    color: 'var(--accent-hover)',
                    fontWeight: 600,
                  }}
                >
                  <span>
                    {(g.sections || []).length} lessons · {(g.cheatsheet || []).length} cheatsheet rules
                  </span>
                  <ArrowRight size={14} />
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
