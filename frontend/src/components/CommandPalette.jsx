import React, { useEffect, useMemo, useState } from 'react';
import { Search, Wrench, BookOpen, CornerDownLeft, Sparkles, Scale, Building2, GraduationCap } from 'lucide-react';
import { DEVELOPER_TOOLS, INTERVIEW_CATEGORIES, AI_TOOLS, CASE_STUDIES } from '../data/catalog';

export default function CommandPalette({
  open,
  onClose,
  onNavigate,
  questions = [],
  comparisons = [],
  studyGuides = [],
}) {
  const [query, setQuery] = useState('');

  useEffect(() => {
    if (open) setQuery('');
  }, [open]);

  const items = useMemo(() => {
    const q = query.trim().toLowerCase();
    const all = [
      {
        kind: 'Company',
        title: 'Dnyansons — Company Home',
        subtitle: 'Overview of web & application software engineering and free developer ecosystem',
        action: () => onNavigate({ page: 'home' }),
      },
      {
        kind: 'Company',
        title: 'About Us — Engineering Team & Stack',
        subtitle: 'Who we are, engineering principles, React/Go/PHP/Node.js/MySQL expertise',
        action: () => onNavigate({ page: 'about' }),
      },
      {
        kind: 'Company',
        title: 'Services — Web & Application Software Development',
        subtitle: 'Custom web apps, business software, backend APIs, and MySQL tuning',
        action: () => onNavigate({ page: 'services' }),
      },
      {
        kind: 'Company',
        title: 'Case Studies & Scope Estimator',
        subtitle: 'E-Commerce, Multimedia, Healthcare & FinTech architectures + timeline calculator',
        action: () => onNavigate({ page: 'case-studies' }),
      },
      {
        kind: 'Company',
        title: 'Readiness Audit — 60s Security & MySQL Self-Check',
        subtitle: 'Benchmark your web app security, MySQL indexing, reliability, and SEO score',
        action: () => onNavigate({ page: 'audit' }),
      },
      {
        kind: 'Company',
        title: 'Contact Us / Start a Project',
        subtitle: 'Submit web or application software project requirements',
        action: () => onNavigate({ page: 'contact' }),
      },
      {
        kind: 'Product',
        title: 'KReport (Client Desk, Billing & PDF Receipts)',
        subtitle: 'Client KYC, Ctrl+Enter data entry, editable billing, A4 PDFs & feedback links',
        action: () =>
          onNavigate({
            page: 'contact',
            service: 'KReport — Client Desk, Billing & Reports',
            message:
              'Hello Dnyansons Team, I would like a live demo and setup details for KReport (Client Desk, Billing & PDF Receipts).',
          }),
      },
      {
        kind: 'Product',
        title: 'DnyansonsDesk (Salon Desk) — Multi-Tenant Salon SaaS',
        subtitle: 'Salon booking, GST/UPI billing & staff commissions · 7-day trial from ₹499/mo',
        action: () =>
          onNavigate({
            page: 'contact',
            service: 'DnyansonsDesk — Salon Management SaaS',
            message:
              'Hello Dnyansons Team, I would like a live demo and 7-day free trial for DnyansonsDesk (Salon Desk).',
          }),
      },
      {
        kind: 'Company',
        title: 'Dnyansons Assistant Chatbot',
        subtitle: 'Interactive Q&A for project scoping, timelines, tech stacks, and tools',
        action: () => onNavigate({ page: 'chatbot' }),
      },
      {
        kind: 'Legal',
        title: 'Privacy Policy',
        subtitle: 'Google AdSense disclosure, localStorage usage, and inquiry data handling',
        action: () => onNavigate({ page: 'privacy-policy' }),
      },
      {
        kind: 'Legal',
        title: 'Terms of Service',
        subtitle: 'Free tool usage, coding sandbox rules, and software delivery terms',
        action: () => onNavigate({ page: 'terms' }),
      },
      {
        kind: 'Tools Hub',
        title: 'Free Developer Tools Hub',
        subtitle: `All ${DEVELOPER_TOOLS.length} utilities, AI assistants, study guides, and interview categories`,
        action: () => onNavigate({ page: 'tools-hub' }),
      },
      {
        kind: 'AI Tools',
        title: 'AI Tools Hub — Code Explainer & SQL Generator',
        subtitle: 'Go AST static walkthroughs and natural-language SQL builder with live MySQL sandbox',
        action: () => onNavigate({ page: 'ai-hub' }),
      },
      ...CASE_STUDIES.map((cs) => ({
        kind: 'Case Study',
        title: cs.title,
        subtitle: `${cs.badge} · ${cs.timeline}`,
        action: () => onNavigate({ page: 'case-studies', domain: cs.domainId }),
      })),
      {
        kind: 'Study Hub',
        title: 'Study Material & Engineering Cheatsheets',
        subtitle: 'Structured guides for Go, React, MySQL, PHP, Node.js, and Web Security',
        action: () => onNavigate({ page: 'study' }),
      },
      ...DEVELOPER_TOOLS.map((t) => ({
        kind: 'Tool',
        title: t.name,
        subtitle: t.tagline,
        action: () => onNavigate({ page: 'tool', id: t.id }),
      })),
      ...AI_TOOLS.map((t) => ({
        kind: 'AI Tool',
        title: t.name,
        subtitle: t.tagline,
        action: () => onNavigate({ page: 'ai-tool', id: t.id }),
      })),
      ...studyGuides.map((g) => ({
        kind: 'Study Guide',
        title: g.title,
        subtitle: g.summary,
        action: () => onNavigate({ page: 'study-detail', slug: g.slug }),
      })),
      ...comparisons.map((c) => ({
        kind: 'Comparison',
        title: c.title,
        subtitle: c.summary,
        action: () => onNavigate({ page: 'comparison', slug: c.slug }),
      })),
      ...INTERVIEW_CATEGORIES.map((c) => ({
        kind: 'Interview Section',
        title: c.name,
        subtitle: c.description,
        action: () => onNavigate({ page: 'interview', category: c.id }),
      })),
      ...questions.map((item) => ({
        kind: item.category.replace('_', ' '),
        title: item.title,
        subtitle: item.summary,
        action: () => onNavigate({ page: 'question', slug: item.slug, category: item.category }),
      })),
    ];
    if (!q) return all.slice(0, 12);
    return all
      .filter((x) => x.title.toLowerCase().includes(q) || x.subtitle.toLowerCase().includes(q) || x.kind.toLowerCase().includes(q))
      .slice(0, 14);
  }, [query, questions, comparisons, studyGuides, onNavigate]);

  if (!open) return null;

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-box" onClick={(e) => e.stopPropagation()}>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 10,
            padding: '12px 16px',
            borderBottom: '1px solid var(--border)',
          }}
        >
          <Search size={17} color="var(--text-muted)" />
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Jump to services, dev tools, study guides, or interview questions..."
            style={{
              border: 'none',
              background: 'transparent',
              color: 'var(--text)',
              fontSize: 14,
              outline: 'none',
              width: '100%',
            }}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose();
              if (e.key === 'Enter' && items[0]) {
                items[0].action();
                onClose();
              }
            }}
          />
          <span className="kbd">ESC</span>
        </div>

        <div style={{ maxHeight: '55vh', overflowY: 'auto', padding: 8 }}>
          {items.length === 0 ? (
            <div style={{ padding: 24, textAlign: 'center', color: 'var(--text-dim)', fontSize: 13 }}>
              No matching pages, tools, or study topics.
            </div>
          ) : (
            items.map((item, idx) => (
              <button
                key={`${item.kind}-${item.title}-${idx}`}
                type="button"
                className="nav-item"
                style={{ padding: '10px 12px' }}
                onClick={() => {
                  item.action();
                  onClose();
                }}
              >
                <div className="nav-item-left" style={{ alignItems: 'flex-start', flex: 1 }}>
                  {item.kind === 'Company' ? (
                    <Building2 size={15} color="var(--cyan)" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'Tool' || item.kind === 'Tools Hub' ? (
                    <Wrench size={15} color="var(--accent-hover)" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'AI Tool' ? (
                    <Sparkles size={15} color="#8b5cf6" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'Study Guide' || item.kind === 'Study Hub' ? (
                    <GraduationCap size={15} color="var(--green)" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : item.kind === 'Comparison' ? (
                    <Scale size={15} color="#f59e0b" style={{ flexShrink: 0, marginTop: 2 }} />
                  ) : (
                    <BookOpen size={15} color="var(--cyan)" style={{ flexShrink: 0, marginTop: 2 }} />
                  )}
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div style={{ fontWeight: 600, color: 'var(--text)', fontSize: 13 }}>{item.title}</div>
                    <div style={{ fontSize: 11, color: 'var(--text-dim)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {item.subtitle}
                    </div>
                  </div>
                </div>
                <span className="nav-badge" style={{ display: 'inline-flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                  {item.kind} <CornerDownLeft size={11} />
                </span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
