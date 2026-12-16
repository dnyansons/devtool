import React, { useEffect, useMemo, useState } from 'react';
import {
  Briefcase,
  CheckCircle2,
  ArrowRight,
  Calculator,
  Quote,
  Sparkles,
  Layers,
  Copy,
  Check,
  MessageCircle,
} from 'lucide-react';
import { CASE_STUDIES, CLIENT_TESTIMONIALS, COMPANY_CONTACT, INDUSTRY_DOMAINS } from '../data/catalog';
import { trackAnalyticsEvent } from '../utils/analytics';

const ESTIMATOR_MODULES = [
  { id: 'auth', label: 'Role-Based Auth & Audit Trails', weeks: 1 },
  { id: 'payments', label: 'Payment Gateway, Webhooks & Invoicing', weeks: 1.5 },
  { id: 'media', label: 'Video / Audio Upload, Streaming & CDN', weeks: 2.5 },
  { id: 'compliance', label: 'Healthcare / Privacy Access Controls', weeks: 1.5 },
  { id: 'analytics', label: 'Admin Dashboard & Reporting Exports', weeks: 1 },
  { id: 'seo', label: 'SEO Landing Pages, Sitemap & Blog/CMS', weeks: 1 },
];

const PRODUCT_TYPES = [
  { id: 'mvp', label: 'Startup MVP / Web Portal', baseWeeks: 2 },
  { id: 'saas', label: 'Full SaaS / Business Suite', baseWeeks: 4 },
  { id: 'marketplace', label: 'Multi-Vendor Marketplace / OTT', baseWeeks: 5 },
  { id: 'modernization', label: 'Legacy Upgrade & MySQL Tuning', baseWeeks: 2 },
];

