import React, { useMemo, useState } from 'react';
import {
  ShieldCheck,
  Database,
  Activity,
  Gauge,
  ArrowRight,
  Copy,
  Check,
  MessageCircle,
  AlertTriangle,
  CheckCircle2,
  HelpCircle,
  RotateCcw,
} from 'lucide-react';
import { COMPANY_CONTACT } from '../data/catalog';
import { trackAnalyticsEvent } from '../utils/analytics';

const AUDIT_PILLARS = [
  { id: 'security', label: 'Security & Access', icon: ShieldCheck, accent: '#6366f1' },
  { id: 'database', label: 'MySQL & Scalability', icon: Database, accent: '#06b6d4' },
  { id: 'reliability', label: 'Reliability & QA', icon: Activity, accent: '#10b981' },
  { id: 'seo', label: 'Speed & SEO', icon: Gauge, accent: '#f59e0b' },
];

const AUDIT_CHECKS = [
  {
    id: 'sec-headers',
    pillar: 'security',
    title: 'HTTPS, HSTS, CSP & Strict CORS Origin Allowlists',
    detail: 'All traffic enforces HTTPS with HSTS, a non-wildcard script CSP, and explicit API CORS origins.',
    remediation: 'Add HSTS, strict CSP headers, and an explicit ALLOWED_ORIGINS allowlist on API routes.',
  },
  {
    id: 'sec-auth',
    pillar: 'security',
    title: 'Strong Token / Session Auth & Constant-Time Checks',
    detail: 'Admin/protected endpoints require high-entropy secrets verified in constant time (no weak defaults).',
    remediation: 'Rotate default tokens to 32+ byte secrets and isolate admin vs analytics privileges.',
  },
  {
    id: 'sec-sqli',
    pillar: 'security',
    title: 'Parameterized SQL & Least-Privilege DB Credentials',
    detail: 'Every query uses bound ? placeholders and read-only/sandboxed paths use restricted DB users.',
    remediation: 'Audit all dynamic queries for parameterization and split read-only MySQL accounts.',
  },
  {
    id: 'sec-ratelimit',
    pillar: 'security',
    title: 'Tiered Rate Limiting & Bounded Request Bodies',
    detail: 'Auth, contact, and compute endpoints enforce per-IP rate limits and strict JSON body size caps.',
    remediation: 'Add token-bucket rate limiting and MaxBytesReader limits behind trusted proxy headers.',
  },
  {
    id: 'db-indexes',
    pillar: 'database',
    title: 'Composite MySQL Indexing Verified With EXPLAIN',
    detail: 'High-frequency WHERE/JOIN/ORDER BY paths use covering or composite indexes without full table scans.',
    remediation: 'Run EXPLAIN ANALYZE on top queries and design leftmost-prefix composite InnoDB indexes.',
  },
  {
    id: 'db-pool',
    pillar: 'database',
    title: 'Connection Pooling, Context Timeouts & Slow-Query Caps',
    detail: 'DB pools bound MaxOpenConns/ConnMaxLifetime and every external or DB call uses a context timeout.',
    remediation: 'Tune connection pooling and add strict per-request context deadlines to prevent cascade stalls.',
  },
  {
    id: 'rel-tests',
    pillar: 'reliability',
    title: 'Automated Unit & Integration Test Coverage on Critical Flows',
    detail: 'Checkout, auth, validation, and data-mutation routes are covered by CI tests before every deploy.',
    remediation: 'Add automated HTTP/unit test coverage around core business rules and security boundaries.',
  },
  {
    id: 'rel-errors',
    pillar: 'reliability',
    title: 'Sanitized User Errors, Health Checks & Graceful Shutdown',
    detail: '500/DB errors log server-side without leaking stack/DSN details and servers drain cleanly on restart.',
    remediation: 'Replace raw internal error responses with sanitized messages and add graceful signal shutdown.',
  },
  {
    id: 'seo-meta',
    pillar: 'seo',
    title: 'Unique Canonicals, Open Graph & JSON-LD Schema',
    detail: 'Key landing and content pages serve clean URLs, canonical tags, sitemap.xml, and structured data.',
    remediation: 'Add route-aware canonical/OG metadata injection and automated XML sitemap generation.',
  },
  {
    id: 'seo-perf',
    pillar: 'seo',
    title: 'Code Splitting, Compression & Immutable Asset Caching',
    detail: 'JS bundles are split per route, gzip/brotli compressed, and hashed assets use long-lived Cache-Control.',
    remediation: 'Enable route-level code splitting, gzip compression, and immutable asset cache headers.',
  },
];

