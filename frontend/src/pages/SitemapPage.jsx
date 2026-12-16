import React, { useMemo, useState } from 'react';
import { Map, ExternalLink, Search, ArrowRight } from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS } from '../data/catalog';
import SpaLink from '../components/SpaLink';

export default function SitemapPage({ onNavigate, questions = [], comparisons = [], studyGuides = [] }) {
  const [filter, setFilter] = useState('');

  const q = filter.trim().toLowerCase();

  const groupedQuestions = useMemo(() => {
    const map = {};
    INTERVIEW_CATEGORIES.forEach((c) => {
      map[c.id] = [];
    });
    questions.forEach((item) => {
      if (q && !item.title.toLowerCase().includes(q) && !item.slug.toLowerCase().includes(q)) {
        return;
      }
      if (!map[item.category]) map[item.category] = [];
      map[item.category].push(item);
    });
    return map;
  }, [questions, q]);

  const totalUrls =
    15 + // /, /about, /services, /case-studies, /audit, /privacy-policy, /terms, /contact, /chatbot, /tools, /study, /ai-tools, /ai-tools/explain-code, /ai-tools/sql-generator, /comparisons
    DEVELOPER_TOOLS.length +
    studyGuides.length +
    INTERVIEW_CATEGORIES.length +
    comparisons.length +
    questions.length;

  return (
    <div>
      <div className="toolbar">
        <div>
          <h1 style={{ margin: 0, fontSize: 18, fontWeight: 800, display: 'flex', alignItems: 'center', gap: 8 }}>
            <Map size={18} color="var(--accent-hover)" /> Site Map &amp; URL Directory
          </h1>
          <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            All {totalUrls} SEO-friendly URLs indexed in <code className="mono">/sitemap.xml</code>
          </div>
        </div>

        <div className="toolbar-group">
          <a className="btn btn-sm" href="/sitemap.xml" target="_blank" rel="noreferrer">
            <ExternalLink size={14} /> sitemap.xml
          </a>
          <a className="btn btn-sm" href="/robots.txt" target="_blank" rel="noreferrer">
            <ExternalLink size={14} /> robots.txt
          </a>
        </div>
      </div>

      <div className="card-flat" style={{ padding: 14, marginBottom: 18 }}>
        <div style={{ position: 'relative' }}>
          <Search
            size={15}
            color="var(--text-dim)"
            style={{ position: 'absolute', left: 11, top: '50%', transform: 'translateY(-50%)' }}
          />
          <input
            className="input"
            style={{ paddingLeft: 34 }}
            placeholder="Filter URLs, study guides, or question titles..."
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
          />
        </div>
      </div>

      <div className="split-2" style={{ marginBottom: 18 }}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              Company Pages &amp; Hubs
            </strong>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <SpaLink route={{ page: 'home' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Company Home</span>
              </SpaLink>
              <SpaLink route={{ page: 'about' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/about</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>About Us</span>
              </SpaLink>
              <SpaLink route={{ page: 'services' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/services</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Services</span>
              </SpaLink>
              <SpaLink route={{ page: 'case-studies' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/case-studies</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Case Studies &amp; Estimator</span>
              </SpaLink>
              <SpaLink route={{ page: 'audit' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/audit</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Readiness Audit</span>
              </SpaLink>
              <SpaLink route={{ page: 'contact' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/contact</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Contact</span>
              </SpaLink>
              <SpaLink route={{ page: 'chatbot' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/chatbot</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Assistant Chatbot</span>
              </SpaLink>
              <SpaLink route={{ page: 'privacy-policy' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/privacy-policy</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Privacy Policy</span>
              </SpaLink>
              <SpaLink route={{ page: 'terms' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/terms</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Terms of Service</span>
              </SpaLink>
              <SpaLink route={{ page: 'tools-hub' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/tools</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Tools Hub</span>
              </SpaLink>
              <SpaLink route={{ page: 'study' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--green)' }}>/study</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Study Material Hub</span>
              </SpaLink>
            </div>
          </div>

          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              Free Developer Tools ({DEVELOPER_TOOLS.length})
            </strong>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {DEVELOPER_TOOLS.filter((t) => !q || t.name.toLowerCase().includes(q) || t.slug.includes(q)).map((t) => (
                <SpaLink
                  key={t.id}
                  route={{ page: 'tool', id: t.id }}
                  onNavigate={onNavigate}
                  className="nav-item"
                >
                  <span className="mono" style={{ fontSize: 12.5, color: 'var(--cyan)' }}>/tools/{t.slug}</span>
                  <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>{t.shortName}</span>
                </SpaLink>
              ))}
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              Study Material &amp; Cheatsheets ({studyGuides.length + 1})
            </strong>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <SpaLink route={{ page: 'study' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--green)' }}>/study</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>All Study Guides</span>
              </SpaLink>
              {studyGuides
                .filter((g) => !q || g.title.toLowerCase().includes(q) || g.slug.includes(q))
                .map((g) => (
                  <SpaLink
                    key={g.slug}
                    route={{ page: 'study-detail', slug: g.slug }}
                    onNavigate={onNavigate}
                    className="nav-item"
                  >
                    <span className="mono" style={{ fontSize: 12.5, color: 'var(--green)' }}>/study/{g.slug}</span>
                    <ArrowRight size={13} color="var(--text-dim)" />
                  </SpaLink>
                ))}
            </div>
          </div>

          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              AI Tools ({AI_TOOLS.length + 1})
            </strong>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <SpaLink route={{ page: 'ai-hub' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: 'var(--accent-hover)' }}>/ai-tools</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>AI Tools Hub</span>
              </SpaLink>
              {AI_TOOLS.map((t) => (
                <SpaLink
                  key={t.id}
                  route={{ page: 'ai-tool', id: t.id }}
                  onNavigate={onNavigate}
                  className="nav-item"
                >
                  <span className="mono" style={{ fontSize: 12.5, color: 'var(--accent-hover)' }}>/ai-tools/{t.slug}</span>
                  <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>{t.shortName}</span>
                </SpaLink>
              ))}
            </div>
          </div>

          <div className="card-flat">
            <strong style={{ fontSize: 14, display: 'block', marginBottom: 10 }}>
              Tech Comparisons ({comparisons.length + 1})
            </strong>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <SpaLink route={{ page: 'comparisons' }} onNavigate={onNavigate} className="nav-item">
                <span className="mono" style={{ fontSize: 12.5, color: '#f59e0b' }}>/comparisons</span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>All Comparisons</span>
              </SpaLink>
              {comparisons
                .filter((c) => !q || c.title.toLowerCase().includes(q) || c.slug.includes(q))
                .map((c) => (
                  <SpaLink
                    key={c.slug}
                    route={{ page: 'comparison', slug: c.slug }}
                    onNavigate={onNavigate}
                    className="nav-item"
                  >
                    <span className="mono" style={{ fontSize: 12.5, color: '#f59e0b' }}>/comparisons/{c.slug}</span>
                    <ArrowRight size={13} color="var(--text-dim)" />
                  </SpaLink>
                ))}
            </div>
          </div>
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {INTERVIEW_CATEGORIES.map((cat) => {
          const list = groupedQuestions[cat.id] || [];
          if (q && list.length === 0 && !cat.name.toLowerCase().includes(q)) return null;
          return (
            <div key={cat.id} className="card-flat">
              <div className="toolbar" style={{ marginBottom: 10 }}>
                <SpaLink
                  route={{ page: 'interview', category: cat.id }}
                  onNavigate={onNavigate}
                  className="btn btn-sm"
                  style={{ whiteSpace: 'normal', flexWrap: 'wrap', textAlign: 'left', maxWidth: '100%', textDecoration: 'none' }}
                >
                  <strong>{cat.name}</strong>
                  <span className="mono" style={{ color: 'var(--cyan)', wordBreak: 'break-all' }}>/interview/{cat.slug}</span>
                </SpaLink>
                <span className="badge badge-accent">{list.length} questions</span>
              </div>

              <div className="grid-cards" style={{ gridTemplateColumns: 'repeat(auto-fill, minmax(min(240px, 100%), 1fr))', gap: 8 }}>
                {list.map((item) => (
                  <SpaLink
                    key={item.slug}
                    route={{ page: 'question', slug: item.slug, category: item.category }}
                    onNavigate={onNavigate}
                    questions={questions}
                    className="nav-item"
                    style={{
                      padding: '8px 10px',
                      background: 'var(--bg-subtle)',
                      border: '1px solid var(--border)',
                    }}
                  >
                    <span style={{ fontSize: 12.5, textAlign: 'left', color: 'var(--text)' }}>{item.title}</span>
                  </SpaLink>
                ))}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