export default function CaseStudiesPage({ initialDomain = 'all', onNavigate }) {
  const [selectedDomain, setSelectedDomain] = useState(initialDomain || 'all');
  const [copiedScope, setCopiedScope] = useState(false);

  useEffect(() => {
    if (initialDomain) {
      setSelectedDomain(initialDomain);
    }
  }, [initialDomain]);

  // Project Scope & Estimate Calculator state
  const [estDomain, setEstDomain] = useState(INDUSTRY_DOMAINS[0].title);
  const [estType, setEstType] = useState('mvp');
  const [estStack, setEstStack] = useState('React + Go');
  const [estModules, setEstModules] = useState(['auth', 'analytics']);

  const filteredStudies = useMemo(() => {
    if (!selectedDomain || selectedDomain === 'all') return CASE_STUDIES;
    return CASE_STUDIES.filter((cs) => cs.domainId === selectedDomain);
  }, [selectedDomain]);

  const estimate = useMemo(() => {
    const product = PRODUCT_TYPES.find((p) => p.id === estType) || PRODUCT_TYPES[0];
    const modWeeks = estModules.reduce((sum, id) => {
      const m = ESTIMATOR_MODULES.find((item) => item.id === id);
      return sum + (m ? m.weeks : 0);
    }, 0);
    const minWeeks = Math.max(2, Math.round(product.baseWeeks + modWeeks));
    const maxWeeks = minWeeks + Math.max(1, Math.round(minWeeks * 0.3));
    const budgetBracket =
      minWeeks <= 4 ? 'MVP / 2–4 Weeks' : minWeeks <= 8 ? 'Full Product / 1–3 Months' : 'Ongoing Retainer';
    const phase1Weeks = Math.max(1, Math.round(minWeeks * 0.25));
    const phase3Weeks = 1;
    const phase2Weeks = Math.max(1, minWeeks - phase1Weeks - phase3Weeks);
    return {
      product,
      minWeeks,
      maxWeeks,
      budgetBracket,
      milestones: [
        `Wk 1${phase1Weeks > 1 ? `–${phase1Weeks}` : ''}: Architecture & MySQL Schema`,
        `Wk ${phase1Weeks + 1}–${phase1Weeks + phase2Weeks}: Core UI & API Sprints`,
        `Final Wk: QA, Security Hardening & Launch`,
      ],
    };
  }, [estType, estModules]);

  const toggleModule = (id) => {
    setEstModules((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  };

  const buildScopeSummary = () => {
    const moduleLabels = estModules
      .map((id) => ESTIMATOR_MODULES.find((m) => m.id === id)?.label)
      .filter(Boolean)
      .join(', ');
    return `Estimated Scope (${estimate.minWeeks}–${estimate.maxWeeks} weeks)\n- Domain: ${estDomain}\n- Build Type: ${estimate.product.label}\n- Preferred Stack: ${estStack}\n- Key Modules: ${moduleLabels || 'Core workflow only'}\n\nPlease share architecture recommendations and milestone schedule.`;
  };

  const handleCopyScope = async () => {
    try {
      await navigator.clipboard.writeText(buildScopeSummary());
      setCopiedScope(true);
      setTimeout(() => setCopiedScope(false), 1800);
    } catch {
      // Ignore clipboard failures
    }
  };

  const handleSendScope = () => {
    trackAnalyticsEvent('estimator_send', {
      domain: estDomain,
      build_type: estType,
      stack: estStack,
      weeks: estimate.minWeeks,
    });
    onNavigate({
      page: 'contact',
      service: estDomain,
      tech_stack: estStack,
      budget: estimate.budgetBracket,
      message: buildScopeSummary(),
    });
  };

  const whatsappEstimateHref = `https://wa.me/${COMPANY_CONTACT.whatsappNumber}?text=${encodeURIComponent(
    `Hello ${COMPANY_CONTACT.name}, I used the Dnyansons Scope Estimator:\n- Domain: ${estDomain}\n- Type: ${estimate.product.label}\n- Stack: ${estStack}\n- Est. Timeline: ${estimate.minWeeks}–${estimate.maxWeeks} weeks (${estModules.length} modules)\nCan we discuss next steps?`
  )}`;

  return (
    <div className="company-container" style={{ paddingTop: 28, paddingBottom: 56 }}>
      {/* Hero Banner */}
      <section className="hero-banner" style={{ marginBottom: 24 }}>
        <div>
          <div className="badge badge-accent" style={{ marginBottom: 10, display: 'inline-flex', alignItems: 'center', gap: 6 }}>
            <Briefcase size={12} /> 15+ YEARS ARCHITECTURE PORTFOLIO
          </div>
          <h1 className="company-h1" style={{ marginBottom: 8 }}>
            Case Studies Across <span className="text-gradient">E-Commerce, Multimedia &amp; Healthcare</span>.
          </h1>
          <p className="company-lead" style={{ marginBottom: 16 }}>
            Real-world production blueprints showing how we pair React, Go, PHP, Node.js, and MySQL to solve traffic spikes,
            streaming pipelines, compliance workflows, and financial integrity.
          </p>
          <div className="hero-cta-row">
            <a href="#scope-estimator" className="btn btn-primary" style={{ textDecoration: 'none' }}>
              <Calculator size={14} /> Estimate Your Project Scope
            </a>
            <button type="button" className="btn" onClick={() => onNavigate({ page: 'contact' })}>
              Start a Conversation <ArrowRight size={14} />
            </button>
          </div>
        </div>
      </section>

      {/* Filter Pills */}
      <section className="company-section" style={{ paddingTop: 4 }}>
        <div className="company-section-header" style={{ marginBottom: 14 }}>
          <div>
            <span className="priority-pill">ARCHITECTURE CASE STUDIES</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              Filter by Industry Vertical
            </h2>
          </div>
        </div>

        <div className="admin-filter-pills" style={{ marginBottom: 18 }}>
          <button
            type="button"
            className={`admin-filter-pill ${selectedDomain === 'all' ? 'active' : ''}`}
            onClick={() => setSelectedDomain('all')}
          >
            All Domains ({CASE_STUDIES.length})
          </button>
          {INDUSTRY_DOMAINS.map((d) => (
            <button
              key={d.id}
              type="button"
              className={`admin-filter-pill ${selectedDomain === d.id ? 'active' : ''}`}
              onClick={() => setSelectedDomain(d.id)}
            >
              {d.badge}
            </button>
          ))}
        </div>

        <div className="company-grid-2">
          {filteredStudies.map((cs) => (
            <article key={cs.id} className="service-card" style={{ gap: 12 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <span className="badge badge-accent">{cs.badge}</span>
                <span className="nav-badge">{cs.timeline}</span>
              </div>

              <div>
                <h3 style={{ margin: '0 0 4px 0', fontSize: 16, fontWeight: 800 }}>{cs.title}</h3>
                <div style={{ fontSize: 12, color: 'var(--text-dim)', fontWeight: 600 }}>{cs.clientType}</div>
              </div>

              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                {cs.metrics.map((m) => (
                  <span key={m} className="stat-chip" style={{ fontSize: 12, color: 'var(--green)', fontWeight: 700 }}>
                    {m}
                  </span>
                ))}
              </div>

              <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                <strong style={{ color: 'var(--text)' }}>Challenge:</strong> {cs.challenge}
              </div>
              <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                <strong style={{ color: 'var(--text)' }}>Solution:</strong> {cs.solution}
              </div>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                {cs.architectureHighlights.map((item) => (
                  <div key={item} style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5 }}>
                    <CheckCircle2 size={13} color="var(--green)" style={{ flexShrink: 0 }} />
                    <span>{item}</span>
                  </div>
                ))}
              </div>

              <div
                style={{
                  marginTop: 'auto',
                  paddingTop: 10,
                  borderTop: '1px solid var(--border)',
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  flexWrap: 'wrap',
                  gap: 8,
                }}
              >
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                  {cs.stack.map((st) => (
                    <span key={st} className="nav-badge">
                      {st}
                    </span>
                  ))}
                </div>
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={() => onNavigate({ page: 'contact', service: cs.domainTitle })}
                >
                  Request Similar Build <ArrowRight size={13} />
                </button>
              </div>
            </article>
          ))}
        </div>
      </section>

      {/* Client Testimonials */}
      <section className="company-section" style={{ paddingTop: 16 }}>
        <div className="company-section-header">
          <div>
            <span className="badge badge-cyan">CLIENT FEEDBACK</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              What Engineering &amp; Product Leaders Say
            </h2>
          </div>
        </div>

        <div className="company-grid-3">
          {CLIENT_TESTIMONIALS.map((t) => (
            <div key={t.domain} className="service-card" style={{ gap: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Quote size={18} color="var(--accent-hover)" />
                <span className="nav-badge">{t.domain}</span>
              </div>
              <p style={{ margin: 0, fontSize: 13.5, color: 'var(--text)', lineHeight: 1.6 }}>
                &ldquo;{t.quote}&rdquo;
              </p>
              <div style={{ marginTop: 'auto', paddingTop: 8, borderTop: '1px solid var(--border)', fontSize: 12.5 }}>
                <div style={{ fontWeight: 700 }}>{t.author}</div>
                <div style={{ color: 'var(--text-dim)' }}>{t.company}</div>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Interactive Project Scope & Timeline Estimator */}
      <section id="scope-estimator" className="company-section" style={{ paddingTop: 16 }}>
        <div className="company-hero-card" style={{ alignItems: 'start' }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <div>
              <span className="badge badge-accent" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <Calculator size={12} /> INTERACTIVE SCOPE ESTIMATOR
              </span>
              <h2 style={{ margin: '8px 0 4px 0', fontSize: 18, fontWeight: 800 }}>
                Plan Your Timeline &amp; Architecture in 30 Seconds
              </h2>
              <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)' }}>
                Select your industry, build type, and core capabilities to generate a realistic sprint timeline and pre-fill your inquiry.
              </p>
            </div>

            <div className="split-2">
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Industry Vertical
                </label>
                <select className="select" value={estDomain} onChange={(e) => setEstDomain(e.target.value)}>
                  {INDUSTRY_DOMAINS.map((d) => (
                    <option key={d.id} value={d.title}>
                      {d.title}
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Preferred Tech Stack
                </label>
                <select className="select" value={estStack} onChange={(e) => setEstStack(e.target.value)}>
                  <option value="React + Go">React + Go</option>
                  <option value="React + Node.js">React + Node.js</option>
                  <option value="PHP 8 + MySQL">PHP 8 + MySQL</option>
                  <option value="Full-Stack Web + MySQL">Full-Stack Web + MySQL</option>
                  <option value="Flexible / Recommend Best Fit">Flexible / Recommend Best Fit</option>
                </select>
              </div>
            </div>

            <div>
              <div style={{ fontSize: 12, fontWeight: 700, marginBottom: 6 }}>Build Stage</div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                {PRODUCT_TYPES.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    className={`admin-filter-pill ${estType === p.id ? 'active' : ''}`}
                    onClick={() => setEstType(p.id)}
                  >
                    {p.label}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <div style={{ fontSize: 12, fontWeight: 700, marginBottom: 6 }}>Capabilities Needed</div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                {ESTIMATOR_MODULES.map((m) => {
                  const selected = estModules.includes(m.id);
                  return (
                    <button
                      key={m.id}
                      type="button"
                      className={`admin-filter-pill ${selected ? 'active' : ''}`}
                      onClick={() => toggleModule(m.id)}
                    >
                      {selected ? '✓ ' : '+ '}
                      {m.label}
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          <div className="service-card" style={{ gap: 12, background: 'var(--bg-subtle)' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <Layers size={16} color="var(--accent-hover)" />
              <strong style={{ fontSize: 15 }}>Estimated Delivery Plan</strong>
            </div>

            <div className="stat-strip-item" style={{ padding: 14 }}>
              <div className="stat-strip-value">
                {estimate.minWeeks}–{estimate.maxWeeks} Weeks
              </div>
              <div className="stat-strip-label">Estimated Iteration Window ({estimate.budgetBracket})</div>
            </div>

            <div style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.6 }}>
              <div>
                <strong style={{ color: 'var(--text)' }}>Domain:</strong> {estDomain}
              </div>
              <div>
                <strong style={{ color: 'var(--text)' }}>Stack:</strong> {estStack}
              </div>
              <div>
                <strong style={{ color: 'var(--text)' }}>Modules Selected:</strong> {estModules.length}
              </div>
            </div>

            <div
              style={{
                padding: '10px 12px',
                borderRadius: 10,
                background: 'var(--surface)',
                border: '1px solid var(--border)',
                display: 'flex',
                flexDirection: 'column',
                gap: 5,
              }}
            >
              <strong style={{ fontSize: 12, color: 'var(--text)' }}>Sprint Roadmap</strong>
              {estimate.milestones.map((m) => (
                <div key={m} style={{ fontSize: 12, color: 'var(--text-muted)', display: 'flex', alignItems: 'center', gap: 6 }}>
                  <CheckCircle2 size={12} color="var(--green)" style={{ flexShrink: 0 }} />
                  <span>{m}</span>
                </div>
              ))}
            </div>

            <div style={{ fontSize: 12, color: 'var(--text-dim)' }}>
              <Sparkles size={12} style={{ verticalAlign: 'middle', marginRight: 4 }} />
              Includes full source ownership, MySQL schema migrations, automated tests, and weekly live demos.
            </div>

            <button type="button" className="btn btn-primary" onClick={handleSendScope}>
              Send This Scope to Dnyansons <ArrowRight size={14} />
            </button>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              <a
                href={whatsappEstimateHref}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-sm btn-whatsapp"
                style={{ flex: '1 1 150px' }}
                onClick={() =>
                  trackAnalyticsEvent('estimator_whatsapp', { domain: estDomain, stack: estStack })
                }
              >
                <MessageCircle size={13} /> WhatsApp Estimate
              </a>
              <button
                type="button"
                className="btn btn-sm"
                style={{ flex: '1 1 115px' }}
                onClick={handleCopyScope}
              >
                {copiedScope ? <Check size={13} color="var(--green)" /> : <Copy size={13} />}
                {copiedScope ? 'Copied' : 'Copy Brief'}
              </button>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
