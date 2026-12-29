import React, { useEffect, useState } from 'react';
import {
  CheckCircle2,
  Send,
  ShieldCheck,
  MessageSquare,
  MessageCircle,
  Phone,
  Mail,
  User,
  HelpCircle,
  ArrowRight,
} from 'lucide-react';
import { api } from '../api/client';
import { COMPANY_SERVICES, INDUSTRY_DOMAINS, COMPANY_CONTACT } from '../data/catalog';
import { InlineSpinner } from '../components/Loader';
import { trackAnalyticsEvent } from '../utils/analytics';

const CONTACT_FAQS = [
  {
    q: 'Do we receive full source code ownership?',
    a: 'Yes. All custom codebases, MySQL migrations, and deployment scripts created for your project belong 100% to your team.',
  },
  {
    q: 'Can you help us choose between Go, PHP, and Node.js?',
    a: 'Yes—we recommend the simplest stack that fits your team, latency requirements, and budget, and even publish side-by-side comparisons on this site.',
  },
  {
    q: 'How soon do you start after scoping?',
    a: 'Once requirements and architecture milestones are agreed, sprint delivery typically kicks off within the same week.',
  },
];

const QUICK_TEMPLATES = [
  {
    label: 'MVP Web App',
    service: 'MVP Launch Sprint',
    tech_stack: 'React + Go',
    budget: 'MVP / 2–4 Weeks',
    message:
      'We want to launch an MVP web application with user authentication, core dashboard workflows, and MySQL storage. Looking for sprint milestones and timeline.',
  },
  {
    label: 'Security & DB Audit',
    service: 'Security Hardening & Code Audit',
    tech_stack: 'Flexible / Recommend Best Fit',
    budget: 'MVP / 2–4 Weeks',
    message:
      'We would like a security hardening review (auth, headers, SQL safety, rate limits) and MySQL slow-query / index audit for our existing app.',
  },
  {
    label: 'KReport Demo',
    service: 'KReport — Client Desk, Billing & Reports',
    tech_stack: 'React + Go',
    budget: 'MVP / 2–4 Weeks',
    message:
      'Hello Dnyansons Team, I would like a live demo and setup details for KReport (Client Desk, Billing & PDF Receipts).',
  },
  {
    label: 'DnyansonsDesk Salon Demo',
    service: 'DnyansonsDesk — Salon Management SaaS',
    tech_stack: 'React + Go',
    budget: 'MVP / 2–4 Weeks',
    message:
      'Hello Dnyansons Team, I would like a live demo and 7-day free trial onboarding for DnyansonsDesk (Salon Desk).',
  },
  {
    label: 'Custom B2B Portal',
    service: 'Full Product Engineering',
    tech_stack: 'React + Go',
    budget: 'Full Product / 1–3 Months',
    message:
      'We need a custom multi-role B2B software portal with role-based permissions, billing/invoicing, reporting exports, and clean API integrations.',
  },
  {
    label: 'Legacy Upgrade',
    service: 'Application & Business Software',
    tech_stack: 'PHP 8 + MySQL',
    budget: 'Full Product / 1–3 Months',
    message:
      'We have an older web application that needs UI modernization, backend performance optimization, and zero-downtime MySQL schema cleanup.',
  },
];

