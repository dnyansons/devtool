import React from 'react';
import {
  ArrowRight,
  Building2,
  CheckCircle2,
  ShieldCheck,
  Database,
  Code2,
  Wrench,
  BookOpen,
  Terminal,
  MessageSquare,
  Briefcase,
} from 'lucide-react';
import { DEVELOPER_TOOLS, AI_TOOLS } from '../data/catalog';

const VALUES = [
  {
    icon: Code2,
    accent: '#6366f1',
    title: 'Clean, Maintainable Engineering',
    desc: 'We write readable React, Go, PHP, and Node.js codebases with clear boundaries and zero unnecessary abstraction so your team can scale them confidently.',
  },
  {
    icon: ShieldCheck,
    accent: '#10b981',
    title: 'Security & Validation by Default',
    desc: 'Parameterized queries, strict server-side input checks, safe authentication flows, and hardened HTTP headers are built into every sprint—not bolted on later.',
  },
  {
    icon: Database,
    accent: '#06b6d4',
    title: 'Data-First Performance',
    desc: 'Slow software usually starts with unindexed schemas. We design composite InnoDB indexes, pagination, and lean API payloads from day one.',
  },
  {
    icon: Building2,
    accent: '#f59e0b',
    title: 'Proof Over Promises',
    desc: 'Every free developer tool, AST code analyzer, and interactive SQL sandbox on this platform is engineered and maintained by our own team.',
  },
];

const STACK_PILLARS = [
  { name: 'React JS', role: 'Fast, responsive web interfaces, SPAs, and interactive dashboards' },
  { name: 'Go (Golang)', role: 'High-concurrency APIs, microservices, background workers, and CLI tools' },
  { name: 'PHP 8.2+', role: 'Rapid SaaS, CMS, e-commerce backends, and modern typed PDO services' },
  { name: 'Node.js', role: 'Real-time backends, streaming pipelines, and unified JS/TS tooling' },
  { name: 'MySQL / InnoDB', role: 'ACID relational schemas, composite indexing, and analytical reporting' },
];

