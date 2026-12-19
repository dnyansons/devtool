import React from 'react';
import {
  ArrowRight,
  CheckCircle2,
  Code2,
  Cpu,
  Database,
  Layers,
  MessageSquare,
  ShieldCheck,
  Sparkles,
  Scissors,
} from 'lucide-react';
import { COMPANY_SERVICES, ENGINEERING_PROCESS, FLAGSHIP_PRODUCTS } from '../data/catalog';
import ProductShowcaseCard from '../components/ProductShowcaseCard';

const SERVICE_ICONS = {
  'web-apps': Code2,
  'application-software': Layers,
  'backend-apis': Cpu,
  'database-architecture': Database,
};

const ENGAGEMENTS = [
  {
    name: 'MVP Launch Sprint',
    serviceValue: 'MVP Launch Sprint',
    budgetValue: 'MVP / 2–4 Weeks',
    timeline: '2–4 Weeks',
    accent: '#06b6d4',
    summary: 'Ideal for validating a new SaaS idea or internal business tool quickly with production quality.',
    points: ['Core React UI + REST API', 'MySQL schema & authentication', 'Production deployment setup'],
  },
  {
    name: 'Full Product Engineering',
    serviceValue: 'Full Product Engineering',
    budgetValue: 'Full Product / 1–3 Months',
    timeline: '1–3 Months',
    accent: '#6366f1',
    summary: 'Complete end-to-end delivery for customer portals, B2B software platforms, and multi-role systems.',
    points: ['Custom architecture & UI/UX', 'Automated test coverage', 'Reporting, integrations & docs'],
  },
  {
    name: 'Architecture & DB Audit',
    serviceValue: 'Architecture & DB Audit',
    budgetValue: 'MVP / 2–4 Weeks',
    timeline: '1–2 Weeks',
    accent: '#10b981',
    summary: 'Diagnose slow MySQL queries, harden security, or modernize legacy PHP/Node/Go codebases.',
    points: ['EXPLAIN & composite index tuning', 'Security & API bottleneck review', 'Actionable refactor roadmap'],
  },
];