export default function ContactPage({
  preselectedService,
  prefillTechStack,
  prefillBudget,
  prefillMessage,
  onNavigate,
}) {
  const [form, setForm] = useState({
    name: '',
    email: '',
    company: '',
    service: preselectedService || 'Custom Web Applications',
    tech_stack: prefillTechStack || 'React + Go',
    budget: prefillBudget || 'Flexible / Let’s Discuss',
    message: prefillMessage || '',
    website: '',
  });
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState('');
  const [submitted, setSubmitted] = useState(null);

  useEffect(() => {
    setForm((prev) => ({
      ...prev,
      service: preselectedService || prev.service,
      tech_stack: prefillTechStack || prev.tech_stack,
      budget: prefillBudget || prev.budget,
      message: prefillMessage || prev.message,
    }));
  }, [preselectedService, prefillTechStack, prefillBudget, prefillMessage]);

  const applyTemplate = (tpl) => {
    setForm((prev) => ({
      ...prev,
      service: tpl.service,
      tech_stack: tpl.tech_stack,
      budget: tpl.budget,
      message: tpl.message,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setSubmitError('');
    setSubmitted(null);

    if (form.name.trim().length < 2) {
      setSubmitError('Please enter your name (at least 2 characters).');
      return;
    }
    if (!form.email.includes('@') || !form.email.includes('.')) {
      setSubmitError('Please enter a valid email address.');
      return;
    }
    if (form.message.trim().length < 10) {
      setSubmitError('Please describe your project requirements (at least 10 characters).');
      return;
    }

    setSubmitting(true);
    try {
      const res = await api.submitContact(form);
      trackAnalyticsEvent('contact_submit', { service: form.service, tech_stack: form.tech_stack });
      setSubmitted(res);
      setForm((prev) => ({
        ...prev,
        name: '',
        email: '',
        company: '',
        message: '',
      }));
    } catch (err) {
      setSubmitError(err.message || 'Could not submit inquiry right now. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="company-container">
      <section className="company-hero">
        <div className="hero-banner" style={{ marginBottom: 0 }}>
          <div>
            <div className="badge badge-accent" style={{ marginBottom: 10 }}>
              CONTACT DNYANSONS
            </div>
            <h1 className="company-h1">
              Start a <span className="text-gradient">Web or Software Project</span> With Us
            </h1>
            <p className="company-lead" style={{ marginBottom: 0 }}>
              Share what you are building—whether it is a new web application, custom business software, API backend, or
              MySQL optimization—or reach <strong>{COMPANY_CONTACT.name}</strong> directly on Call, WhatsApp, or at{' '}
              <a
                href={COMPANY_CONTACT.emailHref}
                className="mono"
                style={{ color: 'var(--accent-hover)', fontWeight: 600, textDecoration: 'none' }}
              >
                {COMPANY_CONTACT.email}
              </a>
              .
            </p>
          </div>
          <div className="hero-cta-row">
            <a
              href={COMPANY_CONTACT.whatsappUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn-whatsapp"
            >
              <MessageCircle size={16} /> WhatsApp Chat
            </a>
            <button
              type="button"
              className="btn"
              onClick={() => onNavigate({ page: 'audit' })}
            >
              <ShieldCheck size={15} color="var(--green)" /> Readiness Audit
            </button>
            <button
              type="button"
              className="btn"
              onClick={() => onNavigate({ page: 'chatbot' })}
            >
              <MessageSquare size={15} color="var(--cyan)" /> Assistant Bot
            </button>
          </div>
        </div>
      </section>

      <section className="company-section" style={{ paddingTop: 10, paddingBottom: 42 }}>
        <div className="split-2" style={{ gap: 18, alignItems: 'start' }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            {/* Direct Contact & WhatsApp Card */}
            <div className="card-flat" style={{ borderColor: 'rgba(37, 211, 102, 0.32)' }}>
              <span className="badge badge-easy" style={{ marginBottom: 8 }}>
                DIRECT CONTACT
              </span>
              <h2 style={{ margin: '0 0 12px 0', fontSize: 16, fontWeight: 800 }}>
                Speak Directly With Our Lead Contact
              </h2>

              <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginBottom: 14 }}>
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    padding: '9px 11px',
                    borderRadius: 10,
                    background: 'var(--bg-subtle)',
                    border: '1px solid var(--border)',
                  }}
                >
                  <div className="icon-box" style={{ background: 'var(--accent-soft)', border: '1px solid rgba(99,102,241,0.35)' }}>
                    <User size={16} color="var(--accent-hover)" />
                  </div>
                  <div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-dim)', fontWeight: 700 }}>CONTACT PERSON</div>
                    <div style={{ fontSize: 14, fontWeight: 700 }}>{COMPANY_CONTACT.name}</div>
                  </div>
                </div>

                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    padding: '9px 11px',
                    borderRadius: 10,
                    background: 'var(--bg-subtle)',
                    border: '1px solid var(--border)',
                  }}
                >
                  <div className="icon-box" style={{ background: 'var(--cyan-soft)', border: '1px solid rgba(6,182,212,0.35)' }}>
                    <Phone size={16} color="var(--cyan)" />
                  </div>
                  <div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-dim)', fontWeight: 700 }}>MOBILE / CALL</div>
                    <div className="mono" style={{ fontSize: 14, fontWeight: 700, color: 'var(--cyan)' }}>
                      <a href={COMPANY_CONTACT.phoneHref} style={{ color: 'inherit', textDecoration: 'none' }}>
                        +91 8459504084
                      </a>
                      {' / '}
                      <a href={COMPANY_CONTACT.secondaryPhoneHref} style={{ color: 'inherit', textDecoration: 'none' }}>
                        {COMPANY_CONTACT.secondaryPhoneDisplay}
                      </a>
                    </div>
                  </div>
                </div>

                <a
                  href={COMPANY_CONTACT.emailHref}
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 10,
                    padding: '9px 11px',
                    borderRadius: 10,
                    background: 'var(--bg-subtle)',
                    border: '1px solid var(--border)',
                    textDecoration: 'none',
                    color: 'inherit',
                  }}
                >
                  <div className="icon-box" style={{ background: 'var(--accent-soft)', border: '1px solid rgba(99,102,241,0.35)' }}>
                    <Mail size={16} color="var(--accent-hover)" />
                  </div>
                  <div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-dim)', fontWeight: 700 }}>EMAIL SUPPORT</div>
                    <div className="mono" style={{ fontSize: 14, fontWeight: 700, color: 'var(--accent-hover)' }}>
                      {COMPANY_CONTACT.email}
                    </div>
                  </div>
                </a>
              </div>

              <div className="hero-cta-row">
                <a
                  href={COMPANY_CONTACT.whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-whatsapp"
                >
                  <MessageCircle size={15} /> Chat on WhatsApp
                </a>
                <a
                  href={COMPANY_CONTACT.phoneHref}
                  className="btn"
                  style={{ textDecoration: 'none' }}
                >
                  <Phone size={14} color="var(--cyan)" /> Call Now
                </a>
                <a
                  href={COMPANY_CONTACT.emailHref}
                  className="btn"
                  style={{ textDecoration: 'none' }}
                >
                  <Mail size={14} color="var(--accent-hover)" /> Email Us
                </a>
              </div>
            </div>

            <div className="card-flat">
              <strong style={{ fontSize: 14.5, display: 'block', marginBottom: 8 }}>
                What Happens After You Submit
              </strong>
              <div className="alert alert-info" style={{ marginBottom: 12 }}>
                <ShieldCheck size={17} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 2 }} />
                <div>
                  <strong>Persisted Directly in MySQL</strong>
                  <div style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
                    Your inquiry is validated by our Go API (`POST /api/contact`) and stored safely with a reference ID
                    so our engineers can review scope, stack fit, and milestones.
                  </div>
                </div>
              </div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={() => onNavigate({ page: 'services' })}
                >
                  Review Services <ArrowRight size={13} />
                </button>
                <button
                  type="button"
                  className="btn btn-sm"
                  onClick={() => onNavigate({ page: 'comparisons' })}
                >
                  Compare Tech Stacks <ArrowRight size={13} />
                </button>
              </div>
            </div>

            <div className="card-flat">
              <strong style={{ fontSize: 14.5, display: 'flex', alignItems: 'center', gap: 8, marginBottom: 12 }}>
                <HelpCircle size={16} color="var(--cyan)" /> Common Project Questions
              </strong>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {CONTACT_FAQS.map((item) => (
                  <div key={item.q} style={{ paddingBottom: 10, borderBottom: '1px solid var(--border)' }}>
                    <div style={{ fontWeight: 700, fontSize: 13, marginBottom: 3 }}>{item.q}</div>
                    <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{item.a}</div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          <form
            className="card"
            style={{ display: 'flex', flexDirection: 'column', gap: 12, position: 'relative' }}
            onSubmit={handleSubmit}
          >
            <div
              aria-hidden="true"
              style={{
                position: 'absolute',
                left: '-9999px',
                width: 1,
                height: 1,
                overflow: 'hidden',
                opacity: 0,
                pointerEvents: 'none',
              }}
            >
              <label htmlFor="contact-website">Leave this field empty</label>
              <input
                id="contact-website"
                name="website"
                type="text"
                tabIndex={-1}
                autoComplete="off"
                value={form.website}
                onChange={(e) => setForm((p) => ({ ...p, website: e.target.value }))}
              />
            </div>

            <h2 style={{ margin: '0 0 2px 0', fontSize: 16, fontWeight: 800 }}>Project Inquiry Form</h2>

            {prefillMessage && (
              <div className="alert alert-info" style={{ fontSize: 12.5 }}>
                <CheckCircle2 size={15} color="var(--green)" style={{ flexShrink: 0 }} />
                <span>Pre-filled scope/audit brief attached below. Add your name and email to submit.</span>
              </div>
            )}

            <div>
              <div style={{ fontSize: 11.5, fontWeight: 700, color: 'var(--text-dim)', marginBottom: 6 }}>
                QUICK TEMPLATES (1-CLICK FILL)
              </div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                {QUICK_TEMPLATES.map((tpl) => (
                  <button
                    key={tpl.label}
                    type="button"
                    className="admin-filter-pill"
                    onClick={() => applyTemplate(tpl)}
                  >
                    + {tpl.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="split-2">
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Your Name *
                </label>
                <input
                  className="input"
                  required
                  placeholder="Full name"
                  value={form.name}
                  onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))}
                />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Email Address *
                </label>
                <input
                  className="input"
                  type="email"
                  required
                  placeholder="you@company.com"
                  value={form.email}
                  onChange={(e) => setForm((p) => ({ ...p, email: e.target.value }))}
                />
              </div>
            </div>

            <div className="split-2">
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Company / Organization
                </label>
                <input
                  className="input"
                  placeholder="Optional"
                  value={form.company}
                  onChange={(e) => setForm((p) => ({ ...p, company: e.target.value }))}
                />
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Service Needed *
                </label>
                <select
                  className="select"
                  value={form.service}
                  onChange={(e) => setForm((p) => ({ ...p, service: e.target.value }))}
                >
                  <optgroup label="Core Services">
                    {COMPANY_SERVICES.map((s) => (
                      <option key={s.id} value={s.title}>
                        {s.title}
                      </option>
                    ))}
                  </optgroup>
                  <optgroup label="Our SaaS Products">
                    <option value="KReport — Client Desk, Billing & Reports">
                      KReport (Client Desk, Billing &amp; PDF Receipts)
                    </option>
                    <option value="DnyansonsDesk — Salon Management SaaS">
                      DnyansonsDesk (Salon Desk) — Salon SaaS Demo &amp; Trial
                    </option>
                  </optgroup>
                  <optgroup label="Engagements &amp; Audits">
                    <option value="MVP Launch Sprint">MVP Launch Sprint (2–4 Weeks)</option>
                    <option value="Full Product Engineering">Full Product Engineering (1–3 Months)</option>
                    <option value="Architecture & DB Audit">Architecture &amp; DB Audit</option>
                    <option value="Security Hardening & Code Audit">Security Hardening &amp; Code Audit</option>
                  </optgroup>
                  <optgroup label="Industry Solutions (15+ Yrs Experience)">
                    {INDUSTRY_DOMAINS.map((d) => (
                      <option key={d.id} value={d.title}>
                        {d.title}
                      </option>
                    ))}
                  </optgroup>
                  <option value="Dedicated Engineering / Consulting">Dedicated Engineering / Consulting</option>
                </select>
              </div>
            </div>

            <div className="split-2">
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Preferred Stack
                </label>
                <select
                  className="select"
                  value={form.tech_stack}
                  onChange={(e) => setForm((p) => ({ ...p, tech_stack: e.target.value }))}
                >
                  <option value="React + Go">React + Go</option>
                  <option value="React + Node.js">React + Node.js</option>
                  <option value="PHP 8 + MySQL">PHP 8 + MySQL</option>
                  <option value="Full-Stack Web + MySQL">Full-Stack Web + MySQL</option>
                  <option value="Flexible / Recommend Best Fit">Flexible / Recommend Best Fit</option>
                </select>
              </div>
              <div>
                <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                  Timeline / Scope
                </label>
                <select
                  className="select"
                  value={form.budget}
                  onChange={(e) => setForm((p) => ({ ...p, budget: e.target.value }))}
                >
                  <option value="Flexible / Let’s Discuss">Flexible / Let&apos;s Discuss</option>
                  <option value="MVP / 2–4 Weeks">MVP / 2–4 Weeks</option>
                  <option value="Full Product / 1–3 Months">Full Product / 1–3 Months</option>
                  <option value="Ongoing Retainer">Ongoing Retainer</option>
                </select>
              </div>
            </div>

            <div>
              <label style={{ display: 'block', fontSize: 12, fontWeight: 700, marginBottom: 6 }}>
                Project Details *
              </label>
              <textarea
                className="textarea"
                style={{ minHeight: 130 }}
                required
                placeholder="Share what application or web platform you want to build, key features, or goals..."
                value={form.message}
                onChange={(e) => setForm((p) => ({ ...p, message: e.target.value }))}
              />
            </div>

            {submitError && (
              <div className="alert alert-err">
                <span>{submitError}</span>
              </div>
            )}

            {submitted && (
              <div className="alert alert-ok" style={{ flexDirection: 'column', gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
                  <CheckCircle2 size={17} style={{ flexShrink: 0, marginTop: 2 }} />
                  <div>
                    <strong>Inquiry #{submitted.id} saved!</strong>
                    <div style={{ fontSize: 12.5, marginTop: 2 }}>{submitted.message}</div>
                  </div>
                </div>
                <a
                  href={`https://wa.me/${COMPANY_CONTACT.whatsappNumber}?text=${encodeURIComponent(
                    `Hello ${COMPANY_CONTACT.name}, I just submitted inquiry #${submitted.id} on Dnyansons (${form.service}).`
                  )}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn-sm btn-whatsapp"
                  style={{ width: 'fit-content' }}
                >
                  <MessageCircle size={14} /> Follow Up on WhatsApp
                </a>
              </div>
            )}

            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? <InlineSpinner size={15} /> : <Send size={15} />}
              {submitting ? 'Sending Inquiry...' : 'Send Project Inquiry'}
            </button>
          </form>
        </div>
      </section>
    </div>
  );
}