const STATUS_OPTIONS = [
  { value: 'pass', label: 'Done', points: 10 },
  { value: 'unsure', label: 'Not Sure', points: 4 },
  { value: 'fail', label: 'Needs Work', points: 0 },
];

const STACK_CHOICES = [
  'React + Go',
  'React + Node.js',
  'PHP 8 + MySQL',
  'Full-Stack Web + MySQL',
  'Flexible / Recommend Best Fit',
];

const STAGE_CHOICES = [
  'Pre-Launch / MVP',
  'Live Production App',
  'Scaling / High Traffic',
];

export default function ReadinessAuditPage({ onNavigate }) {
  const [stack, setStack] = useState(STACK_CHOICES[0]);
  const [stage, setStage] = useState(STAGE_CHOICES[1]);
  const [answers, setAnswers] = useState(() => {
    const initial = {};
    AUDIT_CHECKS.forEach((c, idx) => {
      initial[c.id] = idx % 3 === 0 ? 'pass' : 'unsure';
    });
    return initial;
  });
  const [copied, setCopied] = useState(false);

  const summary = useMemo(() => {
    let totalPoints = 0;
    const pillarScores = {};
    AUDIT_PILLARS.forEach((p) => {
      pillarScores[p.id] = { earned: 0, max: 0 };
    });

    const gaps = [];
    AUDIT_CHECKS.forEach((c) => {
      const state = answers[c.id] || 'unsure';
      const opt = STATUS_OPTIONS.find((o) => o.value === state) || STATUS_OPTIONS[1];
      totalPoints += opt.points;
      pillarScores[c.pillar].earned += opt.points;
      pillarScores[c.pillar].max += 10;
      if (state !== 'pass') {
        gaps.push({ ...c, state });
      }
    });

    const maxPoints = AUDIT_CHECKS.length * 10;
    const score = Math.round((totalPoints / maxPoints) * 100);
    let tier = 'Action Required';
    let tierColor = 'var(--rose)';
    if (score >= 80) {
      tier = 'Production-Ready';
      tierColor = 'var(--green)';
    } else if (score >= 55) {
      tier = 'Hardening Recommended';
      tierColor = 'var(--amber)';
    }

    return { score, tier, tierColor, pillarScores, gaps };
  }, [answers]);

  const setCheckState = (id, value) => {
    setAnswers((prev) => ({ ...prev, [id]: value }));
  };

  const resetAll = (val) => {
    const next = {};
    AUDIT_CHECKS.forEach((c) => {
      next[c.id] = val;
    });
    setAnswers(next);
  };

  const buildBriefText = () => {
    const gapLines =
      summary.gaps.length > 0
        ? summary.gaps
            .slice(0, 6)
            .map((g) => `- [${g.state === 'fail' ? 'Needs Work' : 'Not Sure'}] ${g.title} -> ${g.remediation}`)
            .join('\n')
        : '- All 10 readiness checks marked Done (looking for an independent architecture review).';

    return `Web App Readiness Audit Summary\n- Readiness Score: ${summary.score}% (${summary.tier})\n- Stack: ${stack}\n- Stage: ${stage}\n\nPriority Items (${summary.gaps.length} flagged):\n${gapLines}\n\nPlease share an architecture & hardening plan and estimated timeline.`;
  };

  const handleCopyBrief = async () => {
    try {
      await navigator.clipboard.writeText(buildBriefText());
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // Ignore clipboard failures
    }
  };

  const handleSendToContact = () => {
    trackAnalyticsEvent('audit_send_brief', {
      score: summary.score,
      stack,
      stage,
      gaps: summary.gaps.length,
    });
    onNavigate({
      page: 'contact',
      service: 'Security Hardening & Code Audit',
      tech_stack: stack,
      budget: summary.gaps.length >= 5 ? 'Full Product / 1–3 Months' : 'MVP / 2–4 Weeks',
      message: buildBriefText(),
    });
  };

  const whatsappHref = `https://wa.me/${COMPANY_CONTACT.whatsappNumber}?text=${encodeURIComponent(
    `Hello ${COMPANY_CONTACT.name}, I completed the Dnyansons Readiness Audit (${summary.score}% - ${summary.tier}) for our ${stack} app (${stage}) with ${summary.gaps.length} flagged item(s). I would like to discuss an audit & fix plan.`
  )}`;

  return (
    <div className="company-container" style={{ paddingTop: 28, paddingBottom: 56 }}>
      <section className="hero-banner" style={{ marginBottom: 24 }}>
        <div>
          <div
            className="badge badge-accent"
            style={{ marginBottom: 10, display: 'inline-flex', alignItems: 'center', gap: 6 }}
          >
            <ShieldCheck size={12} /> 60-SECOND ENGINEERING SELF-AUDIT
          </div>
          <h1 className="company-h1" style={{ marginBottom: 8 }}>
            Web App, Security &amp; <span className="text-gradient">MySQL Readiness Audit</span>
          </h1>
          <p className="company-lead" style={{ marginBottom: 14 }}>
            Benchmark your web application across Security, MySQL scalability, Reliability, and SEO in under a minute—and
            export a prioritized remediation brief directly to our engineering team.
          </p>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            <button type="button" className="btn btn-sm" onClick={() => resetAll('pass')}>
              <CheckCircle2 size={13} color="var(--green)" /> Mark All Done
            </button>
            <button type="button" className="btn btn-sm" onClick={() => resetAll('fail')}>
              <AlertTriangle size={13} color="var(--rose)" /> Mark All Needs Work
            </button>
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => {
                const init = {};
                AUDIT_CHECKS.forEach((c, idx) => {
                  init[c.id] = idx % 3 === 0 ? 'pass' : 'unsure';
                });
                setAnswers(init);
              }}
            >
              <RotateCcw size={13} /> Reset Sample
            </button>
          </div>
        </div>
      </section>

      <div className="split-2" style={{ alignItems: 'start', gap: 18 }}>
        {/* Left: Checklist Controls */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div className="card-flat">
            <div className="split-2">
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Primary Stack
                </label>
                <select className="select" value={stack} onChange={(e) => setStack(e.target.value)}>
                  {STACK_CHOICES.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Application Stage
                </label>
                <select className="select" value={stage} onChange={(e) => setStage(e.target.value)}>
                  {STAGE_CHOICES.map((st) => (
                    <option key={st} value={st}>
                      {st}
                    </option>
                  ))}
                </select>
              </div>
            </div>
          </div>

          {AUDIT_PILLARS.map((pillar) => {
            const Icon = pillar.icon;
            const checks = AUDIT_CHECKS.filter((c) => c.pillar === pillar.id);
            return (
              <div key={pillar.id} className="service-card" style={{ gap: 12 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <div
                      className="icon-box"
                      style={{ background: `${pillar.accent}22`, border: `1px solid ${pillar.accent}44` }}
                    >
                      <Icon size={16} color={pillar.accent} />
                    </div>
                    <strong style={{ fontSize: 15 }}>{pillar.label}</strong>
                  </div>
                  <span className="nav-badge">{checks.length} checks</span>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {checks.map((item) => {
                    const current = answers[item.id] || 'unsure';
                    return (
                      <div
                        key={item.id}
                        style={{
                          padding: 12,
                          borderRadius: 10,
                          background: 'var(--bg-subtle)',
                          border: '1px solid var(--border)',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 8,
                        }}
                      >
                        <div style={{ fontWeight: 700, fontSize: 13.5 }}>{item.title}</div>
                        <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{item.detail}</div>
                        <div className="admin-filter-pills">
                          {STATUS_OPTIONS.map((opt) => (
                            <button
                              key={opt.value}
                              type="button"
                              className={`admin-filter-pill ${current === opt.value ? 'active' : ''}`}
                              onClick={() => setCheckState(item.id, opt.value)}
                            >
                              {opt.label}
                            </button>
                          ))}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            );
          })}
        </div>

        {/* Right: Live Readiness Scorecard & Lead Conversion Panel */}
        <div className="service-card" style={{ gap: 14, position: 'sticky', top: 84 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
            <strong style={{ fontSize: 16 }}>Live Readiness Scorecard</strong>
            <span className="badge" style={{ background: 'var(--bg-subtle)', color: summary.tierColor }}>
              {summary.tier}
            </span>
          </div>

          <div className="stat-strip-item" style={{ padding: 16 }}>
            <div className="stat-strip-value" style={{ color: summary.tierColor }}>
              {summary.score}%
            </div>
            <div className="stat-strip-label">
              Overall Production Readiness · {summary.gaps.length} item(s) flagged for review
            </div>
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {AUDIT_PILLARS.map((p) => {
              const st = summary.pillarScores[p.id];
              const pct = st.max > 0 ? Math.round((st.earned / st.max) * 100) : 0;
              return (
                <div key={p.id}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12.5, marginBottom: 4 }}>
                    <span style={{ fontWeight: 600 }}>{p.label}</span>
                    <span className="mono" style={{ color: 'var(--text-muted)' }}>
                      {pct}%
                    </span>
                  </div>
                  <div className="admin-progress-bar">
                    <div className="admin-progress-fill" style={{ width: `${pct}%`, background: p.accent }} />
                  </div>
                </div>
              );
            })}
          </div>

          <div>
            <strong style={{ fontSize: 13.5, display: 'block', marginBottom: 8 }}>
              Prioritized Action Plan
            </strong>
            {summary.gaps.length === 0 ? (
              <div className="alert alert-ok" style={{ fontSize: 12.5 }}>
                <CheckCircle2 size={15} />
                <span>Every item is marked Done! Book a deep-dive penetration or MySQL EXPLAIN review anytime.</span>
              </div>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                {summary.gaps.slice(0, 4).map((g) => (
                  <div
                    key={g.id}
                    style={{
                      padding: '9px 11px',
                      borderRadius: 9,
                      background: 'var(--bg-subtle)',
                      border: '1px solid var(--border)',
                      fontSize: 12.5,
                      lineHeight: 1.5,
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontWeight: 700, marginBottom: 2 }}>
                      {g.state === 'fail' ? (
                        <AlertTriangle size={13} color="var(--rose)" />
                      ) : (
                        <HelpCircle size={13} color="var(--amber)" />
                      )}
                      <span>{g.title}</span>
                    </div>
                    <div style={{ color: 'var(--text-muted)' }}>{g.remediation}</div>
                  </div>
                ))}
                {summary.gaps.length > 4 && (
                  <div style={{ fontSize: 12, color: 'var(--text-dim)' }}>
                    + {summary.gaps.length - 4} more item(s) included in the exported brief.
                  </div>
                )}
              </div>
            )}
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: 8, paddingTop: 6 }}>
            <button type="button" className="btn btn-primary" onClick={handleSendToContact}>
              Send Audit &amp; Request Fix Plan <ArrowRight size={14} />
            </button>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              <a
                href={whatsappHref}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-sm btn-whatsapp"
                style={{ flex: '1 1 160px' }}
                onClick={() =>
                  trackAnalyticsEvent('audit_whatsapp_click', { score: summary.score, stack })
                }
              >
                <MessageCircle size={14} /> Discuss on WhatsApp
              </a>
              <button
                type="button"
                className="btn btn-sm"
                style={{ flex: '1 1 130px' }}
                onClick={handleCopyBrief}
              >
                {copied ? <Check size={14} color="var(--green)" /> : <Copy size={14} />}
                {copied ? 'Brief Copied' : 'Copy Audit Brief'}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