export default function ServicesPage({ onNavigate }) {
  return (
    <div className="company-container">
      <section className="company-hero">
        <div className="hero-banner" style={{ marginBottom: 0 }}>
          <div>
            <div className="badge badge-accent" style={{ marginBottom: 12 }}>
              <Sparkles size={12} /> Software &amp; Web Engineering Services
            </div>
            <h1 className="company-h1">
              Custom Software Tailored to Your <span className="text-gradient">Workflow &amp; Scale</span>.
            </h1>
            <p className="company-lead" style={{ marginBottom: 16 }}>
              From React web apps and business software suites to high-concurrency Go/Node/PHP APIs and MySQL tuning,
              we ship reliable software with clean code ownership.
            </p>
            <div className="hero-cta-row">
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => onNavigate({ page: 'contact' })}
              >
                Request a Project Quote <ArrowRight size={15} />
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'audit' })}
              >
                <ShieldCheck size={15} color="var(--green)" /> 60s Readiness Audit
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'case-studies' })}
              >
                <Layers size={15} color="var(--accent-hover)" /> Case Studies &amp; Estimator
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'chatbot' })}
              >
                <MessageSquare size={15} color="var(--cyan)" /> Ask Chatbot About Scope
              </button>
            </div>
          </div>
        </div>
      </section>

      {/* Core Services Grid */}
      <section className="company-section" style={{ paddingTop: 12 }}>
        <div className="company-section-header">
          <div>
            <span className="priority-pill">CORE CAPABILITIES</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              What We Design, Build &amp; Maintain
            </h2>
          </div>
        </div>

        <div className="company-grid-2">
          {COMPANY_SERVICES.map((svc) => {
            const Icon = SERVICE_ICONS[svc.id] || Code2;
            return (
              <div key={svc.id} className="service-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div
                    className="icon-box"
                    style={{ background: `${svc.accent}22`, border: `1px solid ${svc.accent}44` }}
                  >
                    <Icon size={18} color={svc.accent} />
                  </div>
                  <span className="badge" style={{ background: `${svc.accent}22`, color: svc.accent }}>
                    {svc.badge}
                  </span>
                </div>

                <div>
                  <h3 style={{ margin: '0 0 4px 0', fontSize: 15, fontWeight: 800 }}>{svc.title}</h3>
                  <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                    {svc.description}
                  </p>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  {svc.deliverables.map((item) => (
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
                    flexWrap: 'wrap',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    gap: 8,
                  }}
                >
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                    {svc.stacks.map((st) => (
                      <span key={st} className="nav-badge">
                        {st}
                      </span>
                    ))}
                  </div>
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    onClick={() => onNavigate({ page: 'contact', service: svc.title })}
                  >
                    Discuss This Service <ArrowRight size={13} />
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      </section>

      {/* Our Product: DnyansonsDesk (Salon Desk) */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div className="company-section-header">
          <div>
            <span className="badge badge-accent" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
              <Scissors size={12} /> OUR PRODUCT
            </span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              DnyansonsDesk (Salon Desk) — Multi-Tenant Salon Management SaaS
            </h2>
          </div>
        </div>

        {FLAGSHIP_PRODUCTS.map((prod) => (
          <ProductShowcaseCard key={prod.id} product={prod} onNavigate={onNavigate} />
        ))}
      </section>

      {/* Engagement Models */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div className="company-section-header">
          <div>
            <span className="badge badge-cyan">ENGAGEMENT MODELS</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              Flexible Ways to Collaborate
            </h2>
          </div>
        </div>

        <div className="company-grid-3">
          {ENGAGEMENTS.map((eng) => (
            <div key={eng.name} className="service-card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                <strong style={{ fontSize: 14.5 }}>{eng.name}</strong>
                <span className="badge" style={{ background: `${eng.accent}22`, color: eng.accent }}>
                  {eng.timeline}
                </span>
              </div>
              <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                {eng.summary}
              </p>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 5, marginTop: 'auto' }}>
                {eng.points.map((pt) => (
                  <div key={pt} style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5 }}>
                    <CheckCircle2 size={13} color="var(--green)" style={{ flexShrink: 0 }} />
                    <span>{pt}</span>
                  </div>
                ))}
              </div>
              <div style={{ paddingTop: 10, borderTop: '1px solid var(--border)' }}>
                <button
                  type="button"
                  className="btn btn-sm"
                  style={{ width: '100%' }}
                  onClick={() =>
                    onNavigate({
                      page: 'contact',
                      service: eng.serviceValue,
                      budget: eng.budgetValue,
                      message: `Interested in ${eng.name} (${eng.timeline}): ${eng.summary}`,
                    })
                  }
                >
                  Start {eng.name} <ArrowRight size={13} />
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* 4-Step Delivery Process */}
      <section className="company-section" style={{ paddingTop: 10, paddingBottom: 42 }}>
        <div className="company-section-header">
          <div>
            <span className="badge badge-accent">DELIVERY PROCESS</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              From Architecture to Production Launch
            </h2>
          </div>
        </div>

        <div className="company-grid-4">
          {ENGINEERING_PROCESS.map((p) => (
            <div key={p.step} className="process-card">
              <span className="process-step-pill mono">STEP {p.step}</span>
              <strong style={{ fontSize: 15.5 }}>{p.title}</strong>
              <span style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>{p.detail}</span>
            </div>
          ))}
        </div>

        <div
          className="card-flat"
          style={{
            marginTop: 22,
            padding: 18,
            display: 'flex',
            flexWrap: 'wrap',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 14,
          }}
        >
          <div>
            <strong style={{ fontSize: 15, display: 'block', marginBottom: 4 }}>
              Already running in production? Benchmark your stack in 60 seconds.
            </strong>
            <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>
              Check security headers, MySQL indexing, API rate limits, and deployment resilience with our free self-audit.
            </span>
          </div>
          <button type="button" className="btn btn-primary" onClick={() => onNavigate({ page: 'audit' })}>
            <ShieldCheck size={14} /> Run Readiness Audit <ArrowRight size={14} />
          </button>
        </div>
      </section>
    </div>
  );
}