export default function AboutPage({ onNavigate, stats }) {
  return (
    <div className="company-container">
      <section className="company-hero">
        <div className="hero-banner" style={{ marginBottom: 0 }}>
          <div>
            <div className="badge badge-accent" style={{ marginBottom: 12 }}>
              <Building2 size={12} /> About Dnyansons · 15+ Years Experience
            </div>
            <h1 className="company-h1">
              An <span className="text-gradient">Engineering-First</span> Software &amp; Web Studio.
            </h1>
            <p className="company-lead" style={{ marginBottom: 16 }}>
              With over 15 years of production software delivery across E-Commerce, Multimedia, Healthcare, FinTech,
              and Enterprise SaaS, Dnyansons ships dependable web applications and custom platforms—backed by free daily
              developer tools, study guides, and interview prep.
            </p>
            <div className="hero-cta-row">
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => onNavigate({ page: 'services' })}
              >
                Explore Services <ArrowRight size={15} />
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'case-studies' })}
              >
                <Briefcase size={15} color="var(--accent-hover)" /> Case Studies &amp; Estimator
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'contact' })}
              >
                Work With Us
              </button>
              <button
                type="button"
                className="btn btn-ghost"
                onClick={() => onNavigate({ page: 'chatbot' })}
              >
                <MessageSquare size={15} color="var(--cyan)" /> Ask Assistant
              </button>
            </div>
          </div>
        </div>
      </section>

      {/* Visual Capabilities Grid */}
      <section className="company-section" style={{ paddingTop: 14 }}>
        <div className="company-section-header">
          <div>
            <span className="priority-pill">WHAT WE BUILD</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              Core Software &amp; Technology Capabilities
            </h2>
          </div>
        </div>

        <div className="about-capabilities-grid">
          {[
            {
              title: 'Software Development',
              img: '/images/about-software-dev.jpg',
              alt: 'Software Development flat vector illustration showing clean code and engineering workflow',
              desc: 'Custom SaaS platforms, REST APIs, and modular business software built with Go, Node.js, React, and PHP.',
              route: 'services',
            },
            {
              title: 'Cloud Solutions',
              img: '/images/about-cloud-solutions.jpg',
              alt: 'Cloud Solutions flat vector illustration showing connected cloud architecture and servers',
              desc: 'Resilient cloud deployments, MySQL database tuning, automated backups, and high-availability hosting.',
              route: 'services',
            },
            {
              title: 'Web & Mobile Applications',
              img: '/images/about-web-mobile.jpg',
              alt: 'Web and Mobile Applications flat vector illustration showing responsive browser and smartphone interfaces',
              desc: 'Responsive React portals, mobile-friendly web apps, and high-converting company sites.',
              route: 'services',
            },
            {
              title: 'IT Consulting',
              img: '/images/about-it-consulting.jpg',
              alt: 'IT Consulting flat vector illustration showing technology strategy discussion and growth charts',
              desc: 'Practical architecture reviews, stack selection, MVP roadmapping, and modernization audits.',
              route: 'contact',
            },
            {
              title: 'DevOps & Infrastructure',
              img: '/images/about-devops-infra.jpg',
              alt: 'DevOps and Infrastructure flat vector illustration showing CI/CD build, deploy, and monitor pipeline',
              desc: 'Automated build-deploy pipelines, containerized workflows, SSL/reverse proxies, and telemetry.',
              route: 'services',
            },
            {
              title: 'Support & Maintenance',
              img: '/images/about-support-care.jpg',
              alt: 'Support and Maintenance flat vector illustration showing dedicated technical support engineer',
              desc: 'Ongoing feature updates, bug fixes, security patching, and direct engineering support via call or WhatsApp.',
              route: 'contact',
            },
          ].map((cap) => (
            <div
              key={cap.title}
              className="about-illustration-card"
              role="button"
              tabIndex={0}
              onClick={() => onNavigate(cap.route)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  onNavigate(cap.route);
                }
              }}
            >
              <div className="about-illustration-frame">
                <img
                  src={cap.img}
                  alt={cap.alt}
                  className="about-illustration-img"
                  loading="lazy"
                />
              </div>
              <div className="about-illustration-body">
                <h3 className="about-illustration-title">{cap.title}</h3>
                <p className="about-illustration-desc">{cap.desc}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Core Values */}
      <section className="company-section" style={{ paddingTop: 12 }}>
        <div className="company-section-header">
          <div>
            <span className="priority-pill">HOW WE THINK</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              Engineering Standards Behind Every Build
            </h2>
          </div>
        </div>

        <div className="company-grid-2">
          {VALUES.map((val) => {
            const Icon = val.icon;
            return (
              <div key={val.title} className="service-card">
                <div
                  className="icon-box"
                  style={{ background: `${val.accent}22`, border: `1px solid ${val.accent}44` }}
                >
                  <Icon size={17} color={val.accent} />
                </div>
                <h3 style={{ margin: 0, fontSize: 14.5, fontWeight: 800 }}>{val.title}</h3>
                <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>{val.desc}</p>
              </div>
            );
          })}
        </div>
      </section>

      {/* Technology Stack */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div className="card-flat">
          <span className="badge badge-cyan" style={{ marginBottom: 8 }}>OUR CORE TECH STACK</span>
          <h2 style={{ margin: '0 0 12px 0', fontSize: 16, fontWeight: 800 }}>
            Proven Technologies We Build &amp; Teach Daily
          </h2>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {STACK_PILLARS.map((item) => (
              <div
                key={item.name}
                style={{
                  display: 'flex',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 10,
                  padding: '10px 12px',
                  borderRadius: 10,
                  background: 'var(--bg-subtle)',
                  border: '1px solid var(--border)',
                }}
              >
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontWeight: 700, fontSize: 13.5 }}>
                  <CheckCircle2 size={14} color="var(--green)" /> {item.name}
                </span>
                <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>{item.role}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Live Ecosystem Proof */}
      <section className="company-section" style={{ paddingTop: 8, paddingBottom: 42 }}>
        <div className="company-section-header">
          <div>
            <span className="badge badge-accent">LIVE ENGINEERING PROOF</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800 }}>
              Inspect Our Craft Across the Dnyansons Platform
            </h2>
          </div>
        </div>

        <div className="company-grid-3">
          <div className="tool-card" onClick={() => onNavigate({ page: 'tools-hub' })}>
            <Wrench size={18} color="var(--accent-hover)" />
            <strong style={{ fontSize: 14.5 }}>{DEVELOPER_TOOLS.length} Developer Tools + {AI_TOOLS.length} AI Tools</strong>
            <span style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Test JSON, Base64, JWT, SQL, URL, Cron, Regex, Diff Checker, JSON-to-Code, Hash &amp; HMAC, UUIDs, and
              AI SQL/Code utilities live.
            </span>
          </div>
          <div className="tool-card" onClick={() => onNavigate({ page: 'study' })}>
            <BookOpen size={20} color="var(--green)" />
            <strong style={{ fontSize: 16 }}>Study Material &amp; Cheatsheets</strong>
            <span style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Read 12 engineering guides covering Go internals &amp; database/sql, MySQL InnoDB &amp; tuning, React Hooks,
              PHP 8, Node.js, and security.
            </span>
          </div>
          <div className="tool-card" onClick={() => onNavigate({ page: 'interview', category: 'go' })}>
            <Terminal size={20} color="var(--cyan)" />
            <strong style={{ fontSize: 16 }}>
              {stats ? `${stats.total_questions} Interview Challenges` : 'Interview & Code Sandbox'}
            </strong>
            <span style={{ fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Practice coding challenges and live MySQL sandbox queries running on our Go backend.
            </span>
          </div>
        </div>
      </section>
    </div>
  );
}
