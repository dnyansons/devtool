import React, { useEffect, useRef } from 'react';
import {
  ArrowRight,
  CheckCircle2,
  Wrench,
  BookOpen,
  Terminal,
  Sparkles,
  Scale,
  MessageSquare,
  MessageCircle,
  Mail,
  Building2,
  Braces,
  KeyRound,
  Database,
  Regex,
  Briefcase,
  Code2,
  GraduationCap,
  Award,
  ShoppingCart,
  Film,
  HeartPulse,
  Landmark,
  Truck,
  Quote,
  Layers,
} from 'lucide-react';
import {
  COMPANY_SERVICES,
  COMPANY_CONTACT,
  ENGINEERING_PROCESS,
  DEVELOPER_TOOLS,
  INDUSTRY_EXPERIENCE_STATS,
  INDUSTRY_DOMAINS,
  CLIENT_TESTIMONIALS,
  FLAGSHIP_PRODUCTS,
} from '../data/catalog';
import ProductCarousel from '../components/ProductCarousel';

const QUICK_TOOL_ICONS = {
  json: Braces,
  jwt: KeyRound,
  sql: Database,
  regex: Regex,
};

const DOMAIN_META = {
  ecommerce: { icon: ShoppingCart, accent: '#6366f1' },
  multimedia: { icon: Film, accent: '#06b6d4' },
  healthcare: { icon: HeartPulse, accent: '#10b981' },
  fintech: { icon: Landmark, accent: '#f59e0b' },
  logistics: { icon: Truck, accent: '#8b5cf6' },
  edtech: { icon: GraduationCap, accent: '#ec4899' },
};

const SERVICE_IMAGES = {
  'web-apps': {
    src: '/images/about-web-mobile.jpg',
    alt: 'Custom Web Applications flat vector illustration showing browser and mobile layouts',
  },
  'application-software': {
    src: '/images/about-software-dev.jpg',
    alt: 'Application and Business Software flat vector illustration showing code architecture',
  },
  'backend-apis': {
    src: '/images/about-devops-infra.jpg',
    alt: 'Backend Systems and API Engineering flat vector illustration showing build and deploy pipeline',
  },
  'database-architecture': {
    src: '/images/home-database-perf.jpg',
    alt: 'MySQL and Performance Optimization flat vector illustration showing database and speed metrics',
  },
};

function useRevealOnScroll(containerRef) {
  useEffect(() => {
    const root = containerRef.current;
    if (!root) return undefined;

    const nodes = Array.from(root.querySelectorAll('[data-reveal]'));
    if (!nodes.length) return undefined;

    const reduceMotion =
      typeof window !== 'undefined' &&
      window.matchMedia &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    if (reduceMotion || typeof IntersectionObserver === 'undefined') {
      nodes.forEach((el) => el.classList.add('is-visible'));
      return undefined;
    }

    const viewportLimit = window.innerHeight * 0.94;
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting || entry.boundingClientRect.top < window.innerHeight) {
            entry.target.classList.remove('reveal-pending');
            entry.target.classList.add('is-visible');
            observer.unobserve(entry.target);
          }
        });
      },
      { threshold: 0.06, rootMargin: '0px 0px -20px 0px' }
    );

    nodes.forEach((el) => {
      const rect = el.getBoundingClientRect();
      if (rect.top < viewportLimit) {
        el.classList.add('is-visible');
      } else {
        el.classList.add('reveal-pending');
        observer.observe(el);
      }
    });

    return () => observer.disconnect();
  }, [containerRef]);
}

export default function HomePage({ onNavigate, stats, onOpenChat }) {
  const pageRef = useRef(null);
  const heroStageRef = useRef(null);
  const featuredTools = DEVELOPER_TOOLS.filter((t) => ['json', 'jwt', 'sql', 'regex'].includes(t.id));
  const questionTotal = stats?.total_questions || 205;

  useRevealOnScroll(pageRef);

  const handleHeroMove = (e) => {
    const el = heroStageRef.current;
    if (!el) return;
    if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const rect = el.getBoundingClientRect();
    const nx = (e.clientX - rect.left) / rect.width - 0.5;
    const ny = (e.clientY - rect.top) / rect.height - 0.5;
    el.classList.add('is-tilting');
    el.style.setProperty('--rx', `${(-ny * 8).toFixed(2)}deg`);
    el.style.setProperty('--ry', `${(nx * 9).toFixed(2)}deg`);
    el.style.setProperty('--glare-x', `${((nx + 0.5) * 100).toFixed(1)}%`);
    el.style.setProperty('--glare-y', `${((ny + 0.5) * 100).toFixed(1)}%`);
  };

  const handleHeroLeave = () => {
    const el = heroStageRef.current;
    if (!el) return;
    el.classList.remove('is-tilting');
    el.style.setProperty('--rx', '0deg');
    el.style.setProperty('--ry', '0deg');
  };

  return (
    <div ref={pageRef} className="company-container home-page">
      {/* Hero Section */}
      <section className="company-hero">
        <div className="company-hero-card">
          <div>
            <div className="badge badge-accent home-hero-stagger" style={{ marginBottom: 10, '--hero-delay': '0ms' }}>
              <Sparkles size={12} /> Software &amp; Web Development Company
            </div>
            <h1 className="company-h1 home-hero-stagger" style={{ '--hero-delay': '60ms' }}>
              We Build Reliable <span className="text-gradient">Websites, Web Apps &amp; Business Software</span>.
            </h1>
            <p className="company-lead home-hero-stagger" style={{ marginBottom: 12, '--hero-delay': '120ms' }}>
              Looking to launch a custom website, SaaS platform, or business management application? Dnyansons builds
              fast, secure software in <strong>React, Go, PHP, Node.js &amp; MySQL</strong>—and backs it with free
              developer tools and study guides anyone can try live.
            </p>

            <div className="hero-checks home-hero-stagger" style={{ '--hero-delay': '180ms' }}>
              <span className="hero-check-item">
                <CheckCircle2 size={14} color="var(--green)" /> 15+ Years Industry Experience
              </span>
              <span className="hero-check-item">
                <CheckCircle2 size={14} color="var(--green)" /> 2–4 Week MVP Delivery
              </span>
              <span className="hero-check-item">
                <CheckCircle2 size={14} color="var(--green)" /> 100% Code Ownership
              </span>
              <span className="hero-check-item">
                <CheckCircle2 size={14} color="var(--green)" /> Direct WhatsApp Support
              </span>
            </div>

            <div className="hero-cta-row home-hero-stagger" style={{ '--hero-delay': '240ms' }}>
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => onNavigate({ page: 'contact' })}
              >
                Start Your Project <ArrowRight size={14} />
              </button>
              <a
                href={COMPANY_CONTACT.whatsappUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn-whatsapp"
              >
                <MessageCircle size={14} /> WhatsApp Chat
              </a>
              <button
                type="button"
                className="btn"
                onClick={() => onNavigate({ page: 'services' })}
              >
                Explore Services
              </button>
              <button
                type="button"
                className="btn btn-ghost"
                onClick={() => (onOpenChat ? onOpenChat() : onNavigate({ page: 'chatbot' }))}
              >
                <MessageSquare size={14} color="var(--cyan)" /> Ask Bot
              </button>
            </div>
          </div>

          <div className="hero-visual-wrap">
            <div
              ref={heroStageRef}
              className="home-hero-stage"
              onMouseMove={handleHeroMove}
              onMouseLeave={handleHeroLeave}
            >
              <div className="home-hero-orbit-glow" aria-hidden="true" />

              <div className="hero-float-chip hero-float-chip-top" aria-hidden="true">
                <span className="hero-live-dot" />
                <span>React · Go · PHP · MySQL</span>
              </div>

              <div className="home-hero-float">
                <div className="home-hero-tilt">
                  <div className="home-hero-img-frame">
                    <img
                      src="/images/home-hero-studio.jpg"
                      alt="Custom web applications, mobile screens, and software architecture illustration"
                      className="about-illustration-img home-hero-img"
                      width={960}
                      height={717}
                      decoding="async"
                      fetchPriority="high"
                    />
                    <div className="home-hero-glare" aria-hidden="true" />
                  </div>
                </div>
              </div>

              <div className="hero-float-chip hero-float-chip-bottom" aria-hidden="true">
                <Sparkles size={12} color="var(--cyan)" />
                <span>Custom Code &amp; Fast Launch</span>
              </div>
            </div>
          </div>
        </div>

        {/* 3 Clear Paths: Easy to Understand Who Each Section Serves */}
        <div className="audience-strip">
          <div
            data-reveal
            className="audience-card home-reveal"
            style={{ '--reveal-delay': '60ms' }}
            onClick={() => onNavigate({ page: 'services' })}
          >
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
              <span className="badge badge-accent" style={{ width: 'fit-content' }}>
                <Briefcase size={11} /> For Businesses
              </span>
              <strong style={{ fontSize: 13.5 }}>Custom Websites &amp; Software</strong>
              <span style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                Need a web portal, SaaS app, API, or database optimization? View services &amp; timelines.
              </span>
            </div>
            <ArrowRight size={15} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 4 }} />
          </div>

          <div
            data-reveal
            className="audience-card home-reveal"
            style={{ '--reveal-delay': '130ms' }}
            onClick={() => onNavigate({ page: 'tools-hub' })}
          >
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
              <span className="badge badge-cyan" style={{ width: 'fit-content' }}>
                <Code2 size={11} /> For Developers
              </span>
              <strong style={{ fontSize: 13.5 }}>Free Daily Developer Tools</strong>
              <span style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                Format JSON/SQL, decode JWTs, test Regex, generate Cron schedules, and explain code.
              </span>
            </div>
            <ArrowRight size={15} color="var(--cyan)" style={{ flexShrink: 0, marginTop: 4 }} />
          </div>

          <div
            data-reveal
            className="audience-card home-reveal"
            style={{ '--reveal-delay': '200ms' }}
            onClick={() => onNavigate({ page: 'study' })}
          >
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
              <span className="badge badge-easy" style={{ width: 'fit-content' }}>
                <GraduationCap size={11} /> For Learners
              </span>
              <strong style={{ fontSize: 13.5 }}>Study Material &amp; Interview Prep</strong>
              <span style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                Read stack cheatsheets, compare technologies, and practice {questionTotal}+ coding questions.
              </span>
            </div>
            <ArrowRight size={15} color="var(--green)" style={{ flexShrink: 0, marginTop: 4 }} />
          </div>
        </div>
      </section>

      {/* Services Section with Flat-Vector Illustrations */}
      <section className="company-section">
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span className="priority-pill">WHAT WE BUILD FOR YOU</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              Web &amp; Application Software Services
            </h2>
            <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 13, maxWidth: 640 }}>
              Clear scope, clean code, and reliable databases—pick a service below or ask our team what fits best.
            </p>
          </div>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'services' })}>
            View All Services <ArrowRight size={13} />
          </button>
        </div>

        <div className="company-grid-2">
          {COMPANY_SERVICES.map((svc, idx) => (
            <div
              key={svc.id}
              data-reveal
              className="service-card home-reveal"
              style={{ '--reveal-delay': `${idx * 75}ms` }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <span className="badge" style={{ background: `${svc.accent}22`, color: svc.accent, width: 'fit-content' }}>
                    {svc.badge}
                  </span>
                  <h3 style={{ margin: 0, fontSize: 15, fontWeight: 800 }}>{svc.title}</h3>
                </div>
                {SERVICE_IMAGES[svc.id] && (
                  <div className="home-service-thumb">
                    <img
                      src={SERVICE_IMAGES[svc.id].src}
                      alt={SERVICE_IMAGES[svc.id].alt}
                      className="about-illustration-img"
                      loading="lazy"
                    />
                  </div>
                )}
              </div>

              <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                {svc.description}
              </p>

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
                  className="btn btn-sm"
                  onClick={() => onNavigate({ page: 'contact', service: svc.title })}
                >
                  Inquire <ArrowRight size={13} />
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* 15+ Years Industry & Domain Experience */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span className="badge badge-accent" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
              <Award size={12} /> 15+ YEARS DOMAIN EXPERIENCE
            </span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              Proven Engineering Across E-Commerce, Multimedia, Healthcare &amp; Enterprise
            </h2>
            <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 13, maxWidth: 680 }}>
              Over 15 years architecting and shipping reliable software across high-traffic e-commerce storefronts,
              multimedia streaming platforms, privacy-first healthcare systems, FinTech ledgers, logistics, and EdTech.
            </p>
          </div>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'case-studies' })}>
              Case Studies &amp; Estimator
            </button>
            <button type="button" className="btn btn-primary btn-sm" onClick={() => onNavigate({ page: 'contact' })}>
              Discuss Your Domain <ArrowRight size={14} />
            </button>
          </div>
        </div>

        <div data-reveal className="stat-strip home-reveal" style={{ marginBottom: 18, '--reveal-delay': '60ms' }}>
          {INDUSTRY_EXPERIENCE_STATS.map((stat) => (
            <div key={stat.label} className="stat-strip-item">
              <div className="stat-strip-value">{stat.value}</div>
              <div className="stat-strip-label">{stat.label}</div>
            </div>
          ))}
        </div>

        <div className="company-grid-3">
          {INDUSTRY_DOMAINS.map((domain, idx) => {
            const meta = DOMAIN_META[domain.id] || { icon: Building2, accent: '#6366f1' };
            const DomainIcon = meta.icon;
            return (
              <div
                key={domain.id}
                data-reveal
                className="service-card home-reveal"
                style={{ '--reveal-delay': `${idx * 65}ms` }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 }}>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <span
                      className="badge"
                      style={{ background: `${meta.accent}22`, color: meta.accent, width: 'fit-content' }}
                    >
                      {domain.badge}
                    </span>
                    <h3 style={{ margin: 0, fontSize: 15, fontWeight: 800 }}>{domain.title}</h3>
                  </div>
                  <div
                    className="domain-icon-pill"
                    style={{
                      background: `${meta.accent}18`,
                      borderColor: `${meta.accent}33`,
                      color: meta.accent,
                    }}
                    aria-hidden="true"
                  >
                    <DomainIcon size={18} />
                  </div>
                </div>

                <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                  {domain.summary}
                </p>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  {domain.highlights.map((item) => (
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
                    {domain.tags.map((tag) => (
                      <span key={tag} className="nav-badge">
                        {tag}
                      </span>
                    ))}
                  </div>
                  <div style={{ display: 'flex', gap: 6 }}>
                    <button
                      type="button"
                      className="btn btn-sm btn-ghost"
                      onClick={() => onNavigate({ page: 'case-studies', domain: domain.id })}
                    >
                      Case Study
                    </button>
                    <button
                      type="button"
                      className="btn btn-sm"
                      onClick={() => onNavigate({ page: 'contact', service: domain.title })}
                    >
                      Inquire <ArrowRight size={13} />
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </section>

      {/* Client Testimonials */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span className="badge badge-cyan">CLIENT OUTCOMES</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              Trusted by Teams Shipping Critical Software
            </h2>
          </div>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'case-studies' })}>
            Explore All Case Studies <ArrowRight size={14} />
          </button>
        </div>

        <div className="company-grid-3">
          {CLIENT_TESTIMONIALS.map((t, idx) => (
            <div
              key={t.domain}
              data-reveal
              className="service-card home-reveal"
              style={{ gap: 10, '--reveal-delay': `${idx * 70}ms` }}
            >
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

      {/* Simple 4-Step Delivery Process */}
      <section className="company-section" style={{ paddingTop: 10 }}>
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span className="badge badge-cyan">HOW IT WORKS</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              4 Simple Steps From Idea to Launch
            </h2>
            <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 13, maxWidth: 660 }}>
              No hidden complexity—you see working progress every week and own the entire codebase.
            </p>
          </div>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'about' })}>
            <Building2 size={14} /> About Us
          </button>
        </div>

        <div className="company-grid-4">
          {ENGINEERING_PROCESS.map((p, idx) => (
            <div
              key={p.step}
              data-reveal
              className="process-card home-reveal"
              style={{ '--reveal-delay': `${idx * 75}ms` }}
            >
              <span className="process-step-pill mono">STEP {p.step}</span>
              <strong style={{ fontSize: 14 }}>{p.title}</strong>
              <span style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{p.detail}</span>
            </div>
          ))}
        </div>
      </section>

      {/* Free Developer Ecosystem Section with Flat-Vector Illustrations */}
      <section className="company-section" style={{ paddingTop: 8 }}>
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span className="badge badge-accent">FREE DEVELOPER STUDIO</span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              Explore Our Tools, Study Material &amp; Interview Hub
            </h2>
            <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 13, maxWidth: 680 }}>
              Built in-house on Go, MySQL, and React—try our utilities or practice programming interviews for free.
            </p>
          </div>
        </div>

        <div className="company-grid-3" style={{ marginBottom: 14 }}>
          <div
            data-reveal
            className="service-card home-reveal"
            style={{ cursor: 'pointer', '--reveal-delay': '0ms' }}
            onClick={() => onNavigate({ page: 'tools-hub' })}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}>
              <span className="priority-pill">{DEVELOPER_TOOLS.length} TOOLS + AI</span>
              <Wrench size={16} color="var(--accent-hover)" />
            </div>
            <div className="home-studio-img-frame">
              <img
                src="/images/home-dev-tools.jpg"
                alt="Free Developer Tools and AI Code Utilities flat vector illustration"
                className="about-illustration-img"
                loading="lazy"
              />
            </div>
            <h3 style={{ margin: 0, fontSize: 14.5, fontWeight: 800 }}>Free Developer Tools</h3>
            <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              JSON formatter, Base64 codec, JWT verifier, SQL formatter, URL builder, Cron scheduler, Regex tester, Diff
              checker, Hash/UUID &amp; JSON-to-Code, plus AI tools.
            </p>
            <div style={{ marginTop: 'auto', fontSize: 12.5, fontWeight: 700, color: 'var(--accent-hover)', display: 'flex', alignItems: 'center', gap: 6 }}>
              Open Tools Workspace <ArrowRight size={13} className="studio-link-arrow" />
            </div>
          </div>

          <div
            data-reveal
            className="service-card home-reveal"
            style={{ cursor: 'pointer', '--reveal-delay': '80ms' }}
            onClick={() => onNavigate({ page: 'study' })}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}>
              <span className="badge badge-easy">STUDY GUIDES</span>
              <BookOpen size={16} color="var(--green)" />
            </div>
            <div className="home-studio-img-frame">
              <img
                src="/images/home-study-guides.jpg"
                alt="Technical Study Material and Cheatsheets flat vector illustration"
                className="about-illustration-img"
                loading="lazy"
              />
            </div>
            <h3 style={{ margin: 0, fontSize: 14.5, fontWeight: 800 }}>Study Material &amp; Cheatsheets</h3>
            <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Structured lessons, code patterns, and production cheatsheets for Go, React JS, MySQL, PHP 8, Node.js,
              and Web Security.
            </p>
            <div style={{ marginTop: 'auto', fontSize: 12.5, fontWeight: 700, color: 'var(--green)', display: 'flex', alignItems: 'center', gap: 6 }}>
              Browse Study Guides <ArrowRight size={13} className="studio-link-arrow" />
            </div>
          </div>

          <div
            data-reveal
            className="service-card home-reveal"
            style={{ cursor: 'pointer', '--reveal-delay': '160ms' }}
            onClick={() => onNavigate({ page: 'interview', category: 'go' })}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 10 }}>
              <span className="badge badge-cyan">{questionTotal}+ QUESTIONS</span>
              <Terminal size={16} color="var(--cyan)" />
            </div>
            <div className="home-studio-img-frame">
              <img
                src="/images/home-interview-prep.jpg"
                alt="Interview Prep platform flat vector illustration"
                className="about-illustration-img"
                loading="lazy"
              />
            </div>
            <h3 style={{ margin: 0, fontSize: 14.5, fontWeight: 800 }}>Interview Prep Platform</h3>
            <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Go, PHP, SQL, React, and Node.js interview questions, live code execution challenges, output prediction,
              and MySQL practical exercises.
            </p>
            <div style={{ marginTop: 'auto', fontSize: 12.5, fontWeight: 700, color: 'var(--cyan)', display: 'flex', alignItems: 'center', gap: 6 }}>
              Start Interview Practice <ArrowRight size={13} className="studio-link-arrow" />
            </div>
          </div>
        </div>

        <div
          data-reveal
          className="card-flat home-reveal"
          style={{ padding: '12px 16px', display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}
        >
          <span style={{ fontSize: 12.5, fontWeight: 700, color: 'var(--text-muted)' }}>Quick Launch Utilities:</span>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            {featuredTools.map((tool) => {
              const Icon = QUICK_TOOL_ICONS[tool.id] || Wrench;
              return (
                <button
                  key={tool.id}
                  type="button"
                  className="btn btn-sm"
                  onClick={() => onNavigate({ page: 'tool', id: tool.id })}
                >
                  <Icon size={13} color={tool.accent} /> {tool.shortName}
                </button>
              );
            })}
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => onNavigate({ page: 'comparisons' })}
            >
              <Scale size={13} color="#f59e0b" /> Tech Comparisons
            </button>
          </div>
        </div>
      </section>

      {/* Our Products: KReport & DnyansonsDesk (Salon Desk) */}
      <section id="our-product" className="company-section" style={{ paddingTop: 10, paddingBottom: 12 }}>
        <div data-reveal className="company-section-header home-reveal">
          <div>
            <span
              className="priority-pill"
              style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: 5,
                background: 'rgba(37, 99, 235, 0.14)',
                color: '#2563eb',
                border: '1px solid rgba(37, 99, 235, 0.28)',
              }}
            >
              <Layers size={12} /> OUR PRODUCTS
            </span>
            <h2 style={{ margin: '6px 0 4px 0', fontSize: 16, fontWeight: 800, letterSpacing: '-0.015em' }}>
              Our Products: KReport &amp; DnyansonsDesk
            </h2>
            <p style={{ margin: 0, color: 'var(--text-muted)', fontSize: 13, maxWidth: 680 }}>
              In-house business software built by Dnyansons with Go, React &amp; SQLite — featuring KReport (Client Desk, Billing &amp; A4 PDF Receipts) and DnyansonsDesk (Salon Desk).
            </p>
          </div>
          <button type="button" className="btn btn-sm" onClick={() => onNavigate({ page: 'services' })}>
            Product &amp; Services <ArrowRight size={13} />
          </button>
        </div>

        <ProductCarousel
          products={FLAGSHIP_PRODUCTS}
          defaultProductId="kreport"
          onNavigate={onNavigate}
          showReveal
        />
      </section>

      {/* Bottom Consultation CTA Banner with Flat-Vector Illustration */}
      <section className="company-section" style={{ paddingTop: 10, paddingBottom: 42 }}>
        <div data-reveal className="hero-banner home-reveal" style={{ marginBottom: 0 }}>
          <div className="cta-banner-grid">
            <div>
              <span className="badge badge-easy" style={{ marginBottom: 8 }}>
                DIRECT CONTACT: {COMPANY_CONTACT.name} · {COMPANY_CONTACT.phoneDisplay} · {COMPANY_CONTACT.email}
              </span>
              <h2 style={{ margin: '0 0 6px 0', fontSize: 16, fontWeight: 800 }}>
                Ready to Build Your Next Web App or Software Platform?
              </h2>
              <p className="hero-desc" style={{ marginBottom: 14 }}>
                Send your project requirements on our Contact page, email {COMPANY_CONTACT.email}, chat directly with{' '}
                {COMPANY_CONTACT.name} on WhatsApp, or ask our interactive Assistant Bot.
              </p>
              <div className="hero-cta-row">
                <button type="button" className="btn btn-primary" onClick={() => onNavigate({ page: 'contact' })}>
                  Go to Contact Page <ArrowRight size={14} />
                </button>
                <button type="button" className="btn" onClick={() => onNavigate({ page: 'audit' })}>
                  <CheckCircle2 size={14} color="var(--green)" /> 60s Readiness Audit
                </button>
                <a
                  href={COMPANY_CONTACT.whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp"
                >
                  <MessageCircle size={14} /> WhatsApp Chat
                </a>
                <a
                  href={COMPANY_CONTACT.emailHref}
                  className="btn"
                  style={{ textDecoration: 'none' }}
                >
                  <Mail size={14} color="var(--accent-hover)" /> {COMPANY_CONTACT.email}
                </a>
                <button type="button" className="btn" onClick={() => onNavigate({ page: 'chatbot' })}>
                  <MessageSquare size={14} color="var(--cyan)" /> Open Assistant
                </button>
              </div>
            </div>
            <div className="home-cta-img-frame">
              <img
                src="/images/about-it-consulting.jpg"
                alt="Project consultation and IT strategy flat vector illustration"
                className="about-illustration-img"
                loading="lazy"
              />
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
